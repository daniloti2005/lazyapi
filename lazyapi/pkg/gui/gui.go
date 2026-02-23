package gui

import (
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/lazyapi/lazyapi/pkg/codegen"
	"github.com/lazyapi/lazyapi/pkg/collections"
	"github.com/lazyapi/lazyapi/pkg/commands"
	"github.com/lazyapi/lazyapi/pkg/config"
	"github.com/lazyapi/lazyapi/pkg/history"
	"github.com/lazyapi/lazyapi/pkg/i18n"
	"github.com/rivo/tview"
	"golang.design/x/clipboard"
)

// Gui is the main GUI struct
type Gui struct {
	app               *tview.Application
	config            *config.UserConfig
	collectionManager *collections.Manager
	envManager        *collections.EnvironmentManager
	httpClient        *commands.HTTPClient
	curlGenerator     *codegen.CurlGenerator
	tr                *i18n.TranslationSet
	urlHistory        *URLHistory
	historyManager    *history.Manager
	debug             bool

	// Views
	collectionsView *tview.List
	requestsView    *tview.List
	urlInput        *tview.InputField
	methodDropdown  *tview.DropDown
	envDropdown     *tview.DropDown
	headersView     *tview.Table
	bodyView        *tview.TextArea
	responseView    *tview.TextView
	statusBar       *tview.TextView
	mainFlex        *tview.Flex

	// State
	selectedRequest *collections.RequestRef
	lastResponse    *commands.Response
	focusIndex      int
	focusables      []tview.Primitive
}

// NewGui creates a new GUI instance
func NewGui(
	cfg *config.UserConfig,
	collectionManager *collections.Manager,
	httpClient *commands.HTTPClient,
	configDir string,
	debug bool,
) (*Gui, error) {
	// Initialize clipboard (ignore error - clipboard may not work in all terminals)
	_ = clipboard.Init()

	gui := &Gui{
		app:               tview.NewApplication(),
		config:            cfg,
		collectionManager: collectionManager,
		envManager:        collections.NewEnvironmentManager(configDir),
		httpClient:        httpClient,
		curlGenerator:     codegen.NewCurlGenerator(),
		tr:                i18n.GetTranslationSet(cfg.Gui.Language),
		urlHistory:        NewURLHistory(configDir),
		historyManager:    history.NewManager(configDir),
		debug:             debug,
	}

	gui.setupUI()
	gui.setupKeybindings()
	gui.loadCollections()

	return gui, nil
}

// Run starts the GUI main loop
func (self *Gui) Run() error {
	return self.app.Run()
}

func (self *Gui) setupUI() {
	// Collections list (left sidebar top)
	self.collectionsView = tview.NewList()
	self.collectionsView.SetBorder(true)
	self.collectionsView.SetTitle(" " + self.tr.Collections + " ")
	self.collectionsView.SetHighlightFullLine(true)
	self.collectionsView.ShowSecondaryText(false)
	self.collectionsView.SetSelectedTextColor(tcell.ColorWhite)
	self.collectionsView.SetSelectedBackgroundColor(tcell.ColorBlue)
	self.collectionsView.SetSelectedFunc(func(index int, mainText string, secondaryText string, shortcut rune) {
		self.onCollectionSelected(index)
	})
	self.collectionsView.SetChangedFunc(func(index int, mainText string, secondaryText string, shortcut rune) {
		self.onCollectionSelected(index)
	})

	// Requests list (left sidebar bottom)
	self.requestsView = tview.NewList()
	self.requestsView.SetBorder(true)
	self.requestsView.SetTitle(" " + self.tr.Requests + " ")
	self.requestsView.SetHighlightFullLine(true)
	self.requestsView.ShowSecondaryText(false)
	self.requestsView.SetSelectedTextColor(tcell.ColorWhite)
	self.requestsView.SetSelectedBackgroundColor(tcell.ColorBlue)
	self.requestsView.SetSelectedFunc(func(index int, mainText string, secondaryText string, shortcut rune) {
		self.onRequestSelected(index)
	})

	// Method dropdown
	self.methodDropdown = tview.NewDropDown()
	self.methodDropdown.SetLabel("Method: ")
	self.methodDropdown.SetOptions([]string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}, func(text string, index int) {
		if self.selectedRequest != nil {
			self.selectedRequest.Request.Method = text
		}
	})
	self.methodDropdown.SetCurrentOption(0)
	self.methodDropdown.SetFieldWidth(10)

	// Environment dropdown
	self.envDropdown = tview.NewDropDown()
	self.envDropdown.SetLabel("Env: ")
	self.envDropdown.SetOptions([]string{"default"}, func(text string, index int) {
		collection := self.collectionManager.GetActiveCollection()
		if collection != nil {
			self.envManager.SetActiveEnvironment(collection.Info.Name, text)
		}
	})
	self.envDropdown.SetCurrentOption(0)
	self.envDropdown.SetFieldWidth(15)

	// URL input with autocomplete
	self.urlInput = tview.NewInputField()
	self.urlInput.SetLabel("URL: ")
	self.urlInput.SetPlaceholder("https://api.example.com/endpoint")
	self.urlInput.SetFieldWidth(0)
	self.urlInput.SetDoneFunc(func(key tcell.Key) {
		if key == tcell.KeyEnter {
			self.sendRequest()
		}
	})
	self.urlInput.SetAutocompleteFunc(func(currentText string) []string {
		if currentText == "" {
			return nil
		}
		return self.urlHistory.GetSuggestions(currentText)
	})

	// URL bar (method + env + url)
	urlBar := tview.NewFlex().SetDirection(tview.FlexColumn).
		AddItem(self.methodDropdown, 20, 0, false).
		AddItem(self.envDropdown, 22, 0, false).
		AddItem(self.urlInput, 0, 1, true)
	urlBar.SetBorder(true)
	urlBar.SetTitle(" Request ")

	// Headers table
	self.headersView = tview.NewTable()
	self.headersView.SetBorder(true)
	self.headersView.SetTitle(" " + self.tr.Headers + " ")
	self.headersView.SetBorders(false)
	self.headersView.SetSelectable(true, false)
	self.setupHeadersTable()

	// Body editor
	self.bodyView = tview.NewTextArea()
	self.bodyView.SetBorder(true)
	self.bodyView.SetTitle(" " + self.tr.Body + " ")
	self.bodyView.SetPlaceholder("Request body (JSON, form data, etc.)")

	// Request details (tabs simulation with flex)
	requestDetails := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(self.headersView, 8, 0, false).
		AddItem(self.bodyView, 0, 1, false)

	// Response view
	self.responseView = tview.NewTextView()
	self.responseView.SetBorder(true)
	self.responseView.SetTitle(" " + self.tr.Response + " ")
	self.responseView.SetDynamicColors(true)
	self.responseView.SetScrollable(true)
	self.responseView.SetWrap(self.config.Gui.WordWrap)
	self.responseView.SetText("Press Ctrl+S or Enter in URL field to send request")

	// Status bar
	self.statusBar = tview.NewTextView()
	self.statusBar.SetDynamicColors(true)
	self.statusBar.SetText(" [yellow]?/h[white] help  [yellow]Ctrl+Q[white] quit  [yellow]Tab[white] switch  [yellow]Ctrl+O[white] open  [yellow]Ctrl+S[white] save  [yellow]Ctrl+Enter[white] send")

	// Left sidebar
	leftSidebar := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(self.collectionsView, 0, 1, true).
		AddItem(self.requestsView, 0, 2, false)

	// Right main area
	rightMain := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(urlBar, 3, 0, false).
		AddItem(requestDetails, 0, 1, false).
		AddItem(self.responseView, 0, 2, false)

	// Main layout
	mainContent := tview.NewFlex().SetDirection(tview.FlexColumn).
		AddItem(leftSidebar, 35, 0, true).
		AddItem(rightMain, 0, 1, false)

	// Root layout with status bar
	self.mainFlex = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(mainContent, 0, 1, true).
		AddItem(self.statusBar, 1, 0, false)

	self.app.SetRoot(self.mainFlex, true)

	// Setup focusable primitives
	self.focusables = []tview.Primitive{
		self.collectionsView,
		self.requestsView,
		self.urlInput,
		self.headersView,
		self.bodyView,
		self.responseView,
	}
	self.focusIndex = 0
}

func (self *Gui) setupKeybindings() {
	self.app.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyCtrlC:
			self.app.Stop()
			return nil
		case tcell.KeyCtrlS:
			// Ctrl+S = Save collection (was send request)
			if event.Modifiers()&tcell.ModShift != 0 {
				// Ctrl+Shift+S = Save As
				self.showFileBrowserSave()
			} else {
				self.saveActiveCollection()
			}
			return nil
		case tcell.KeyCtrlQ:
			self.app.Stop()
			return nil
		case tcell.KeyCtrlN:
			focused := self.app.GetFocus()
			if focused == self.collectionsView {
				self.newCollection()
				return nil
			} else if focused == self.requestsView {
				self.newRequest()
				return nil
			} else if focused == self.headersView {
				self.addHeader()
				return nil
			}
		case tcell.KeyCtrlD:
			focused := self.app.GetFocus()
			if focused == self.collectionsView {
				self.deleteCollection()
				return nil
			} else if focused == self.requestsView {
				self.deleteRequest()
				return nil
			} else if focused == self.headersView {
				self.deleteHeader()
				return nil
			}
		case tcell.KeyCtrlE:
			focused := self.app.GetFocus()
			if focused == self.headersView {
				self.editHeader()
				return nil
			}
		case tcell.KeyCtrlO:
			// Ctrl+O = Open file (was copy as curl)
			self.showFileBrowserOpen()
			return nil
		case tcell.KeyCtrlW:
			// Ctrl+W = Close collection
			self.closeActiveCollection()
			return nil
		case tcell.KeyCtrlF:
			self.showSearchModal()
			return nil
		case tcell.KeyF1:
			self.showHelpModal()
			return nil
		case tcell.KeyEscape:
			// Esc on requests panel = clear request view
			focused := self.app.GetFocus()
			if focused == self.requestsView || focused == self.urlInput || 
			   focused == self.headersView || focused == self.bodyView {
				self.clearRequestView()
				return nil
			}
		case tcell.KeyTab:
			// Only handle Tab if focus is on a main panel (not in a modal)
			if self.isFocusOnMainPanel() {
				self.focusNext()
				return nil
			}
		case tcell.KeyBacktab:
			// Only handle Shift+Tab if focus is on a main panel (not in a modal)
			if self.isFocusOnMainPanel() {
				self.focusPrev()
				return nil
			}
		case tcell.KeyEnter:
			// Ctrl+Enter = Send request
			if event.Modifiers()&tcell.ModCtrl != 0 {
				self.sendRequest()
				return nil
			}
		case tcell.KeyRune:
			switch event.Rune() {
			case '?', 'h':
				// ? or h = Show help (alternative to F1, works in non-edit panels)
				focused := self.app.GetFocus()
				if focused == self.collectionsView || focused == self.requestsView ||
					focused == self.headersView || focused == self.responseView {
					self.showHelpModal()
					return nil
				}
			case 'H':
				// Shift+H = Show version history (Collections panel only)
				focused := self.app.GetFocus()
				if focused == self.collectionsView {
					self.showHistoryModal()
					return nil
				}
			case ' ':
				// Toggle header
				focused := self.app.GetFocus()
				if focused == self.headersView {
					self.toggleHeader()
					return nil
				}
			case 'i':
				// Import curl (only when not in edit mode)
				focused := self.app.GetFocus()
				if focused == self.collectionsView || focused == self.requestsView {
					self.importCurl()
					return nil
				}
			case 'c':
				// Copy request (only when focused on requests panel)
				focused := self.app.GetFocus()
				if focused == self.requestsView {
					self.copyRequest()
					return nil
				}
			case 'e':
				// Edit request or collection
				focused := self.app.GetFocus()
				if focused == self.requestsView {
					self.showEditRequestModal()
					return nil
				} else if focused == self.collectionsView {
					self.showEditCollectionModal()
					return nil
				}
			case 'f':
				// Format selection (body or headers panel)
				focused := self.app.GetFocus()
				if focused == self.bodyView {
					self.showBodyFormatModal()
					return nil
				} else if focused == self.headersView {
					self.showHeadersFormatModal()
					return nil
				}
			case 'v':
				// Variable editor
				focused := self.app.GetFocus()
				if focused == self.collectionsView || focused == self.requestsView {
					self.showEnvEditorModal()
					return nil
				}
			case 'I':
				// Shift+I = Import .env file
				focused := self.app.GetFocus()
				if focused == self.collectionsView || focused == self.requestsView {
					self.showImportEnvModal()
					return nil
				}
			case 'g':
				// Generate code - works from requests view or globally with a selected request
				if self.selectedRequest != nil && self.selectedRequest.Request != nil {
					self.showCodeGenModal()
					return nil
				}
			case 'C':
				// Ctrl+Shift+C = Copy as curl (capital C with Ctrl)
				if event.Modifiers()&tcell.ModCtrl != 0 {
					focused := self.app.GetFocus()
					if focused == self.requestsView {
						self.copyAsCurl()
						return nil
					}
				}
			}
		}
		return event
	})
}

func (self *Gui) focusNext() {
	if len(self.focusables) == 0 {
		return
	}
	self.syncFocusIndex()
	self.focusIndex = (self.focusIndex + 1) % len(self.focusables)
	if self.focusables[self.focusIndex] != nil {
		self.app.SetFocus(self.focusables[self.focusIndex])
	}
}

func (self *Gui) focusPrev() {
	if len(self.focusables) == 0 {
		return
	}
	self.syncFocusIndex()
	self.focusIndex = (self.focusIndex - 1 + len(self.focusables)) % len(self.focusables)
	if self.focusables[self.focusIndex] != nil {
		self.app.SetFocus(self.focusables[self.focusIndex])
	}
}

// syncFocusIndex synchronizes focusIndex with the currently focused element
func (self *Gui) syncFocusIndex() {
	focused := self.app.GetFocus()
	for i, f := range self.focusables {
		if f == focused {
			self.focusIndex = i
			return
		}
	}
}

// isFocusOnMainPanel checks if the current focus is on one of the main panels
func (self *Gui) isFocusOnMainPanel() bool {
	focused := self.app.GetFocus()
	for _, f := range self.focusables {
		if f == focused {
			return true
		}
	}
	return false
}

func (self *Gui) setupHeadersTable() {
	// Header row
	self.headersView.SetCell(0, 0, tview.NewTableCell("Key").SetTextColor(tcell.ColorYellow).SetSelectable(false))
	self.headersView.SetCell(0, 1, tview.NewTableCell("Value").SetTextColor(tcell.ColorYellow).SetSelectable(false))
	self.headersView.SetFixed(1, 0)
}

func (self *Gui) loadCollections() {
	self.collectionsView.Clear()

	if len(self.collectionManager.Collections) == 0 {
		self.collectionsView.AddItem(self.tr.NoCollections, "", 0, nil)
		return
	}

	for _, col := range self.collectionManager.Collections {
		self.collectionsView.AddItem(col.Info.Name, "", 0, nil)
	}

	if self.collectionManager.ActiveIndex >= 0 {
		self.collectionsView.SetCurrentItem(self.collectionManager.ActiveIndex)
		self.loadRequests()
	}
}

func (self *Gui) loadRequests() {
	self.requestsView.Clear()

	requests := self.collectionManager.GetAllRequests()
	if len(requests) == 0 {
		self.requestsView.AddItem(self.tr.NoRequests, "", 0, nil)
		return
	}

	for _, req := range requests {
		color := self.getMethodColorTag(req.Request.Method)
		label := fmt.Sprintf("[%s]%-7s[white] %s", color, req.Request.Method, req.Name)
		self.requestsView.AddItem(label, "", 0, nil)
	}
}

func (self *Gui) onCollectionSelected(index int) {
	if index >= 0 && index < len(self.collectionManager.Collections) {
		self.collectionManager.ActiveIndex = index
		self.loadRequests()
		// Clear request view when switching collections
		self.clearRequestView()
		// Update status bar with file path
		self.updateStatusBar()
		// Update environment dropdown
		self.updateEnvDropdown()
	}
}

func (self *Gui) onRequestSelected(index int) {
	requests := self.collectionManager.GetAllRequests()
	if index >= 0 && index < len(requests) {
		self.selectedRequest = requests[index]
		self.loadRequestToView()
	}
}

// clearRequestView clears all right-side panels (URL, headers, body, response)
func (self *Gui) clearRequestView() {
	self.selectedRequest = nil
	self.lastResponse = nil

	// Clear method dropdown (reset to GET)
	self.methodDropdown.SetCurrentOption(0)

	// Clear URL
	self.urlInput.SetText("")

	// Clear headers table
	self.headersView.Clear()
	self.setupHeadersTable()

	// Clear body
	self.bodyView.SetText("", true)

	// Clear response
	self.responseView.SetText(self.tr.SelectRequest)
}

// updateStatusBar updates the status bar with current collection file path
func (self *Gui) updateStatusBar() {
	collection := self.collectionManager.GetActiveCollection()
	
	baseText := " [yellow]?/h[white] help  [yellow]Ctrl+Q[white] quit  [yellow]Tab[white] switch  [yellow]Ctrl+O[white] open  [yellow]Ctrl+S[white] save  [yellow]Ctrl+Enter[white] send"
	
	if collection != nil && collection.FilePath != "" {
		// Truncate path if too long
		path := collection.FilePath
		maxLen := 50
		if len(path) > maxLen {
			path = "..." + path[len(path)-maxLen+3:]
		}
		
		// Show modified indicator
		modified := ""
		if collection.Modified {
			modified = " [red]*[white]"
		}
		
		baseText = " [cyan]" + path + "[white]" + modified + "  |" + baseText[1:]
	}
	
	self.statusBar.SetText(baseText)
}

// loadRequestToView loads the selected request data into the right-side panels
func (self *Gui) loadRequestToView() {
	if self.selectedRequest == nil {
		return
	}

	req := self.selectedRequest.Request

	// Update method dropdown
	methods := []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}
	for i, m := range methods {
		if m == req.Method {
			self.methodDropdown.SetCurrentOption(i)
			break
		}
	}

	// Update URL
	self.urlInput.SetText(req.URL.Raw)

	// Update headers table
	self.headersView.Clear()
	self.setupHeadersTable()
	for i, h := range req.Header {
		enabled := "✓"
		if h.Disabled {
			enabled = "✗"
		}
		self.headersView.SetCell(i+1, 0, tview.NewTableCell(enabled+" "+h.Key))
		self.headersView.SetCell(i+1, 1, tview.NewTableCell(h.Value))
	}

	// Update body
	if req.Body != nil && req.Body.Mode == "raw" {
		self.bodyView.SetText(req.Body.Raw, true)
	} else {
		self.bodyView.SetText("", true)
	}

	// Update body title with format
	self.updateBodyTitle()

	// Clear previous response and show ready message
	self.lastResponse = nil
	self.responseView.SetText(fmt.Sprintf("[green]%s[white] %s\n\n%s", req.Method, req.URL.Raw, self.tr.PressToSend))
}

func (self *Gui) sendRequest() {
	if self.selectedRequest == nil {
		// Create a quick request from URL
		url := self.urlInput.GetText()
		if url == "" {
			self.showResponse("Enter a URL first", false)
			return
		}

		_, method := self.methodDropdown.GetCurrentOption()
		self.selectedRequest = &collections.RequestRef{
			Name: "Quick Request",
			Request: &collections.Request{
				Method: method,
				URL:    &collections.URL{Raw: url},
				Header: []collections.Header{},
			},
		}
	}

	// Update request from UI
	self.selectedRequest.Request.URL.Raw = self.urlInput.GetText()
	_, method := self.methodDropdown.GetCurrentOption()
	self.selectedRequest.Request.Method = method

	// Update body
	bodyText := self.bodyView.GetText()
	if bodyText != "" {
		self.selectedRequest.Request.Body = &collections.Body{
			Mode: "raw",
			Raw:  bodyText,
			Options: &collections.BodyOptions{
				Raw: collections.RawOptions{Language: "json"},
			},
		}
	}

	self.showResponse("[yellow]Sending request...[white]", false)
	self.app.ForceDraw()

	// Save URL to history
	self.urlHistory.Add(self.selectedRequest.Request.URL.Raw)

	// Clone request and substitute variables
	reqCopy := *self.selectedRequest.Request
	reqCopy.URL = &collections.URL{Raw: self.substituteVariables(self.selectedRequest.Request.URL.Raw)}
	if reqCopy.Body != nil && reqCopy.Body.Raw != "" {
		reqCopy.Body = &collections.Body{
			Mode: reqCopy.Body.Mode,
			Raw:  self.substituteVariables(reqCopy.Body.Raw),
		}
	}
	// Substitute headers
	for i, h := range reqCopy.Header {
		reqCopy.Header[i].Value = self.substituteVariables(h.Value)
	}

	// Execute request
	resp, err := self.httpClient.Execute(&reqCopy)
	if err != nil {
		self.showResponse(fmt.Sprintf("[red]Error:[white] %s", err.Error()), false)
		return
	}

	self.lastResponse = resp
	self.renderResponse()
}

func (self *Gui) renderResponse() {
	if self.lastResponse == nil {
		return
	}

	resp := self.lastResponse
	var sb strings.Builder

	// Status line with color
	statusColor := self.getStatusColorTag(resp.StatusCode)
	sb.WriteString(fmt.Sprintf("[%s]%s[white]  ", statusColor, resp.Status))
	sb.WriteString(fmt.Sprintf("[gray]%s[white]  ", resp.ResponseTime))
	sb.WriteString(fmt.Sprintf("[gray]%d bytes[white]\n\n", len(resp.Body)))

	// Headers
	sb.WriteString("[yellow]Response Headers:[white]\n")
	for key, values := range resp.Headers {
		sb.WriteString(fmt.Sprintf("  %s: %s\n", key, strings.Join(values, ", ")))
	}
	sb.WriteString("\n")

	// Body with syntax highlighting for JSON
	sb.WriteString("[yellow]Response Body:[white]\n")
	prettyBody, err := resp.BodyAsPrettyJSON()
	if err != nil {
		sb.WriteString(resp.BodyAsString())
	} else {
		sb.WriteString(highlightJSON(prettyBody))
	}

	self.showResponse(sb.String(), true)
}

func (self *Gui) showResponse(text string, scrollToTop bool) {
	self.responseView.SetText(text)
	if scrollToTop {
		self.responseView.ScrollToBeginning()
	}
}

func (self *Gui) newCollection() {
	// Simple input modal
	input := tview.NewInputField()
	input.SetLabel("Collection name: ")
	input.SetFieldWidth(40)
	input.SetDoneFunc(func(key tcell.Key) {
		if key == tcell.KeyEnter {
			name := input.GetText()
			if name != "" {
				collection := self.collectionManager.CreateCollection(name)
				self.collectionManager.SaveCollection(collection)
				self.loadCollections()
			}
		}
		self.app.SetRoot(self.mainFlex, true)
		self.app.SetFocus(self.collectionsView)
	})

	modal := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexColumn).
			AddItem(nil, 0, 1, false).
			AddItem(input, 60, 0, true).
			AddItem(nil, 0, 1, false), 3, 0, true).
		AddItem(nil, 0, 1, false)

	self.app.SetRoot(modal, true)
	self.app.SetFocus(input)
}

func (self *Gui) newRequest() {
	collection := self.collectionManager.GetActiveCollection()
	if collection == nil {
		self.showResponse("[red]Select a collection first[white]", false)
		return
	}

	// Name input field
	nameInput := tview.NewInputField()
	nameInput.SetLabel("Name: ")
	nameInput.SetFieldWidth(40)
	nameInput.SetText("New Request")
	nameInput.SetBorder(true)
	nameInput.SetBorderColor(tcell.ColorBlue)

	// Method dropdown
	methodDropdown := tview.NewDropDown()
	methodDropdown.SetLabel("Method: ")
	methodDropdown.SetFieldWidth(12)
	methodDropdown.SetBorder(true)
	methodDropdown.SetBorderColor(tcell.ColorGray)

	// Status bar
	statusBar := tview.NewTextView()
	statusBar.SetDynamicColors(true)
	statusBar.SetText(" [yellow]Tab/Enter[white] next field  [yellow]F5[white] create  [yellow]Esc[white] cancel")

	// Close modal helper
	closeModal := func() {
		self.app.SetRoot(self.mainFlex, true)
		self.app.SetFocus(self.requestsView)
	}

	// Create request helper
	createRequest := func() {
		name := nameInput.GetText()
		if name == "" {
			return
		}
		_, method := methodDropdown.GetCurrentOption()
		req := &collections.Request{
			Method: method,
			URL: &collections.URL{
				Raw: "https://api.example.com",
			},
			Header: []collections.Header{},
		}
		collection.AddRequest(name, req)
		self.collectionManager.SaveCollection(collection)
		self.loadRequests()
		self.showResponse("[green]"+self.tr.RequestCreated+"[white]: "+name+" ("+method+")", false)
		closeModal()
	}

	// Configure dropdown options - when method is selected, create the request
	methodDropdown.SetOptions([]string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}, func(text string, index int) {
		// Method selected - create the request automatically
		createRequest()
	})
	methodDropdown.SetCurrentOption(0)

	// Focus on method dropdown
	focusMethod := func() {
		nameInput.SetBorderColor(tcell.ColorGray)
		methodDropdown.SetBorderColor(tcell.ColorBlue)
		statusBar.SetText(" [blue]Editing method[white]  |  [yellow]Shift+Tab[white] name  [yellow]F5[white] create  [yellow]Esc[white] cancel")
		self.app.SetFocus(methodDropdown)
	}

	// Focus on name input
	focusName := func() {
		methodDropdown.SetBorderColor(tcell.ColorGray)
		nameInput.SetBorderColor(tcell.ColorBlue)
		statusBar.SetText(" [blue]Editing name[white]  |  [yellow]Tab/Enter[white] method  [yellow]F5[white] create  [yellow]Esc[white] cancel")
		self.app.SetFocus(nameInput)
	}

	// Name input handlers
	nameInput.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			closeModal()
			return nil
		case tcell.KeyTab, tcell.KeyEnter:
			focusMethod()
			return nil
		case tcell.KeyF5:
			createRequest()
			return nil
		}
		return event
	})

	// Method dropdown handlers
	methodDropdown.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			closeModal()
			return nil
		case tcell.KeyBacktab:
			focusName()
			return nil
		case tcell.KeyF5:
			createRequest()
			return nil
		case tcell.KeyEnter:
			// If dropdown is not open, create request
			// If open, let it handle selection
			return event
		}
		return event
	})

	// Layout
	formFlex := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nameInput, 3, 0, true).
		AddItem(methodDropdown, 3, 0, false)

	modal := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexColumn).
			AddItem(nil, 0, 1, false).
			AddItem(formFlex, 60, 0, true).
			AddItem(nil, 0, 1, false), 6, 0, true).
		AddItem(statusBar, 1, 0, false).
		AddItem(nil, 0, 1, false)

	self.app.SetRoot(modal, true)
	focusName()
}

func (self *Gui) copyAsCurl() {
	if self.selectedRequest == nil {
		self.showResponse("[yellow]Select a request first[white]", false)
		return
	}

	curl := self.curlGenerator.Generate(self.selectedRequest.Request)
	self.showResponse("[yellow]cURL command:[white]\n\n"+curl, true)
}

// copyRequest duplicates the currently selected request with a new name
func (self *Gui) copyRequest() {
	collection := self.collectionManager.GetActiveCollection()
	if collection == nil {
		self.showResponse("[red]"+self.tr.NoCollectionSelected+"[white]", false)
		return
	}

	if self.selectedRequest == nil {
		self.showResponse("[yellow]Select a request first[white]", false)
		return
	}

	// Input modal for new request name
	input := tview.NewInputField()
	input.SetLabel(self.tr.EnterRequestName + " ")
	input.SetFieldWidth(40)
	input.SetText(self.selectedRequest.Name + " (copy)")
	input.SetDoneFunc(func(key tcell.Key) {
		if key == tcell.KeyEnter {
			name := input.GetText()
			if name != "" {
				// Deep copy the request
				originalReq := self.selectedRequest.Request
				newReq := &collections.Request{
					Method:      originalReq.Method,
					Description: originalReq.Description,
				}

				// Copy URL
				if originalReq.URL != nil {
					newReq.URL = &collections.URL{
						Raw:      originalReq.URL.Raw,
						Protocol: originalReq.URL.Protocol,
					}
					// Copy host
					if len(originalReq.URL.Host) > 0 {
						newReq.URL.Host = make([]string, len(originalReq.URL.Host))
						copy(newReq.URL.Host, originalReq.URL.Host)
					}
					// Copy path
					if len(originalReq.URL.Path) > 0 {
						newReq.URL.Path = make([]string, len(originalReq.URL.Path))
						copy(newReq.URL.Path, originalReq.URL.Path)
					}
					// Copy query params
					if len(originalReq.URL.Query) > 0 {
						newReq.URL.Query = make([]collections.KeyValue, len(originalReq.URL.Query))
						copy(newReq.URL.Query, originalReq.URL.Query)
					}
					// Copy variables
					if len(originalReq.URL.Variable) > 0 {
						newReq.URL.Variable = make([]collections.KeyValue, len(originalReq.URL.Variable))
						copy(newReq.URL.Variable, originalReq.URL.Variable)
					}
				}

				// Copy headers
				if len(originalReq.Header) > 0 {
					newReq.Header = make([]collections.Header, len(originalReq.Header))
					copy(newReq.Header, originalReq.Header)
				}

				// Copy body
				if originalReq.Body != nil {
					newReq.Body = &collections.Body{
						Mode: originalReq.Body.Mode,
						Raw:  originalReq.Body.Raw,
					}
					if len(originalReq.Body.URLEncoded) > 0 {
						newReq.Body.URLEncoded = make([]collections.KeyValue, len(originalReq.Body.URLEncoded))
						copy(newReq.Body.URLEncoded, originalReq.Body.URLEncoded)
					}
					if len(originalReq.Body.FormData) > 0 {
						newReq.Body.FormData = make([]collections.FormData, len(originalReq.Body.FormData))
						copy(newReq.Body.FormData, originalReq.Body.FormData)
					}
					if originalReq.Body.Options != nil {
						newReq.Body.Options = &collections.BodyOptions{
							Raw: originalReq.Body.Options.Raw,
						}
					}
				}

				// Copy auth
				if originalReq.Auth != nil {
					newReq.Auth = &collections.Auth{
						Type: originalReq.Auth.Type,
					}
					if len(originalReq.Auth.Basic) > 0 {
						newReq.Auth.Basic = make([]collections.KeyValue, len(originalReq.Auth.Basic))
						copy(newReq.Auth.Basic, originalReq.Auth.Basic)
					}
					if len(originalReq.Auth.Bearer) > 0 {
						newReq.Auth.Bearer = make([]collections.KeyValue, len(originalReq.Auth.Bearer))
						copy(newReq.Auth.Bearer, originalReq.Auth.Bearer)
					}
					if len(originalReq.Auth.APIKey) > 0 {
						newReq.Auth.APIKey = make([]collections.KeyValue, len(originalReq.Auth.APIKey))
						copy(newReq.Auth.APIKey, originalReq.Auth.APIKey)
					}
					if len(originalReq.Auth.OAuth2) > 0 {
						newReq.Auth.OAuth2 = make([]collections.KeyValue, len(originalReq.Auth.OAuth2))
						copy(newReq.Auth.OAuth2, originalReq.Auth.OAuth2)
					}
					if len(originalReq.Auth.AWSv4) > 0 {
						newReq.Auth.AWSv4 = make([]collections.KeyValue, len(originalReq.Auth.AWSv4))
						copy(newReq.Auth.AWSv4, originalReq.Auth.AWSv4)
					}
				}

				// Add to collection
				collection.AddRequest(name, newReq)
				self.collectionManager.SaveCollection(collection)
				self.loadRequests()
				self.showResponse("[green]"+self.tr.RequestCopied+"[white]: "+name, false)
			}
		}
		self.app.SetRoot(self.mainFlex, true)
		self.app.SetFocus(self.requestsView)
	})

	input.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			self.app.SetRoot(self.mainFlex, true)
			self.app.SetFocus(self.requestsView)
			return nil
		}
		return event
	})

	modal := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexColumn).
			AddItem(nil, 0, 1, false).
			AddItem(input, 60, 0, true).
			AddItem(nil, 0, 1, false), 3, 0, true).
		AddItem(nil, 0, 1, false)

	self.app.SetRoot(modal, true)
	self.app.SetFocus(input)
}

func (self *Gui) getMethodColorTag(method string) string {
	colors := map[string]string{
		"GET":     "green",
		"POST":    "yellow",
		"PUT":     "blue",
		"PATCH":   "cyan",
		"DELETE":  "red",
		"HEAD":    "purple",
		"OPTIONS": "white",
	}
	if c, ok := colors[method]; ok {
		return c
	}
	return "white"
}

func (self *Gui) getStatusColorTag(code int) string {
	switch {
	case code >= 200 && code < 300:
		return "green"
	case code >= 300 && code < 400:
		return "cyan"
	case code >= 400 && code < 500:
		return "yellow"
	case code >= 500:
		return "red"
	default:
		return "white"
	}
}

func (self *Gui) importCurl() {
	collection := self.collectionManager.GetActiveCollection()
	if collection == nil {
		self.showResponse("[red]Select a collection first (press 'n' on Collections panel)[white]", false)
		return
	}

	// Status bar for import dialog
	importStatusBar := tview.NewTextView()
	importStatusBar.SetDynamicColors(true)

	// Helper to close modal
	closeModal := func() {
		self.app.SetRoot(self.mainFlex, true)
		self.app.SetFocus(self.collectionsView)
	}

	// Helper to do import
	doImport := func(curlCmd, requestName string) {
		if requestName == "" {
			requestName = "Imported Request"
		}
		if curlCmd == "" {
			self.app.SetRoot(self.mainFlex, true)
			self.showResponse("[red]Import error:[white] curl command is empty", false)
			return
		}

		req, err := codegen.ParseCurl(curlCmd)
		if err != nil {
			self.app.SetRoot(self.mainFlex, true)
			self.showResponse(fmt.Sprintf("[red]Import error:[white] %s", err.Error()), false)
			return
		}

		// Add to collection
		collection.AddRequest(requestName, req)
		self.collectionManager.SaveCollection(collection)
		self.loadRequests()

		self.app.SetRoot(self.mainFlex, true)
		self.app.SetFocus(self.requestsView)
		self.showResponse(fmt.Sprintf("[green]Imported:[white] %s %s", req.Method, req.URL.Raw), false)
	}

	// Create a text area for pasting curl command
	curlInput := tview.NewTextArea()
	curlInput.SetBorder(true)
	curlInput.SetTitle(" curl command ")
	curlInput.SetBorderColor(tcell.ColorGray)
	curlInput.SetPlaceholder("curl -X POST 'https://api.example.com' -H 'Content-Type: application/json' -d '{\"key\": \"value\"}'")

	// Request name input
	nameInput := tview.NewInputField()
	nameInput.SetLabel(" Name: ")
	nameInput.SetFieldWidth(50)
	nameInput.SetText("Imported Request")
	nameInput.SetBorder(true)
	nameInput.SetTitle(" request name ")
	nameInput.SetBorderColor(tcell.ColorBlue)

	// Update status bar based on focused field
	updateNameStatus := func() {
		nameInput.SetBorderColor(tcell.ColorBlue)
		curlInput.SetBorderColor(tcell.ColorGray)
		importStatusBar.SetText(" [blue]Editing name[white]  |  [yellow]Tab/Enter[white] curl field  [yellow]F5[white] import  [yellow]Ctrl+V[white] paste  [yellow]Esc[white] cancel")
	}

	updateCurlStatus := func() {
		nameInput.SetBorderColor(tcell.ColorGray)
		curlInput.SetBorderColor(tcell.ColorBlue)
		importStatusBar.SetText(" [blue]Editing curl[white]  |  [yellow]F5[white] import  [yellow]Shift+Tab[white] name field  [yellow]Ctrl+V[white] paste  [yellow]Esc[white] cancel")
	}

	// Handle key events for curl input
	curlInput.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			closeModal()
			return nil
		case tcell.KeyBacktab:
			updateNameStatus()
			self.app.SetFocus(nameInput)
			return nil
		case tcell.KeyCtrlV:
			clipText := clipboard.Read(clipboard.FmtText)
			if len(clipText) > 0 {
				currentText := curlInput.GetText()
				curlInput.SetText(currentText+string(clipText), true)
			}
			return nil
		case tcell.KeyCtrlJ, tcell.KeyCtrlM, tcell.KeyF5:
			// Ctrl+J, Ctrl+M (Ctrl+Enter alternatives), or F5 to import
			doImport(curlInput.GetText(), nameInput.GetText())
			return nil
		case tcell.KeyEnter:
			// Check for Ctrl modifier (may work on some terminals)
			if event.Modifiers()&tcell.ModCtrl != 0 {
				doImport(curlInput.GetText(), nameInput.GetText())
				return nil
			}
			// Plain Enter adds newline (default behavior)
		}
		return event
	})

	// Handle key events for name input
	nameInput.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			closeModal()
			return nil
		case tcell.KeyTab, tcell.KeyDown:
			updateCurlStatus()
			self.app.SetFocus(curlInput)
			return nil
		case tcell.KeyCtrlJ, tcell.KeyCtrlM, tcell.KeyF5:
			// Ctrl+J, Ctrl+M (Ctrl+Enter alternatives), or F5 to import
			doImport(curlInput.GetText(), nameInput.GetText())
			return nil
		case tcell.KeyEnter:
			// Check for Ctrl modifier (may work on some terminals)
			if event.Modifiers()&tcell.ModCtrl != 0 {
				doImport(curlInput.GetText(), nameInput.GetText())
				return nil
			}
			// Plain Enter goes to curl field
			updateCurlStatus()
			self.app.SetFocus(curlInput)
			return nil
		case tcell.KeyCtrlV:
			clipText := clipboard.Read(clipboard.FmtText)
			if len(clipText) > 0 {
				currentText := nameInput.GetText()
				nameInput.SetText(currentText + string(clipText))
			}
			return nil
		}
		return event
	})

	// Create form layout
	form := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nameInput, 3, 0, true).
		AddItem(curlInput, 0, 1, false).
		AddItem(importStatusBar, 1, 0, false)

	form.SetBorder(true)
	form.SetTitle(" Import cURL ")
	form.SetBorderColor(tcell.ColorGreen)

	// Modal layout
	modal := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nil, 2, 0, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexColumn).
			AddItem(nil, 5, 0, false).
			AddItem(form, 0, 1, true).
			AddItem(nil, 5, 0, false), 0, 1, true).
		AddItem(nil, 2, 0, false)

	// Set initial status
	updateNameStatus()

	self.app.SetRoot(modal, true)
	self.app.SetFocus(nameInput)
}
