package gui

import (
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/lazyapi/lazyapi/pkg/collections"
	"github.com/rivo/tview"
)

// BodyMode represents the body format mode
type BodyMode string

const (
	BodyModeRaw        BodyMode = "raw"
	BodyModeFormData   BodyMode = "formdata"
	BodyModeURLEncoded BodyMode = "urlencoded"
	BodyModeNone       BodyMode = "none"
)

// RawLanguage represents the raw body language
type RawLanguage string

const (
	RawLangJSON RawLanguage = "json"
	RawLangXML  RawLanguage = "xml"
	RawLangText RawLanguage = "text"
	RawLangYAML RawLanguage = "yaml"
	RawLangHTML RawLanguage = "html"
)

// showBodyFormatModal shows a modal to select body format
func (self *Gui) showBodyFormatModal() {
	if self.selectedRequest == nil {
		self.showResponse("[red]Select a request first[white]", false)
		return
	}

	// Current mode
	currentMode := BodyModeNone
	currentLang := RawLangJSON
	if self.selectedRequest.Request.Body != nil {
		currentMode = BodyMode(self.selectedRequest.Request.Body.Mode)
		if self.selectedRequest.Request.Body.Options != nil {
			currentLang = RawLanguage(self.selectedRequest.Request.Body.Options.Raw.Language)
		}
	}

	// Track selected language for conversion
	selectedLang := string(currentLang)

	// Mode dropdown
	modeDropdown := tview.NewDropDown()
	modeDropdown.SetLabel("Body Type: ")
	modeDropdown.SetFieldWidth(20)
	modeDropdown.SetBorder(true)
	modeDropdown.SetBorderColor(tcell.ColorBlue)

	modes := []string{"none", "raw", "form-data", "x-www-form-urlencoded"}
	modeDropdown.SetOptions(modes, nil)

	// Set current mode
	for i, m := range modes {
		normalizedMode := strings.ReplaceAll(string(currentMode), "formdata", "form-data")
		normalizedMode = strings.ReplaceAll(normalizedMode, "urlencoded", "x-www-form-urlencoded")
		if m == normalizedMode || (m == "none" && currentMode == "") {
			modeDropdown.SetCurrentOption(i)
			break
		}
	}

	// Raw language dropdown (only visible when mode is raw)
	langDropdown := tview.NewDropDown()
	langDropdown.SetLabel("Raw Type: ")
	langDropdown.SetFieldWidth(15)
	langDropdown.SetBorder(true)
	langDropdown.SetBorderColor(tcell.ColorGray)

	langs := []string{"json", "xml", "yaml", "text", "html"}
	langDropdown.SetOptions(langs, func(text string, index int) {
		// Convert body content when language changes
		if selectedLang != text && self.selectedRequest.Request.Body != nil {
			currentContent := self.selectedRequest.Request.Body.Raw
			if converted, ok := convertBodyFormat(currentContent, selectedLang, text); ok {
				self.selectedRequest.Request.Body.Raw = converted
				self.bodyView.SetText(converted, true)
			}
			selectedLang = text
		}
	})

	// Set current language
	for i, l := range langs {
		if l == string(currentLang) {
			langDropdown.SetCurrentOption(i)
			break
		}
	}

	// Status bar
	statusBar := tview.NewTextView()
	statusBar.SetDynamicColors(true)
	statusBar.SetText(" [yellow]Tab[white] next field  [yellow]Enter/F5[white] apply  [yellow]Esc[white] cancel")

	// Close modal
	closeModal := func() {
		self.app.SetRoot(self.mainFlex, true)
		self.app.SetFocus(self.bodyView)
	}

	// Apply changes
	applyChanges := func() {
		_, modeText := modeDropdown.GetCurrentOption()
		_, langText := langDropdown.GetCurrentOption()

		// Convert mode text to internal format
		mode := modeText
		switch modeText {
		case "form-data":
			mode = "formdata"
		case "x-www-form-urlencoded":
			mode = "urlencoded"
		}

		if mode == "none" {
			self.selectedRequest.Request.Body = nil
		} else {
			if self.selectedRequest.Request.Body == nil {
				self.selectedRequest.Request.Body = &collections.Body{}
			}
			self.selectedRequest.Request.Body.Mode = mode

			if mode == "raw" {
				self.selectedRequest.Request.Body.Options = &collections.BodyOptions{
					Raw: collections.RawOptions{Language: langText},
				}
			}
		}

		// Save collection
		collection := self.collectionManager.GetActiveCollection()
		if collection != nil {
			self.collectionManager.SaveCollection(collection)
		}

		self.updateBodyTitle()
		self.showResponse("[green]Body format updated[white]: "+modeText, false)
		closeModal()
	}

	focusedField := 0 // 0=mode, 1=language

	updateFocusStyles := func() {
		modeDropdown.SetBorderColor(tcell.ColorGray)
		langDropdown.SetBorderColor(tcell.ColorGray)

		if focusedField == 0 {
			modeDropdown.SetBorderColor(tcell.ColorBlue)
			statusBar.SetText(" [blue]Select body type[white]  |  [yellow]Tab[white] raw type  [yellow]Enter/F5[white] apply  [yellow]Esc[white] cancel")
		} else {
			langDropdown.SetBorderColor(tcell.ColorBlue)
			statusBar.SetText(" [blue]Select raw type[white]  |  [yellow]Shift+Tab[white] body type  [yellow]Enter/F5[white] apply  [yellow]Esc[white] cancel")
		}
	}

	focusMode := func() {
		focusedField = 0
		updateFocusStyles()
		self.app.SetFocus(modeDropdown)
	}

	focusLang := func() {
		focusedField = 1
		updateFocusStyles()
		self.app.SetFocus(langDropdown)
	}

	// Mode dropdown handlers
	modeDropdown.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			closeModal()
			return nil
		case tcell.KeyTab:
			focusLang()
			return nil
		case tcell.KeyF5:
			applyChanges()
			return nil
		}
		return event
	})

	// When mode changes via selection
	modeDropdown.SetSelectedFunc(func(text string, index int) {
		if text == "raw" {
			focusLang()
		} else {
			applyChanges()
		}
	})

	// Language dropdown handlers
	langDropdown.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			closeModal()
			return nil
		case tcell.KeyBacktab:
			focusMode()
			return nil
		case tcell.KeyF5:
			applyChanges()
			return nil
		}
		return event
	})

	// When language changes via selection
	langDropdown.SetSelectedFunc(func(text string, index int) {
		applyChanges()
	})

	// Layout
	formFlex := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(modeDropdown, 3, 0, true).
		AddItem(langDropdown, 3, 0, false)
	formFlex.SetBorder(true)
	formFlex.SetTitle(" Body Format ")
	formFlex.SetBorderColor(tcell.ColorYellow)

	modal := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexColumn).
			AddItem(nil, 0, 1, false).
			AddItem(formFlex, 50, 0, true).
			AddItem(nil, 0, 1, false), 8, 0, true).
		AddItem(statusBar, 1, 0, false).
		AddItem(nil, 0, 1, false)

	self.app.SetRoot(modal, true)
	focusMode()
}

// HeadersDisplayMode represents how headers are displayed/edited
type HeadersDisplayMode string

const (
	HeadersModeTable HeadersDisplayMode = "table"
	HeadersModeJSON  HeadersDisplayMode = "json"
	HeadersModeBulk  HeadersDisplayMode = "bulk"
)

// showHeadersFormatModal shows a modal to select headers display format or edit in different formats
func (self *Gui) showHeadersFormatModal() {
	if self.selectedRequest == nil {
		self.showResponse("[red]Select a request first[white]", false)
		return
	}

	// Format dropdown
	formatDropdown := tview.NewDropDown()
	formatDropdown.SetLabel("Edit as: ")
	formatDropdown.SetFieldWidth(20)
	formatDropdown.SetBorder(true)
	formatDropdown.SetBorderColor(tcell.ColorBlue)

	formats := []string{"Table (default)", "JSON", "Bulk Edit (key:value)"}
	formatDropdown.SetOptions(formats, nil)
	formatDropdown.SetCurrentOption(0)

	// Preview/Edit area
	editArea := tview.NewTextArea()
	editArea.SetBorder(true)
	editArea.SetTitle(" Headers Preview ")
	editArea.SetBorderColor(tcell.ColorGray)

	// Status bar
	statusBar := tview.NewTextView()
	statusBar.SetDynamicColors(true)
	statusBar.SetText(" [yellow]Tab[white] edit area  [yellow]Enter[white] apply  [yellow]Esc[white] cancel")

	// Close modal
	closeModal := func() {
		self.app.SetRoot(self.mainFlex, true)
		self.app.SetFocus(self.headersView)
	}

	// Convert headers to JSON
	headersToJSON := func() string {
		if len(self.selectedRequest.Request.Header) == 0 {
			return "{\n  \n}"
		}
		var sb strings.Builder
		sb.WriteString("{\n")
		for i, h := range self.selectedRequest.Request.Header {
			prefix := ""
			if h.Disabled {
				prefix = "// "
			}
			sb.WriteString(fmt.Sprintf("  %s\"%s\": \"%s\"", prefix, h.Key, h.Value))
			if i < len(self.selectedRequest.Request.Header)-1 {
				sb.WriteString(",")
			}
			sb.WriteString("\n")
		}
		sb.WriteString("}")
		return sb.String()
	}

	// Convert headers to bulk format (key:value per line)
	headersToBulk := func() string {
		var sb strings.Builder
		for _, h := range self.selectedRequest.Request.Header {
			prefix := ""
			if h.Disabled {
				prefix = "# "
			}
			sb.WriteString(fmt.Sprintf("%s%s: %s\n", prefix, h.Key, h.Value))
		}
		return sb.String()
	}

	// Parse JSON to headers
	parseJSONHeaders := func(text string) ([]collections.Header, error) {
		var headers []collections.Header
		// Simple parsing - look for "key": "value" patterns
		lines := strings.Split(text, "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if line == "" || line == "{" || line == "}" {
				continue
			}

			disabled := false
			if strings.HasPrefix(line, "//") {
				disabled = true
				line = strings.TrimPrefix(line, "//")
				line = strings.TrimSpace(line)
			}

			// Remove trailing comma
			line = strings.TrimSuffix(line, ",")

			// Parse "key": "value"
			parts := strings.SplitN(line, ":", 2)
			if len(parts) != 2 {
				continue
			}

			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])

			// Remove quotes
			key = strings.Trim(key, "\"")
			value = strings.Trim(value, "\"")

			if key != "" {
				headers = append(headers, collections.Header{
					Key:      key,
					Value:    value,
					Disabled: disabled,
				})
			}
		}
		return headers, nil
	}

	// Parse bulk format to headers
	parseBulkHeaders := func(text string) ([]collections.Header, error) {
		var headers []collections.Header
		lines := strings.Split(text, "\n")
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
		return headers, nil
	}

	// Update preview based on selected format
	updatePreview := func() {
		idx, _ := formatDropdown.GetCurrentOption()
		switch idx {
		case 0: // Table
			editArea.SetText("(Table mode - use Ctrl+N/E/D to edit headers)", true)
			editArea.SetTitle(" Headers (Table Mode) ")
		case 1: // JSON
			editArea.SetText(headersToJSON(), true)
			editArea.SetTitle(" Headers (JSON) ")
		case 2: // Bulk
			editArea.SetText(headersToBulk(), true)
			editArea.SetTitle(" Headers (Bulk Edit) ")
		}
	}

	// Apply changes
	applyChanges := func() {
		idx, _ := formatDropdown.GetCurrentOption()
		if idx == 0 {
			// Table mode - just close
			closeModal()
			return
		}

		text := editArea.GetText()
		var headers []collections.Header
		var err error

		switch idx {
		case 1: // JSON
			headers, err = parseJSONHeaders(text)
		case 2: // Bulk
			headers, err = parseBulkHeaders(text)
		}

		if err != nil {
			self.showResponse("[red]Error parsing headers[white]", false)
			return
		}

		self.selectedRequest.Request.Header = headers

		// Save collection
		collection := self.collectionManager.GetActiveCollection()
		if collection != nil {
			self.collectionManager.SaveCollection(collection)
		}

		self.loadRequestToView()
		self.showResponse("[green]Headers updated[white]", false)
		closeModal()
	}

	// Initial preview
	updatePreview()

	focusedField := 0 // 0=dropdown, 1=editArea

	updateFocusStyles := func() {
		formatDropdown.SetBorderColor(tcell.ColorGray)
		editArea.SetBorderColor(tcell.ColorGray)

		if focusedField == 0 {
			formatDropdown.SetBorderColor(tcell.ColorBlue)
			statusBar.SetText(" [blue]Select format[white]  |  [yellow]Tab[white] edit area  [yellow]Enter[white] apply  [yellow]Esc[white] cancel")
		} else {
			editArea.SetBorderColor(tcell.ColorBlue)
			statusBar.SetText(" [blue]Editing headers[white]  |  [yellow]Shift+Tab[white] format  [yellow]F5[white] apply  [yellow]Esc[white] cancel")
		}
	}

	focusDropdown := func() {
		focusedField = 0
		updateFocusStyles()
		self.app.SetFocus(formatDropdown)
	}

	focusEditArea := func() {
		focusedField = 1
		updateFocusStyles()
		self.app.SetFocus(editArea)
	}

	// Format dropdown handlers
	formatDropdown.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			closeModal()
			return nil
		case tcell.KeyTab:
			focusEditArea()
			return nil
		case tcell.KeyF5, tcell.KeyEnter:
			// Only apply if not in dropdown selection mode
			return event
		}
		return event
	})

	// When format changes
	formatDropdown.SetSelectedFunc(func(text string, index int) {
		updatePreview()
		if index != 0 { // If not Table mode, focus edit area
			focusEditArea()
		}
	})

	// Edit area handlers
	editArea.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			closeModal()
			return nil
		case tcell.KeyBacktab:
			focusDropdown()
			return nil
		case tcell.KeyF5:
			applyChanges()
			return nil
		}
		return event
	})

	// Layout
	formFlex := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(formatDropdown, 3, 0, true).
		AddItem(editArea, 0, 1, false)
	formFlex.SetBorder(true)
	formFlex.SetTitle(" Headers Format ")
	formFlex.SetBorderColor(tcell.ColorYellow)

	modal := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexColumn).
			AddItem(nil, 0, 1, false).
			AddItem(formFlex, 70, 0, true).
			AddItem(nil, 0, 1, false), 18, 0, true).
		AddItem(statusBar, 1, 0, false).
		AddItem(nil, 0, 1, false)

	self.app.SetRoot(modal, true)
	focusDropdown()
}

// updateBodyTitle updates the body panel title to show current format
func (self *Gui) updateBodyTitle() {
	title := " " + self.tr.Body + " "

	if self.selectedRequest != nil && self.selectedRequest.Request.Body != nil {
		mode := self.selectedRequest.Request.Body.Mode
		if mode != "" {
			displayMode := mode
			switch mode {
			case "raw":
				lang := "text"
				if self.selectedRequest.Request.Body.Options != nil {
					lang = self.selectedRequest.Request.Body.Options.Raw.Language
				}
				displayMode = "raw/" + lang
			case "formdata":
				displayMode = "form-data"
			case "urlencoded":
				displayMode = "x-www-form-urlencoded"
			}
			title = " " + self.tr.Body + " [" + displayMode + "] "
		}
	}

	self.bodyView.SetTitle(title)
}

// getBodyModeDisplay returns a display string for the current body mode
func (self *Gui) getBodyModeDisplay() string {
	if self.selectedRequest == nil || self.selectedRequest.Request.Body == nil {
		return "none"
	}

	mode := self.selectedRequest.Request.Body.Mode
	switch mode {
	case "raw":
		lang := "text"
		if self.selectedRequest.Request.Body.Options != nil {
			lang = self.selectedRequest.Request.Body.Options.Raw.Language
		}
		return "raw/" + lang
	case "formdata":
		return "form-data"
	case "urlencoded":
		return "x-www-form-urlencoded"
	default:
		return mode
	}
}
