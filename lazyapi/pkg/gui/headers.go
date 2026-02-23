package gui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/lazyapi/lazyapi/pkg/collections"
	"github.com/rivo/tview"
)

// showHeaderEditor shows a modal to add or edit a header
func (self *Gui) showHeaderEditor(header *collections.Header, isNew bool) {
	if self.selectedRequest == nil {
		self.showResponse("[red]Select a request first[white]", false)
		return
	}

	keyInput := tview.NewInputField()
	keyInput.SetLabel("Key: ")
	keyInput.SetFieldWidth(40)
	if header != nil {
		keyInput.SetText(header.Key)
	}

	valueInput := tview.NewInputField()
	valueInput.SetLabel("Value: ")
	valueInput.SetFieldWidth(40)
	if header != nil {
		valueInput.SetText(header.Value)
	}

	form := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(keyInput, 1, 0, true).
		AddItem(valueInput, 1, 0, false)
	form.SetBorder(true)
	if isNew {
		form.SetTitle(" Add Header (Enter to save, Esc to cancel) ")
	} else {
		form.SetTitle(" Edit Header (Enter to save, Esc to cancel) ")
	}
	form.SetBorderColor(tcell.ColorYellow)

	save := func() {
		key := keyInput.GetText()
		value := valueInput.GetText()
		if key == "" {
			return
		}

		if isNew {
			self.selectedRequest.Request.Header = append(
				self.selectedRequest.Request.Header,
				collections.Header{Key: key, Value: value},
			)
		} else if header != nil {
			header.Key = key
			header.Value = value
		}

		// Save to collection
		collection := self.collectionManager.GetActiveCollection()
		if collection != nil {
			self.collectionManager.SaveCollection(collection)
		}

		self.loadRequestToView()
		self.app.SetRoot(self.mainFlex, true)
		self.app.SetFocus(self.headersView)
	}

	keyInput.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyTab, tcell.KeyEnter:
			self.app.SetFocus(valueInput)
			return nil
		case tcell.KeyEscape:
			self.app.SetRoot(self.mainFlex, true)
			self.app.SetFocus(self.headersView)
			return nil
		}
		return event
	})

	valueInput.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEnter:
			save()
			return nil
		case tcell.KeyBacktab:
			self.app.SetFocus(keyInput)
			return nil
		case tcell.KeyEscape:
			self.app.SetRoot(self.mainFlex, true)
			self.app.SetFocus(self.headersView)
			return nil
		}
		return event
	})

	modal := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexColumn).
			AddItem(nil, 0, 1, false).
			AddItem(form, 50, 0, true).
			AddItem(nil, 0, 1, false), 5, 0, true).
		AddItem(nil, 0, 1, false)

	self.app.SetRoot(modal, true)
	self.app.SetFocus(keyInput)
}

// addHeader shows modal to add a new header
func (self *Gui) addHeader() {
	self.showHeaderEditor(nil, true)
}

// editHeader shows modal to edit the selected header
func (self *Gui) editHeader() {
	if self.selectedRequest == nil {
		return
	}

	row, _ := self.headersView.GetSelection()
	if row <= 0 { // Row 0 is header
		return
	}

	idx := row - 1
	if idx >= len(self.selectedRequest.Request.Header) {
		return
	}

	self.showHeaderEditor(&self.selectedRequest.Request.Header[idx], false)
}

// deleteHeader deletes the selected header
func (self *Gui) deleteHeader() {
	if self.selectedRequest == nil {
		return
	}

	row, _ := self.headersView.GetSelection()
	if row <= 0 {
		return
	}

	idx := row - 1
	if idx >= len(self.selectedRequest.Request.Header) {
		return
	}

	header := self.selectedRequest.Request.Header[idx]
	self.showDeleteConfirmation("Header: "+header.Key, func() {
		self.selectedRequest.Request.Header = append(
			self.selectedRequest.Request.Header[:idx],
			self.selectedRequest.Request.Header[idx+1:]...,
		)

		collection := self.collectionManager.GetActiveCollection()
		if collection != nil {
			self.collectionManager.SaveCollection(collection)
		}

		self.loadRequestToView()
	})
}

// toggleHeader enables/disables the selected header
func (self *Gui) toggleHeader() {
	if self.selectedRequest == nil {
		return
	}

	row, _ := self.headersView.GetSelection()
	if row <= 0 {
		return
	}

	idx := row - 1
	if idx >= len(self.selectedRequest.Request.Header) {
		return
	}

	self.selectedRequest.Request.Header[idx].Disabled = !self.selectedRequest.Request.Header[idx].Disabled

	collection := self.collectionManager.GetActiveCollection()
	if collection != nil {
		self.collectionManager.SaveCollection(collection)
	}

	self.loadRequestToView()
}
