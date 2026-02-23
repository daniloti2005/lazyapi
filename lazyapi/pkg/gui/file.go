package gui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/lazyapi/lazyapi/pkg/collections"
	"github.com/rivo/tview"
)

// showOpenFileDialog shows a dialog to open a collection file
func (self *Gui) showOpenFileDialog() {
	input := tview.NewInputField()
	input.SetLabel(self.tr.OpenFile + ": ")
	input.SetFieldWidth(60)
	input.SetPlaceholder("/path/to/collection.json")

	// Try to get current working directory as default
	cwd, err := os.Getwd()
	if err == nil {
		input.SetText(cwd + string(filepath.Separator))
	}

	input.SetDoneFunc(func(key tcell.Key) {
		if key == tcell.KeyEnter {
			path := strings.TrimSpace(input.GetText())
			if path != "" {
				self.openCollectionFile(path)
			}
		}
		self.app.SetRoot(self.mainFlex, true)
		self.app.SetFocus(self.collectionsView)
	})

	input.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			self.app.SetRoot(self.mainFlex, true)
			self.app.SetFocus(self.collectionsView)
			return nil
		}
		return event
	})

	// Create modal
	form := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(input, 1, 0, true)
	form.SetBorder(true)
	form.SetTitle(" " + self.tr.OpenFile + " ")
	form.SetBorderColor(tcell.ColorGreen)

	modal := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexColumn).
			AddItem(nil, 0, 1, false).
			AddItem(form, 70, 0, true).
			AddItem(nil, 0, 1, false), 3, 0, true).
		AddItem(nil, 0, 1, false)

	self.app.SetRoot(modal, true)
	self.app.SetFocus(input)
}

// openCollectionFile opens a collection from a file path
func (self *Gui) openCollectionFile(path string) {
	// Expand ~ to home directory
	if strings.HasPrefix(path, "~") {
		home, err := os.UserHomeDir()
		if err == nil {
			path = filepath.Join(home, path[1:])
		}
	}

	// Check if file exists
	if _, err := os.Stat(path); os.IsNotExist(err) {
		self.showResponse(fmt.Sprintf("[red]%s:[white] %s", self.tr.Error, self.tr.FileNotFound), false)
		return
	}

	// Check if it's a JSON file
	if !strings.HasSuffix(strings.ToLower(path), ".json") {
		self.showResponse(fmt.Sprintf("[red]%s:[white] %s", self.tr.Error, self.tr.InvalidFileType), false)
		return
	}

	collection, err := self.collectionManager.OpenCollectionFile(path)
	if err != nil {
		self.showResponse(fmt.Sprintf("[red]%s:[white] %s", self.tr.Error, err.Error()), false)
		return
	}

	self.loadCollections()
	self.showResponse(fmt.Sprintf("[green]%s:[white] %s", self.tr.FileOpened, collection.Info.Name), false)
}

// showSaveAsDialog shows a dialog to save collection as a new file
func (self *Gui) showSaveAsDialog() {
	collection := self.collectionManager.GetActiveCollection()
	if collection == nil {
		self.showResponse(fmt.Sprintf("[yellow]%s[white]", self.tr.NoCollectionSelected), false)
		return
	}

	input := tview.NewInputField()
	input.SetLabel(self.tr.SaveAs + ": ")
	input.SetFieldWidth(60)

	// Suggest a path based on current file or collection name
	if collection.FilePath != "" {
		input.SetText(collection.FilePath)
	} else {
		cwd, err := os.Getwd()
		if err == nil {
			suggestedName := sanitizeFilename(collection.Info.Name) + ".json"
			input.SetText(filepath.Join(cwd, suggestedName))
		}
	}

	input.SetDoneFunc(func(key tcell.Key) {
		if key == tcell.KeyEnter {
			path := strings.TrimSpace(input.GetText())
			if path != "" {
				self.saveCollectionAs(path)
			}
		}
		self.app.SetRoot(self.mainFlex, true)
		self.app.SetFocus(self.collectionsView)
	})

	input.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			self.app.SetRoot(self.mainFlex, true)
			self.app.SetFocus(self.collectionsView)
			return nil
		}
		return event
	})

	// Create modal
	form := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(input, 1, 0, true)
	form.SetBorder(true)
	form.SetTitle(" " + self.tr.SaveAs + " ")
	form.SetBorderColor(tcell.ColorYellow)

	modal := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexColumn).
			AddItem(nil, 0, 1, false).
			AddItem(form, 70, 0, true).
			AddItem(nil, 0, 1, false), 3, 0, true).
		AddItem(nil, 0, 1, false)

	self.app.SetRoot(modal, true)
	self.app.SetFocus(input)
}

// saveCollectionAs saves the active collection to a specific path
func (self *Gui) saveCollectionAs(path string) {
	collection := self.collectionManager.GetActiveCollection()
	if collection == nil {
		return
	}

	// Expand ~ to home directory
	if strings.HasPrefix(path, "~") {
		home, err := os.UserHomeDir()
		if err == nil {
			path = filepath.Join(home, path[1:])
		}
	}

	// Ensure .json extension
	if !strings.HasSuffix(strings.ToLower(path), ".json") {
		path += ".json"
	}

	err := self.collectionManager.SaveCollectionAs(collection, path)
	if err != nil {
		self.showResponse(fmt.Sprintf("[red]%s:[white] %s", self.tr.Error, err.Error()), false)
		return
	}

	self.loadCollections()
	self.updateStatusBar()
	self.showResponse(fmt.Sprintf("[green]%s:[white] %s", self.tr.FileSaved, path), false)
}

// saveActiveCollection saves the active collection to its source file
func (self *Gui) saveActiveCollection() {
	collection := self.collectionManager.GetActiveCollection()
	if collection == nil {
		self.showResponse(fmt.Sprintf("[yellow]%s[white]", self.tr.NoCollectionSelected), false)
		return
	}

	// Save snapshot before saving (for version history)
	if err := self.historyManager.SaveSnapshot(collection); err != nil {
		// Log error but continue with save
		self.showResponse(fmt.Sprintf("[yellow]Snapshot error:[white] %s", err.Error()), false)
	}

	err := self.collectionManager.SaveCollectionToFile(collection)
	if err != nil {
		self.showResponse(fmt.Sprintf("[red]%s:[white] %s", self.tr.Error, err.Error()), false)
		return
	}

	savePath := collection.FilePath
	if savePath == "" {
		savePath = "config directory"
	}
	self.updateStatusBar()
	self.showResponse(fmt.Sprintf("[green]%s:[white] %s", self.tr.FileSaved, savePath), false)
}

// closeActiveCollection closes the active collection (with confirmation if modified)
func (self *Gui) closeActiveCollection() {
	collection := self.collectionManager.GetActiveCollection()
	if collection == nil {
		self.showResponse(fmt.Sprintf("[yellow]%s[white]", self.tr.NoCollectionSelected), false)
		return
	}

	if collection.Modified {
		// Show confirmation dialog for unsaved changes
		self.showCloseConfirmation(collection)
		return
	}

	self.doCloseCollection()
}

// showCloseConfirmation shows a confirmation dialog for closing with unsaved changes
func (self *Gui) showCloseConfirmation(collection *collections.Collection) {
	modal := tview.NewModal()
	modal.SetText(fmt.Sprintf("%s\n\n%s", self.tr.UnsavedChanges, collection.Info.Name))
	modal.AddButtons([]string{self.tr.Save, self.tr.DontSave, self.tr.Cancel})
	modal.SetDoneFunc(func(buttonIndex int, buttonLabel string) {
		switch buttonIndex {
		case 0: // Save
			self.saveActiveCollection()
			self.doCloseCollection()
		case 1: // Don't Save
			self.doCloseCollection()
		case 2: // Cancel
			// Do nothing
		}
		self.app.SetRoot(self.mainFlex, true)
		self.app.SetFocus(self.collectionsView)
	})

	self.app.SetRoot(modal, true)
}

// doCloseCollection actually closes the collection
func (self *Gui) doCloseCollection() {
	if self.collectionManager.ActiveIndex >= 0 {
		self.collectionManager.CloseCollection(self.collectionManager.ActiveIndex)
		self.selectedRequest = nil
		self.loadCollections()
		self.requestsView.Clear()
		self.showResponse(fmt.Sprintf("[green]%s[white]", self.tr.CollectionClosed), false)
	}
}

// sanitizeFilename creates a safe filename from a string
func sanitizeFilename(name string) string {
	result := ""
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			result += string(r)
		} else if r == ' ' {
			result += "_"
		}
	}
	if result == "" {
		result = "collection"
	}
	return result
}
