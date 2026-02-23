package gui

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
	"github.com/lazyapi/lazyapi/pkg/codegen"
	"github.com/rivo/tview"
	"golang.design/x/clipboard"
)

// showCodeGenModal shows the code generation modal
func (self *Gui) showCodeGenModal() {
	if self.selectedRequest == nil || self.selectedRequest.Request == nil {
		self.showResponse(fmt.Sprintf("[yellow]%s[white]", self.tr.SelectRequest), false)
		return
	}

	req := self.selectedRequest.Request

	// Language selector
	languages := codegen.GetAllLanguages()
	langNames := make([]string, len(languages))
	for i, lang := range languages {
		info := codegen.GetLanguageInfo(lang)
		langNames[i] = fmt.Sprintf("%s (%s)", info.Name, info.Library)
	}

	currentLang := 0

	// Code view
	codeView := tview.NewTextView()
	codeView.SetDynamicColors(true)
	codeView.SetScrollable(true)
	codeView.SetWrap(false)

	// Generate initial code
	updateCode := func(langIndex int) {
		lang := languages[langIndex]
		code := codegen.GenerateCode(req, lang)
		codeView.SetText(highlightCode(code, lang))
		codeView.ScrollToBeginning()
	}

	// Language dropdown
	langDropdown := tview.NewDropDown()
	langDropdown.SetLabel("Language: ")
	langDropdown.SetOptions(langNames, func(text string, index int) {
		currentLang = index
		updateCode(index)
	})
	langDropdown.SetCurrentOption(0)
	langDropdown.SetFieldWidth(25)

	// Status bar
	statusBar := tview.NewTextView()
	statusBar.SetDynamicColors(true)
	statusBar.SetTextAlign(tview.AlignCenter)
	statusBar.SetText("[yellow]↑/↓[white]: Change language | [yellow]c[white]: Copy | [yellow]q[white]: Close")

	// Layout
	content := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(langDropdown, 1, 0, true).
		AddItem(codeView, 0, 1, false).
		AddItem(statusBar, 1, 0, false)
	content.SetBorder(true)
	content.SetTitle(fmt.Sprintf(" Generate Code - %s ", self.selectedRequest.Name))
	content.SetBorderColor(tcell.ColorGreen)

	modal := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexColumn).
			AddItem(nil, 0, 1, false).
			AddItem(content, 0, 3, true).
			AddItem(nil, 0, 1, false), 0, 3, true).
		AddItem(nil, 0, 1, false)

	// Generate initial code
	updateCode(0)

	// Input handling
	langDropdown.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			self.app.SetRoot(self.mainFlex, true)
			self.app.SetFocus(self.requestsView)
			return nil
		case tcell.KeyTab:
			self.app.SetFocus(codeView)
			return nil
		case tcell.KeyRune:
			switch event.Rune() {
			case 'q', 'Q':
				self.app.SetRoot(self.mainFlex, true)
				self.app.SetFocus(self.requestsView)
				return nil
			case 'c', 'C':
				lang := languages[currentLang]
				code := codegen.GenerateCode(req, lang)
				clipboard.Write(clipboard.FmtText, []byte(code))
				info := codegen.GetLanguageInfo(lang)
				self.showResponse(fmt.Sprintf("[green]Copied %s code to clipboard[white]", info.Name), false)
				return nil
			}
		}
		return event
	})

	codeView.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			self.app.SetRoot(self.mainFlex, true)
			self.app.SetFocus(self.requestsView)
			return nil
		case tcell.KeyTab, tcell.KeyBacktab:
			self.app.SetFocus(langDropdown)
			return nil
		case tcell.KeyUp:
			if currentLang > 0 {
				currentLang--
				langDropdown.SetCurrentOption(currentLang)
				updateCode(currentLang)
			}
			return nil
		case tcell.KeyDown:
			if currentLang < len(languages)-1 {
				currentLang++
				langDropdown.SetCurrentOption(currentLang)
				updateCode(currentLang)
			}
			return nil
		case tcell.KeyRune:
			switch event.Rune() {
			case 'q', 'Q':
				self.app.SetRoot(self.mainFlex, true)
				self.app.SetFocus(self.requestsView)
				return nil
			case 'c', 'C':
				lang := languages[currentLang]
				code := codegen.GenerateCode(req, lang)
				clipboard.Write(clipboard.FmtText, []byte(code))
				info := codegen.GetLanguageInfo(lang)
				self.showResponse(fmt.Sprintf("[green]Copied %s code to clipboard[white]", info.Name), false)
				return nil
			case 'j':
				if currentLang < len(languages)-1 {
					currentLang++
					langDropdown.SetCurrentOption(currentLang)
					updateCode(currentLang)
				}
				return nil
			case 'k':
				if currentLang > 0 {
					currentLang--
					langDropdown.SetCurrentOption(currentLang)
					updateCode(currentLang)
				}
				return nil
			}
		}
		return event
	})

	self.app.SetRoot(modal, true)
	self.app.SetFocus(codeView)
}

// highlightCode applies syntax highlighting based on language
func highlightCode(code string, lang codegen.Language) string {
	// Basic highlighting - keywords, strings, comments
	var highlighted string

	switch lang {
	case codegen.LangGo:
		highlighted = highlightGo(code)
	case codegen.LangPython:
		highlighted = highlightPython(code)
	case codegen.LangJavaScript, codegen.LangTypeScript:
		highlighted = highlightJS(code)
	case codegen.LangRust:
		highlighted = highlightRust(code)
	default:
		highlighted = code
	}

	return highlighted
}

func highlightGo(code string) string {
	keywords := []string{"package", "import", "func", "if", "else", "return", "defer", "var", "const", "type", "struct", "interface", "for", "range", "switch", "case", "default", "go", "chan", "select", "nil", "true", "false"}
	return applyHighlighting(code, keywords, "//")
}

func highlightPython(code string) string {
	keywords := []string{"import", "from", "def", "if", "else", "elif", "return", "for", "in", "while", "try", "except", "finally", "with", "as", "class", "pass", "break", "continue", "True", "False", "None", "and", "or", "not", "print"}
	return applyHighlighting(code, keywords, "#")
}

func highlightJS(code string) string {
	keywords := []string{"const", "let", "var", "function", "async", "await", "if", "else", "return", "for", "while", "try", "catch", "finally", "throw", "new", "class", "extends", "import", "export", "from", "true", "false", "null", "undefined", "this", "console", "Promise"}
	return applyHighlighting(code, keywords, "//")
}

func highlightRust(code string) string {
	keywords := []string{"use", "fn", "async", "await", "let", "mut", "if", "else", "return", "for", "while", "loop", "match", "impl", "struct", "enum", "trait", "pub", "mod", "crate", "self", "Self", "true", "false", "Ok", "Err", "Some", "None", "Result", "Option", "println!"}
	return applyHighlighting(code, keywords, "//")
}

func applyHighlighting(code string, keywords []string, commentPrefix string) string {
	lines := splitLines(code)
	var result []string

	for _, line := range lines {
		highlighted := line

		// Comments
		if idx := findString(line, commentPrefix); idx >= 0 {
			before := line[:idx]
			comment := line[idx:]
			highlighted = before + "[gray]" + comment + "[white]"
		} else {
			// Strings (simple detection)
			highlighted = highlightStrings(highlighted)

			// Keywords
			for _, kw := range keywords {
				highlighted = highlightKeyword(highlighted, kw)
			}
		}

		result = append(result, highlighted)
	}

	return joinLines(result)
}

func highlightStrings(line string) string {
	// Simple string highlighting - not perfect but works for most cases
	inString := false
	var result []rune
	quote := rune(0)

	for _, ch := range line {
		if !inString && (ch == '"' || ch == '\'' || ch == '`') {
			inString = true
			quote = ch
			result = append(result, []rune("[green]")...)
			result = append(result, ch)
		} else if inString && ch == quote {
			result = append(result, ch)
			result = append(result, []rune("[white]")...)
			inString = false
		} else {
			result = append(result, ch)
		}
	}

	return string(result)
}

func highlightKeyword(line, keyword string) string {
	// Only highlight whole words
	result := line
	search := keyword

	// Simple word boundary check
	for i := 0; i < len(result)-len(search)+1; i++ {
		if result[i:i+len(search)] == search {
			// Check boundaries
			before := i == 0 || !isAlphaNum(rune(result[i-1]))
			after := i+len(search) >= len(result) || !isAlphaNum(rune(result[i+len(search)]))

			if before && after {
				result = result[:i] + "[cyan]" + search + "[white]" + result[i+len(search):]
				i += len("[cyan]") + len("[white]") + len(search) - 1
			}
		}
	}

	return result
}

func isAlphaNum(ch rune) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '_'
}

func splitLines(s string) []string {
	var lines []string
	var current []rune
	for _, ch := range s {
		if ch == '\n' {
			lines = append(lines, string(current))
			current = nil
		} else {
			current = append(current, ch)
		}
	}
	if len(current) > 0 {
		lines = append(lines, string(current))
	}
	return lines
}

func joinLines(lines []string) string {
	result := ""
	for i, line := range lines {
		if i > 0 {
			result += "\n"
		}
		result += line
	}
	return result
}

func findString(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
