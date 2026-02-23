package gui

import (
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/lazyapi/lazyapi/pkg/collections"
	"github.com/rivo/tview"
)

// requestEditWizard holds the state for the 3-step request edit wizard
type requestEditWizard struct {
	gui        *Gui
	collection *collections.Collection
	step       int // 1, 2, 3

	// Step 1 components
	nameInput      *tview.InputField
	descInput      *tview.TextArea
	methodDropdown *tview.DropDown

	// Step 2 components
	headersArea *tview.TextArea

	// Step 3 components
	bodyModeDropdown *tview.DropDown
	bodyLangDropdown *tview.DropDown
	bodyArea         *tview.TextArea

	// Track current body language for conversion
	currentBodyLang string

	// Shared components
	statusBar *tview.TextView
	formFlex  *tview.Flex
	modal     *tview.Flex

	// Track focus within each step
	focusedField int
}

// showEditRequestModal shows a 3-step wizard to edit request
func (self *Gui) showEditRequestModal() {
	if self.selectedRequest == nil {
		self.showResponse("[red]Select a request first[white]", false)
		return
	}

	collection := self.collectionManager.GetActiveCollection()
	if collection == nil {
		self.showResponse("[red]No collection selected[white]", false)
		return
	}

	w := &requestEditWizard{
		gui:        self,
		collection: collection,
		step:       1,
	}

	w.initComponents()
	w.showStep1()
}

func (w *requestEditWizard) initComponents() {
	// === Step 1: Name, Method, Description ===
	w.nameInput = tview.NewInputField()
	w.nameInput.SetLabel("Name: ")
	w.nameInput.SetFieldWidth(50)
	w.nameInput.SetText(w.gui.selectedRequest.Name)
	w.nameInput.SetBorder(true)

	w.descInput = tview.NewTextArea()
	w.descInput.SetTitle(" Description ")
	w.descInput.SetBorder(true)
	if w.gui.selectedRequest.Request.Description != "" {
		w.descInput.SetText(w.gui.selectedRequest.Request.Description, true)
	}
	w.descInput.SetPlaceholder("Optional description...")

	w.methodDropdown = tview.NewDropDown()
	w.methodDropdown.SetLabel("Method: ")
	w.methodDropdown.SetFieldWidth(12)
	w.methodDropdown.SetBorder(true)
	methods := []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}
	w.methodDropdown.SetOptions(methods, nil)
	for i, m := range methods {
		if m == w.gui.selectedRequest.Request.Method {
			w.methodDropdown.SetCurrentOption(i)
			break
		}
	}

	// === Step 2: Headers ===
	w.headersArea = tview.NewTextArea()
	w.headersArea.SetTitle(" Headers (key: value per line, # to disable) ")
	w.headersArea.SetBorder(true)
	w.headersArea.SetText(w.headersToBulk(), true)

	// === Step 3: Body ===
	w.bodyModeDropdown = tview.NewDropDown()
	w.bodyModeDropdown.SetLabel("Body Type: ")
	w.bodyModeDropdown.SetFieldWidth(25)
	w.bodyModeDropdown.SetBorder(true)
	modes := []string{"none", "raw", "form-data", "x-www-form-urlencoded"}
	w.bodyModeDropdown.SetOptions(modes, nil)
	w.setCurrentBodyMode()

	w.bodyLangDropdown = tview.NewDropDown()
	w.bodyLangDropdown.SetLabel("Raw Type: ")
	w.bodyLangDropdown.SetFieldWidth(15)
	w.bodyLangDropdown.SetBorder(true)
	langs := []string{"json", "xml", "yaml", "text", "html"}
	w.bodyLangDropdown.SetOptions(langs, func(text string, index int) {
		// Convert body content when language changes
		if w.currentBodyLang != text {
			currentContent := w.bodyArea.GetText()
			if converted, ok := convertBodyFormat(currentContent, w.currentBodyLang, text); ok {
				w.bodyArea.SetText(converted, true)
			}
			w.currentBodyLang = text
			w.bodyArea.SetTitle(" Body Content [" + text + "] ")
		}
	})
	w.setCurrentBodyLang()

	w.bodyArea = tview.NewTextArea()
	w.bodyArea.SetTitle(" Body Content ")
	w.bodyArea.SetBorder(true)
	w.bodyArea.SetText(w.getBodyContent(), true)

	// === Status Bar ===
	w.statusBar = tview.NewTextView()
	w.statusBar.SetDynamicColors(true)
}

func (w *requestEditWizard) headersToBulk() string {
	var sb strings.Builder
	for _, h := range w.gui.selectedRequest.Request.Header {
		prefix := ""
		if h.Disabled {
			prefix = "# "
		}
		sb.WriteString(fmt.Sprintf("%s%s: %s\n", prefix, h.Key, h.Value))
	}
	return sb.String()
}

func (w *requestEditWizard) parseBulkHeaders() []collections.Header {
	var headers []collections.Header
	lines := strings.Split(w.headersArea.GetText(), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		disabled := false
		if strings.HasPrefix(line, "#") {
			disabled = true
			line = strings.TrimPrefix(line, "#")
			line = strings.TrimSpace(line)
		}
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])
		if key != "" {
			headers = append(headers, collections.Header{
				Key:      key,
				Value:    value,
				Disabled: disabled,
			})
		}
	}
	return headers
}

func (w *requestEditWizard) setCurrentBodyMode() {
	currentMode := "none"
	if w.gui.selectedRequest.Request.Body != nil {
		mode := w.gui.selectedRequest.Request.Body.Mode
		switch mode {
		case "formdata":
			currentMode = "form-data"
		case "urlencoded":
			currentMode = "x-www-form-urlencoded"
		case "raw":
			currentMode = "raw"
		}
	}
	modes := []string{"none", "raw", "form-data", "x-www-form-urlencoded"}
	for i, m := range modes {
		if m == currentMode {
			w.bodyModeDropdown.SetCurrentOption(i)
			break
		}
	}
}

func (w *requestEditWizard) setCurrentBodyLang() {
	w.currentBodyLang = "json"
	if w.gui.selectedRequest.Request.Body != nil && w.gui.selectedRequest.Request.Body.Options != nil {
		w.currentBodyLang = w.gui.selectedRequest.Request.Body.Options.Raw.Language
	}
	langs := []string{"json", "xml", "yaml", "text", "html"}
	for i, l := range langs {
		if l == w.currentBodyLang {
			w.bodyLangDropdown.SetCurrentOption(i)
			break
		}
	}
}

func (w *requestEditWizard) getBodyContent() string {
	if w.gui.selectedRequest.Request.Body == nil {
		return ""
	}
	return w.gui.selectedRequest.Request.Body.Raw
}

func (w *requestEditWizard) closeModal() {
	w.gui.app.SetRoot(w.gui.mainFlex, true)
	w.gui.app.SetFocus(w.gui.requestsView)
}

func (w *requestEditWizard) saveAll() {
	// Step 1 data
	newName := w.nameInput.GetText()
	if newName == "" {
		return
	}
	w.gui.selectedRequest.Item.Name = newName
	w.gui.selectedRequest.Name = newName
	w.gui.selectedRequest.Request.Description = w.descInput.GetText()
	_, method := w.methodDropdown.GetCurrentOption()
	w.gui.selectedRequest.Request.Method = method

	// Step 2 data - Headers
	w.gui.selectedRequest.Request.Header = w.parseBulkHeaders()

	// Step 3 data - Body
	_, modeText := w.bodyModeDropdown.GetCurrentOption()
	_, langText := w.bodyLangDropdown.GetCurrentOption()

	mode := modeText
	switch modeText {
	case "form-data":
		mode = "formdata"
	case "x-www-form-urlencoded":
		mode = "urlencoded"
	}

	if mode == "none" {
		w.gui.selectedRequest.Request.Body = nil
	} else {
		if w.gui.selectedRequest.Request.Body == nil {
			w.gui.selectedRequest.Request.Body = &collections.Body{}
		}
		w.gui.selectedRequest.Request.Body.Mode = mode
		w.gui.selectedRequest.Request.Body.Raw = w.bodyArea.GetText()

		if mode == "raw" {
			w.gui.selectedRequest.Request.Body.Options = &collections.BodyOptions{
				Raw: collections.RawOptions{Language: langText},
			}
		}
	}

	// Save collection
	w.gui.collectionManager.SaveCollection(w.collection)
	w.gui.loadRequests()
	w.gui.loadRequestToView()
	w.gui.updateBodyTitle()
	w.gui.showResponse("[green]Request saved[white]: "+newName, false)
	w.closeModal()
}

// === Step 1: Name, Method, Description ===
func (w *requestEditWizard) showStep1() {
	w.step = 1
	w.focusedField = 0

	w.formFlex = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(w.nameInput, 3, 0, true).
		AddItem(w.descInput, 5, 0, false).
		AddItem(w.methodDropdown, 3, 0, false)
	w.formFlex.SetBorder(true)
	w.formFlex.SetTitle(" Edit Request - Step 1/3: Basic Info ")
	w.formFlex.SetBorderColor(tcell.ColorYellow)

	w.modal = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexColumn).
			AddItem(nil, 0, 1, false).
			AddItem(w.formFlex, 70, 0, true).
			AddItem(nil, 0, 1, false), 13, 0, true).
		AddItem(w.statusBar, 1, 0, false).
		AddItem(nil, 0, 1, false)

	w.setupStep1Handlers()
	w.updateStep1Focus()
	w.gui.app.SetRoot(w.modal, true)
	w.gui.app.SetFocus(w.nameInput)
}

func (w *requestEditWizard) updateStep1Focus() {
	w.nameInput.SetBorderColor(tcell.ColorGray)
	w.descInput.SetBorderColor(tcell.ColorGray)
	w.methodDropdown.SetBorderColor(tcell.ColorGray)

	switch w.focusedField {
	case 0:
		w.nameInput.SetBorderColor(tcell.ColorBlue)
		w.statusBar.SetText(" [blue]Step 1/3[white]  |  [yellow]Tab[white] next field  [yellow]>[white] next step  [yellow]Esc[white] cancel")
	case 1:
		w.descInput.SetBorderColor(tcell.ColorBlue)
		w.statusBar.SetText(" [blue]Step 1/3[white]  |  [yellow]Tab[white] next  [yellow]Shift+Tab[white] prev  [yellow]>[white] next step  [yellow]Esc[white] cancel")
	case 2:
		w.methodDropdown.SetBorderColor(tcell.ColorBlue)
		w.statusBar.SetText(" [blue]Step 1/3[white]  |  [yellow]Shift+Tab[white] prev  [yellow]>[white] next step  [yellow]Esc[white] cancel")
	}
}

func (w *requestEditWizard) setupStep1Handlers() {
	w.nameInput.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			w.closeModal()
			return nil
		case tcell.KeyTab, tcell.KeyEnter:
			w.focusedField = 1
			w.updateStep1Focus()
			w.gui.app.SetFocus(w.descInput)
			return nil
		}
		if event.Rune() == '>' {
			w.showStep2()
			return nil
		}
		return event
	})

	w.descInput.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			w.closeModal()
			return nil
		case tcell.KeyTab:
			w.focusedField = 2
			w.updateStep1Focus()
			w.gui.app.SetFocus(w.methodDropdown)
			return nil
		case tcell.KeyBacktab:
			w.focusedField = 0
			w.updateStep1Focus()
			w.gui.app.SetFocus(w.nameInput)
			return nil
		}
		if event.Rune() == '>' {
			w.showStep2()
			return nil
		}
		return event
	})

	w.methodDropdown.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			w.closeModal()
			return nil
		case tcell.KeyBacktab:
			w.focusedField = 1
			w.updateStep1Focus()
			w.gui.app.SetFocus(w.descInput)
			return nil
		case tcell.KeyTab:
			w.showStep2()
			return nil
		}
		if event.Rune() == '>' {
			w.showStep2()
			return nil
		}
		return event
	})
}

// === Step 2: Headers ===
func (w *requestEditWizard) showStep2() {
	w.step = 2
	w.focusedField = 0

	w.formFlex = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(w.headersArea, 0, 1, true)
	w.formFlex.SetBorder(true)
	w.formFlex.SetTitle(" Edit Request - Step 2/3: Headers ")
	w.formFlex.SetBorderColor(tcell.ColorYellow)

	w.modal = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexColumn).
			AddItem(nil, 0, 1, false).
			AddItem(w.formFlex, 70, 0, true).
			AddItem(nil, 0, 1, false), 15, 0, true).
		AddItem(w.statusBar, 1, 0, false).
		AddItem(nil, 0, 1, false)

	w.setupStep2Handlers()
	w.statusBar.SetText(" [blue]Step 2/3[white]  |  [yellow]<[white] prev step  [yellow]>[white] next step  [yellow]Esc[white] cancel")
	w.headersArea.SetBorderColor(tcell.ColorBlue)
	w.gui.app.SetRoot(w.modal, true)
	w.gui.app.SetFocus(w.headersArea)
}

func (w *requestEditWizard) setupStep2Handlers() {
	w.headersArea.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			w.closeModal()
			return nil
		}
		if event.Rune() == '<' {
			w.showStep1()
			return nil
		}
		if event.Rune() == '>' {
			w.showStep3()
			return nil
		}
		return event
	})
}

// === Step 3: Body ===
func (w *requestEditWizard) showStep3() {
	w.step = 3
	w.focusedField = 0

	w.formFlex = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(tview.NewFlex().SetDirection(tview.FlexColumn).
			AddItem(w.bodyModeDropdown, 0, 1, true).
			AddItem(w.bodyLangDropdown, 0, 1, false), 3, 0, true).
		AddItem(w.bodyArea, 0, 1, false)
	w.formFlex.SetBorder(true)
	w.formFlex.SetTitle(" Edit Request - Step 3/3: Body ")
	w.formFlex.SetBorderColor(tcell.ColorYellow)

	w.modal = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexColumn).
			AddItem(nil, 0, 1, false).
			AddItem(w.formFlex, 70, 0, true).
			AddItem(nil, 0, 1, false), 18, 0, true).
		AddItem(w.statusBar, 1, 0, false).
		AddItem(nil, 0, 1, false)

	w.setupStep3Handlers()
	w.updateStep3Focus()
	w.gui.app.SetRoot(w.modal, true)
	w.gui.app.SetFocus(w.bodyModeDropdown)
}

func (w *requestEditWizard) updateStep3Focus() {
	w.bodyModeDropdown.SetBorderColor(tcell.ColorGray)
	w.bodyLangDropdown.SetBorderColor(tcell.ColorGray)
	w.bodyArea.SetBorderColor(tcell.ColorGray)

	switch w.focusedField {
	case 0:
		w.bodyModeDropdown.SetBorderColor(tcell.ColorBlue)
		w.statusBar.SetText(" [blue]Step 3/3[white]  |  [yellow]<[white] prev step  [yellow]Tab[white] next field  [yellow]F5[white] save  [yellow]Esc[white] cancel")
	case 1:
		w.bodyLangDropdown.SetBorderColor(tcell.ColorBlue)
		w.statusBar.SetText(" [blue]Step 3/3[white]  |  [yellow]<[white] prev step  [yellow]Tab[white] next  [yellow]Shift+Tab[white] prev  [yellow]F5[white] save  [yellow]Esc[white] cancel")
	case 2:
		w.bodyArea.SetBorderColor(tcell.ColorBlue)
		w.statusBar.SetText(" [blue]Step 3/3[white]  |  [yellow]<[white] prev step  [yellow]Shift+Tab[white] prev field  [yellow]F5[white] save  [yellow]Esc[white] cancel")
	}
}

func (w *requestEditWizard) setupStep3Handlers() {
	w.bodyModeDropdown.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			w.closeModal()
			return nil
		case tcell.KeyTab:
			w.focusedField = 1
			w.updateStep3Focus()
			w.gui.app.SetFocus(w.bodyLangDropdown)
			return nil
		case tcell.KeyF5:
			w.saveAll()
			return nil
		}
		if event.Rune() == '<' {
			w.showStep2()
			return nil
		}
		return event
	})

	w.bodyLangDropdown.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			w.closeModal()
			return nil
		case tcell.KeyTab:
			w.focusedField = 2
			w.updateStep3Focus()
			w.gui.app.SetFocus(w.bodyArea)
			return nil
		case tcell.KeyBacktab:
			w.focusedField = 0
			w.updateStep3Focus()
			w.gui.app.SetFocus(w.bodyModeDropdown)
			return nil
		case tcell.KeyF5:
			w.saveAll()
			return nil
		}
		if event.Rune() == '<' {
			w.showStep2()
			return nil
		}
		return event
	})

	w.bodyArea.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			w.closeModal()
			return nil
		case tcell.KeyBacktab:
			w.focusedField = 1
			w.updateStep3Focus()
			w.gui.app.SetFocus(w.bodyLangDropdown)
			return nil
		case tcell.KeyF5:
			w.saveAll()
			return nil
		}
		if event.Rune() == '<' {
			w.showStep2()
			return nil
		}
		return event
	})
}

// showEditCollectionModal shows a modal to edit the collection name and description
func (self *Gui) showEditCollectionModal() {
	collection := self.collectionManager.GetActiveCollection()
	if collection == nil {
		self.showResponse("[red]Select a collection first[white]", false)
		return
	}

	// Name input
	nameInput := tview.NewInputField()
	nameInput.SetLabel("Name: ")
	nameInput.SetFieldWidth(50)
	nameInput.SetText(collection.Info.Name)
	nameInput.SetBorder(true)
	nameInput.SetBorderColor(tcell.ColorBlue)

	// Description input
	descInput := tview.NewTextArea()
	descInput.SetTitle(" Description ")
	descInput.SetBorder(true)
	descInput.SetBorderColor(tcell.ColorGray)
	if collection.Info.Description != "" {
		descInput.SetText(collection.Info.Description, true)
	}
	descInput.SetPlaceholder("Optional description for this collection...")

	// Status bar
	statusBar := tview.NewTextView()
	statusBar.SetDynamicColors(true)
	statusBar.SetText(" [yellow]Tab[white] next field  [yellow]F5[white] save  [yellow]Esc[white] cancel")

	// Track which field is focused
	focusedField := 0 // 0=name, 1=description

	// Close modal
	closeModal := func() {
		self.app.SetRoot(self.mainFlex, true)
		self.app.SetFocus(self.collectionsView)
	}

	// Save changes
	saveChanges := func() {
		newName := nameInput.GetText()
		if newName == "" {
			return
		}

		// Update collection
		collection.Info.Name = newName
		collection.Info.Description = descInput.GetText()
		collection.Modified = true

		// Save collection
		self.collectionManager.SaveCollection(collection)
		self.loadCollections()
		self.showResponse("[green]Collection updated[white]: "+newName, false)
		closeModal()
	}

	// Update border colors based on focus
	updateFocusStyles := func() {
		nameInput.SetBorderColor(tcell.ColorGray)
		descInput.SetBorderColor(tcell.ColorGray)

		if focusedField == 0 {
			nameInput.SetBorderColor(tcell.ColorBlue)
			statusBar.SetText(" [blue]Editing name[white]  |  [yellow]Tab[white] description  [yellow]F5[white] save  [yellow]Esc[white] cancel")
		} else {
			descInput.SetBorderColor(tcell.ColorBlue)
			statusBar.SetText(" [blue]Editing description[white]  |  [yellow]Shift+Tab[white] name  [yellow]F5[white] save  [yellow]Esc[white] cancel")
		}
	}

	// Name input handlers
	nameInput.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			closeModal()
			return nil
		case tcell.KeyTab, tcell.KeyEnter:
			focusedField = 1
			updateFocusStyles()
			self.app.SetFocus(descInput)
			return nil
		case tcell.KeyF5:
			saveChanges()
			return nil
		}
		return event
	})

	// Description input handlers
	descInput.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			closeModal()
			return nil
		case tcell.KeyBacktab:
			focusedField = 0
			updateFocusStyles()
			self.app.SetFocus(nameInput)
			return nil
		case tcell.KeyF5:
			saveChanges()
			return nil
		}
		return event
	})

	// Layout
	formFlex := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nameInput, 3, 0, true).
		AddItem(descInput, 8, 0, false)
	formFlex.SetBorder(true)
	formFlex.SetTitle(" Edit Collection ")
	formFlex.SetBorderColor(tcell.ColorYellow)

	modal := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexColumn).
			AddItem(nil, 0, 1, false).
			AddItem(formFlex, 70, 0, true).
			AddItem(nil, 0, 1, false), 13, 0, true).
		AddItem(statusBar, 1, 0, false).
		AddItem(nil, 0, 1, false)

	self.app.SetRoot(modal, true)
	self.app.SetFocus(nameInput)
	updateFocusStyles()
}
