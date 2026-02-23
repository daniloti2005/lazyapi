package gui

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// getPanelName returns the name of the currently focused panel
func (self *Gui) getPanelName() string {
	focused := self.app.GetFocus()
	switch focused {
	case self.collectionsView:
		return "Collections"
	case self.requestsView:
		return "Requests"
	case self.urlInput:
		return "URL"
	case self.headersView:
		return "Headers"
	case self.bodyView:
		return "Body"
	case self.responseView:
		return "Response"
	default:
		return ""
	}
}

// getContextualCommands returns help text for panel-specific commands
func (self *Gui) getContextualCommands(panelName string) string {
	switch panelName {
	case "Collections":
		return `[cyan]Collections Panel[white]
  Ctrl+N        New collection
  Ctrl+D        Delete collection
  e             Edit collection (name/description)
  H             Version history (Shift+H)
  v             Variable editor
  I             Import .env file (Shift+I)
  i             Import from cURL
  ↑/↓           Navigate collections
  Enter         Select collection`

	case "Requests":
		return `[cyan]Requests Panel[white]
  Ctrl+N        New request
  Ctrl+D        Delete request
  e             Edit request (name/desc/method)
  c             Copy request
  g             Generate code (Go/Python/JS/TS/Rust)
  v             Variable editor
  I             Import .env file (Shift+I)
  i             Import from cURL
  Ctrl+Shift+C  Copy as cURL
  ↑/↓           Navigate requests
  Enter         Select request`

	case "URL":
		return `[cyan]URL Panel[white]
  Enter         Send request
  Ctrl+Enter    Send request
  ↑/↓           URL history (autocomplete)`

	case "Headers":
		return `[cyan]Headers Panel[white]
  Ctrl+N        Add new header
  Ctrl+E        Edit selected header
  Ctrl+D        Delete selected header
  Space         Toggle header enabled/disabled
  f             Edit headers format (Table/JSON/Bulk)
  ↑/↓           Navigate headers`

	case "Body":
		return `[cyan]Body Panel[white]
  f             Change body format (raw/form-data/etc.)
  (Text editing mode)
  Type to edit request body
  Supports JSON, form-data, etc.`

	case "Response":
		return `[cyan]Response Panel[white]
  (Read-only)
  View response body
  JSON syntax highlighting`

	default:
		return ""
	}
}

// showHelpModal displays the help modal with global and contextual commands
func (self *Gui) showHelpModal() {
	panelName := self.getPanelName()
	contextualHelp := self.getContextualCommands(panelName)

	globalHelp := `[yellow]LazyAPI - Keyboard Shortcuts[white]

[green]Global Commands[white]
  ?/h           Show this help (F1 may not work in all terminals)
  Ctrl+Q        Quit
  Ctrl+C        Force quit
  Esc           Close modal/cancel
  Ctrl+F        Search/filter

[green]Navigation[white]
  Tab           Next panel
  Shift+Tab     Previous panel
  1-6           Jump to panel (not in edit mode)

[green]File Operations[white]
  Ctrl+O        Open collection file
  Ctrl+S        Save collection
  Ctrl+Shift+S  Save collection as
  Ctrl+W        Close collection`

	var helpText string
	if contextualHelp != "" {
		helpText = fmt.Sprintf("%s\n\n%s", globalHelp, contextualHelp)
	} else {
		helpText = globalHelp
	}

	helpText += "\n\n[gray]Press ? / h / Esc to close[white]"

	textView := tview.NewTextView()
	textView.SetDynamicColors(true)
	textView.SetText(helpText)
	textView.SetTextAlign(tview.AlignLeft)
	textView.SetBorder(true)

	// Title shows current panel if available
	if panelName != "" {
		textView.SetTitle(fmt.Sprintf(" %s - %s ", self.tr.Help, panelName))
	} else {
		textView.SetTitle(" " + self.tr.Help + " ")
	}
	textView.SetBorderColor(tcell.ColorGreen)

	// Handle key events
	textView.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape || event.Key() == tcell.KeyF1 {
			self.app.SetRoot(self.mainFlex, true)
			self.app.SetFocus(self.focusables[self.focusIndex])
			return nil
		}
		return event
	})

	// Calculate modal height based on content
	lineCount := len(helpText)/50 + 15 // rough estimate
	if lineCount > 30 {
		lineCount = 30
	}

	// Modal layout - centered
	modal := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexColumn).
			AddItem(nil, 0, 1, false).
			AddItem(textView, 55, 0, true).
			AddItem(nil, 0, 1, false), lineCount, 0, true).
		AddItem(nil, 0, 1, false)

	self.app.SetRoot(modal, true)
	self.app.SetFocus(textView)
}
