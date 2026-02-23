package gui

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// fileBrowserMode represents the mode of the file browser
type fileBrowserMode int

const (
	fileBrowserModeOpen fileBrowserMode = iota
	fileBrowserModeSave
)

// fileBrowser holds the state for the file browser modal
type fileBrowser struct {
	gui  *Gui
	mode fileBrowserMode

	// Current path
	currentPath string

	// Components
	pathInput    *tview.InputField
	fileList     *tview.List
	filenameInput *tview.InputField
	statusBar    *tview.TextView
	formFlex     *tview.Flex
	modal        *tview.Flex

	// Callback when file is selected
	onSelect func(path string)

	// Track focus
	focusedField int // 0=pathInput, 1=fileList, 2=filenameInput (save mode only)
}

// showFileBrowser shows a file browser for opening files
func (self *Gui) showFileBrowserOpen() {
	fb := &fileBrowser{
		gui:  self,
		mode: fileBrowserModeOpen,
		onSelect: func(path string) {
			self.openCollectionFile(path)
		},
	}
	fb.show()
}

// showFileBrowserSave shows a file browser for saving files
func (self *Gui) showFileBrowserSave() {
	collection := self.collectionManager.GetActiveCollection()
	if collection == nil {
		self.showResponse("[yellow]"+self.tr.NoCollectionSelected+"[white]", false)
		return
	}

	fb := &fileBrowser{
		gui:  self,
		mode: fileBrowserModeSave,
		onSelect: func(path string) {
			// Check if file exists
			if _, err := os.Stat(path); err == nil {
				// File exists - ask for confirmation
				self.showOverwriteConfirmation(path)
			} else {
				self.saveCollectionAs(path)
			}
		},
	}
	fb.show()
}

// showOverwriteConfirmation shows confirmation dialog for overwriting
func (self *Gui) showOverwriteConfirmation(path string) {
	modal := tview.NewModal()
	modal.SetText("File already exists:\n" + filepath.Base(path) + "\n\nOverwrite?")
	modal.AddButtons([]string{"Yes", "No"})
	modal.SetDoneFunc(func(buttonIndex int, buttonLabel string) {
		if buttonIndex == 0 { // Yes
			self.saveCollectionAs(path)
		}
		self.app.SetRoot(self.mainFlex, true)
		self.app.SetFocus(self.collectionsView)
	})
	self.app.SetRoot(modal, true)
}

func (fb *fileBrowser) show() {
	// Initialize current path
	fb.currentPath = fb.getInitialPath()

	// Path input
	fb.pathInput = tview.NewInputField()
	fb.pathInput.SetLabel("Path: ")
	fb.pathInput.SetFieldWidth(60)
	fb.pathInput.SetText(fb.currentPath)
	fb.pathInput.SetBorder(true)
	fb.pathInput.SetBorderColor(tcell.ColorBlue)

	// File list
	fb.fileList = tview.NewList()
	fb.fileList.SetBorder(true)
	fb.fileList.SetTitle(" Files ")
	fb.fileList.SetBorderColor(tcell.ColorGray)
	fb.fileList.ShowSecondaryText(false)
	fb.fileList.SetHighlightFullLine(true)
	fb.fileList.SetSelectedTextColor(tcell.ColorWhite)
	fb.fileList.SetSelectedBackgroundColor(tcell.ColorBlue)

	// Filename input (for save mode)
	fb.filenameInput = tview.NewInputField()
	fb.filenameInput.SetLabel("Filename: ")
	fb.filenameInput.SetFieldWidth(40)
	fb.filenameInput.SetBorder(true)
	fb.filenameInput.SetBorderColor(tcell.ColorGray)

	// Set default filename for save mode
	if fb.mode == fileBrowserModeSave {
		collection := fb.gui.collectionManager.GetActiveCollection()
		if collection != nil {
			if collection.FilePath != "" {
				fb.filenameInput.SetText(filepath.Base(collection.FilePath))
			} else {
				fb.filenameInput.SetText(sanitizeFilename(collection.Info.Name) + ".json")
			}
		}
	}

	// Status bar
	fb.statusBar = tview.NewTextView()
	fb.statusBar.SetDynamicColors(true)

	// Load initial files
	fb.loadFiles()

	// Setup handlers
	fb.setupHandlers()

	// Build layout
	fb.buildLayout()

	// Show
	fb.updateFocusStyles()
	fb.gui.app.SetRoot(fb.modal, true)
	fb.gui.app.SetFocus(fb.pathInput)
}

func (fb *fileBrowser) getInitialPath() string {
	// Try to use collection's file path directory
	collection := fb.gui.collectionManager.GetActiveCollection()
	if collection != nil && collection.FilePath != "" {
		dir := filepath.Dir(collection.FilePath)
		// Verify the directory exists
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			return dir
		}
	}

	// Try home directory
	home, err := os.UserHomeDir()
	if err == nil {
		return home
	}

	// Fallback to current directory
	cwd, err := os.Getwd()
	if err == nil {
		return cwd
	}

	return "."
}

func (fb *fileBrowser) loadFiles() {
	fb.fileList.Clear()

	entries, err := os.ReadDir(fb.currentPath)
	if err != nil {
		fb.fileList.AddItem("[red]Error reading directory[white]", "", 0, nil)
		return
	}

	// Add parent directory
	fb.fileList.AddItem("[blue]📁 ..[white]", "", 0, func() {
		fb.navigateUp()
	})

	// Separate dirs and files
	var dirs []os.DirEntry
	var files []os.DirEntry

	for _, entry := range entries {
		// Skip hidden files
		if strings.HasPrefix(entry.Name(), ".") {
			continue
		}

		if entry.IsDir() {
			dirs = append(dirs, entry)
		} else {
			// Only show JSON files in open mode
			if fb.mode == fileBrowserModeOpen {
				if strings.HasSuffix(strings.ToLower(entry.Name()), ".json") {
					files = append(files, entry)
				}
			} else {
				// Show all files in save mode (for reference)
				files = append(files, entry)
			}
		}
	}

	// Sort alphabetically
	sort.Slice(dirs, func(i, j int) bool {
		return strings.ToLower(dirs[i].Name()) < strings.ToLower(dirs[j].Name())
	})
	sort.Slice(files, func(i, j int) bool {
		return strings.ToLower(files[i].Name()) < strings.ToLower(files[j].Name())
	})

	// Add directories first
	for _, dir := range dirs {
		name := dir.Name()
		fb.fileList.AddItem("[blue]📁 "+name+"[white]", "", 0, func() {
			fb.navigateInto(name)
		})
	}

	// Add files
	for _, file := range files {
		name := file.Name()
		icon := "📄"
		if strings.HasSuffix(strings.ToLower(name), ".json") {
			icon = "📋"
		}
		fb.fileList.AddItem("[green]"+icon+" "+name+"[white]", "", 0, func() {
			fb.selectFile(name)
		})
	}

	// Update title with path
	fb.fileList.SetTitle(" " + fb.truncatePath(fb.currentPath, 40) + " ")
}

func (fb *fileBrowser) truncatePath(path string, maxLen int) string {
	if len(path) <= maxLen {
		return path
	}
	return "..." + path[len(path)-maxLen+3:]
}

func (fb *fileBrowser) navigateUp() {
	parent := filepath.Dir(fb.currentPath)
	if parent != fb.currentPath {
		fb.currentPath = parent
		fb.pathInput.SetText(fb.currentPath)
		fb.loadFiles()
	}
}

func (fb *fileBrowser) navigateInto(dirName string) {
	newPath := filepath.Join(fb.currentPath, dirName)
	fb.currentPath = newPath
	fb.pathInput.SetText(fb.currentPath)
	fb.loadFiles()
}

func (fb *fileBrowser) selectFile(fileName string) {
	if fb.mode == fileBrowserModeSave {
		// In save mode, set the filename
		fb.filenameInput.SetText(fileName)
		fb.focusedField = 2
		fb.updateFocusStyles()
		fb.gui.app.SetFocus(fb.filenameInput)
	} else {
		// In open mode, open the file
		fullPath := filepath.Join(fb.currentPath, fileName)
		fb.close()
		fb.onSelect(fullPath)
	}
}

func (fb *fileBrowser) close() {
	fb.gui.app.SetRoot(fb.gui.mainFlex, true)
	fb.gui.app.SetFocus(fb.gui.collectionsView)
}

func (fb *fileBrowser) confirm() {
	if fb.mode == fileBrowserModeOpen {
		// Get selected item
		idx := fb.fileList.GetCurrentItem()
		if idx > 0 { // Skip ".." entry
			mainText, _ := fb.fileList.GetItemText(idx)
			// Extract filename from display text (remove icon and color codes)
			fileName := fb.extractFileName(mainText)
			if fileName != "" && !strings.HasPrefix(fileName, "..") {
				// Check if it's a directory
				fullPath := filepath.Join(fb.currentPath, fileName)
				info, err := os.Stat(fullPath)
				if err == nil && info.IsDir() {
					fb.navigateInto(fileName)
					return
				}
				fb.close()
				fb.onSelect(fullPath)
			}
		}
	} else {
		// Save mode
		filename := strings.TrimSpace(fb.filenameInput.GetText())
		if filename == "" {
			return
		}
		// Ensure .json extension
		if !strings.HasSuffix(strings.ToLower(filename), ".json") {
			filename += ".json"
		}
		fullPath := filepath.Join(fb.currentPath, filename)
		fb.close()
		fb.onSelect(fullPath)
	}
}

func (fb *fileBrowser) extractFileName(displayText string) string {
	// Remove tview color codes and icon
	text := displayText
	// Remove color codes like [blue], [white], [green]
	for {
		start := strings.Index(text, "[")
		end := strings.Index(text, "]")
		if start == -1 || end == -1 || end < start {
			break
		}
		text = text[:start] + text[end+1:]
	}
	// Remove icon (first character after spaces)
	text = strings.TrimSpace(text)
	if len(text) > 2 {
		// Skip emoji icon (typically 3-4 bytes for emoji + space)
		parts := strings.SplitN(text, " ", 2)
		if len(parts) > 1 {
			return strings.TrimSpace(parts[1])
		}
	}
	return text
}

func (fb *fileBrowser) setupHandlers() {
	// Path input handlers
	fb.pathInput.SetDoneFunc(func(key tcell.Key) {
		if key == tcell.KeyEnter {
			newPath := strings.TrimSpace(fb.pathInput.GetText())
			if newPath != "" {
				// Expand ~
				if strings.HasPrefix(newPath, "~") {
					home, err := os.UserHomeDir()
					if err == nil {
						newPath = filepath.Join(home, newPath[1:])
					}
				}
				// Check if path exists and is directory
				info, err := os.Stat(newPath)
				if err == nil && info.IsDir() {
					fb.currentPath = newPath
					fb.loadFiles()
				}
			}
			fb.focusedField = 1
			fb.updateFocusStyles()
			fb.gui.app.SetFocus(fb.fileList)
		}
	})

	fb.pathInput.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			fb.close()
			return nil
		case tcell.KeyTab:
			fb.focusedField = 1
			fb.updateFocusStyles()
			fb.gui.app.SetFocus(fb.fileList)
			return nil
		}
		return event
	})

	// File list handlers
	fb.fileList.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			fb.close()
			return nil
		case tcell.KeyTab:
			if fb.mode == fileBrowserModeSave {
				fb.focusedField = 2
				fb.updateFocusStyles()
				fb.gui.app.SetFocus(fb.filenameInput)
			} else {
				fb.focusedField = 0
				fb.updateFocusStyles()
				fb.gui.app.SetFocus(fb.pathInput)
			}
			return nil
		case tcell.KeyBacktab:
			fb.focusedField = 0
			fb.updateFocusStyles()
			fb.gui.app.SetFocus(fb.pathInput)
			return nil
		case tcell.KeyBackspace, tcell.KeyBackspace2:
			fb.navigateUp()
			return nil
		case tcell.KeyF5:
			if fb.mode == fileBrowserModeSave {
				fb.confirm()
			}
			return nil
		}
		return event
	})

	// Filename input handlers (save mode)
	fb.filenameInput.SetDoneFunc(func(key tcell.Key) {
		if key == tcell.KeyEnter {
			fb.confirm()
		}
	})

	fb.filenameInput.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			fb.close()
			return nil
		case tcell.KeyTab:
			fb.focusedField = 0
			fb.updateFocusStyles()
			fb.gui.app.SetFocus(fb.pathInput)
			return nil
		case tcell.KeyBacktab:
			fb.focusedField = 1
			fb.updateFocusStyles()
			fb.gui.app.SetFocus(fb.fileList)
			return nil
		case tcell.KeyF5:
			fb.confirm()
			return nil
		}
		return event
	})
}

func (fb *fileBrowser) updateFocusStyles() {
	fb.pathInput.SetBorderColor(tcell.ColorGray)
	fb.fileList.SetBorderColor(tcell.ColorGray)
	fb.filenameInput.SetBorderColor(tcell.ColorGray)

	switch fb.focusedField {
	case 0:
		fb.pathInput.SetBorderColor(tcell.ColorBlue)
		if fb.mode == fileBrowserModeOpen {
			fb.statusBar.SetText(" [yellow]Enter[white] navigate  [yellow]Tab[white] file list  [yellow]Esc[white] cancel")
		} else {
			fb.statusBar.SetText(" [yellow]Enter[white] navigate  [yellow]Tab[white] file list  [yellow]Esc[white] cancel")
		}
	case 1:
		fb.fileList.SetBorderColor(tcell.ColorBlue)
		if fb.mode == fileBrowserModeOpen {
			fb.statusBar.SetText(" [yellow]Enter[white] open  [yellow]Backspace[white] parent  [yellow]Tab[white] path  [yellow]Esc[white] cancel")
		} else {
			fb.statusBar.SetText(" [yellow]Enter[white] select  [yellow]Backspace[white] parent  [yellow]Tab[white] filename  [yellow]Esc[white] cancel")
		}
	case 2:
		fb.filenameInput.SetBorderColor(tcell.ColorBlue)
		fb.statusBar.SetText(" [yellow]Enter/F5[white] save  [yellow]Tab[white] path  [yellow]Shift+Tab[white] files  [yellow]Esc[white] cancel")
	}
}

func (fb *fileBrowser) buildLayout() {
	var title string
	var borderColor tcell.Color

	if fb.mode == fileBrowserModeOpen {
		title = " Open Collection "
		borderColor = tcell.ColorGreen
	} else {
		title = " Save Collection As "
		borderColor = tcell.ColorYellow
	}

	if fb.mode == fileBrowserModeOpen {
		fb.formFlex = tview.NewFlex().SetDirection(tview.FlexRow).
			AddItem(fb.pathInput, 3, 0, true).
			AddItem(fb.fileList, 0, 1, false)
	} else {
		fb.formFlex = tview.NewFlex().SetDirection(tview.FlexRow).
			AddItem(fb.pathInput, 3, 0, true).
			AddItem(fb.fileList, 0, 1, false).
			AddItem(fb.filenameInput, 3, 0, false)
	}

	fb.formFlex.SetBorder(true)
	fb.formFlex.SetTitle(title)
	fb.formFlex.SetBorderColor(borderColor)

	fb.modal = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexColumn).
			AddItem(nil, 0, 1, false).
			AddItem(fb.formFlex, 80, 0, true).
			AddItem(nil, 0, 1, false), 25, 0, true).
		AddItem(fb.statusBar, 1, 0, false).
		AddItem(nil, 0, 1, false)
}
