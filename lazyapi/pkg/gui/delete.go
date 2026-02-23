package gui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// showDeleteConfirmation shows a confirmation dialog before deleting
func (self *Gui) showDeleteConfirmation(itemName string, onConfirm func()) {
	modal := tview.NewModal()
	modal.SetText(self.tr.ConfirmDelete + "\n\n" + itemName)
	modal.AddButtons([]string{self.tr.Confirm, self.tr.Cancel})
	modal.SetBackgroundColor(tcell.ColorDarkRed)

	modal.SetDoneFunc(func(buttonIndex int, buttonLabel string) {
		if buttonIndex == 0 {
			onConfirm()
		}
		self.app.SetRoot(self.mainFlex, true)
		self.app.SetFocus(self.focusables[self.focusIndex])
	})

	self.app.SetRoot(modal, true)
	self.app.SetFocus(modal)
}

// deleteCollection deletes the currently selected collection
func (self *Gui) deleteCollection() {
	idx := self.collectionsView.GetCurrentItem()
	if idx < 0 || idx >= len(self.collectionManager.Collections) {
		return
	}

	collection := self.collectionManager.Collections[idx]
	self.showDeleteConfirmation(collection.Info.Name, func() {
		err := self.collectionManager.DeleteCollection(idx)
		if err != nil {
			self.showResponse("[red]Error deleting collection: "+err.Error()+"[white]", false)
			return
		}
		self.loadCollections()
		self.requestsView.Clear()
		self.showResponse("[green]"+self.tr.CollectionDeleted+"[white]", false)
	})
}

// deleteRequest deletes the currently selected request
func (self *Gui) deleteRequest() {
	idx := self.requestsView.GetCurrentItem()
	requests := self.collectionManager.GetAllRequests()
	if idx < 0 || idx >= len(requests) {
		return
	}

	request := requests[idx]
	self.showDeleteConfirmation(request.Name, func() {
		collection := self.collectionManager.GetActiveCollection()
		if collection == nil {
			return
		}

		err := collection.RemoveRequest(idx)
		if err != nil {
			self.showResponse("[red]Error deleting request: "+err.Error()+"[white]", false)
			return
		}

		self.collectionManager.SaveCollection(collection)
		self.loadRequests()
		self.selectedRequest = nil
		self.showResponse("[green]"+self.tr.RequestDeleted+"[white]", false)
	})
}
