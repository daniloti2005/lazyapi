package gui

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
	"github.com/lazyapi/lazyapi/pkg/history"
	"github.com/rivo/tview"
)

// showHistoryModal displays the version history for the active collection
func (self *Gui) showHistoryModal() {
	collection := self.collectionManager.GetActiveCollection()
	if collection == nil {
		self.showResponse(fmt.Sprintf("[yellow]%s[white]", self.tr.NoCollectionSelected), false)
		return
	}

	snapshots := self.historyManager.ListSnapshots(collection.Info.Name)
	if len(snapshots) == 0 {
		self.showResponse(fmt.Sprintf("[yellow]%s[white]", self.tr.NoHistory), false)
		return
	}

	// Create list view
	list := tview.NewList()
	list.SetBorder(true)
	list.SetTitle(fmt.Sprintf(" %s - %s ", self.tr.History, collection.Info.Name))
	list.SetBorderColor(tcell.ColorBlue)
	list.ShowSecondaryText(false)
	list.SetHighlightFullLine(true)
	list.SetSelectedTextColor(tcell.ColorWhite)
	list.SetSelectedBackgroundColor(tcell.ColorBlue)

	// Add snapshots to list
	for _, snapshot := range snapshots {
		s := snapshot // capture for closure
		list.AddItem(s.Timestamp.Format("2006-01-02 15:04:05"), "", 0, func() {
			self.confirmRestoreSnapshot(s, collection.Info.Name)
		})
	}

	// Status bar
	statusBar := tview.NewTextView()
	statusBar.SetDynamicColors(true)
	statusBar.SetTextAlign(tview.AlignCenter)
	statusBar.SetText("[yellow]Enter[white]: " + self.tr.Restore + " | [yellow]Esc[white]: " + self.tr.Cancel)

	// Layout
	content := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(list, 0, 1, true).
		AddItem(statusBar, 1, 0, false)

	modal := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexColumn).
			AddItem(nil, 0, 1, false).
			AddItem(content, 50, 0, true).
			AddItem(nil, 0, 1, false), 15, 0, true).
		AddItem(nil, 0, 1, false)

	list.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			self.app.SetRoot(self.mainFlex, true)
			self.app.SetFocus(self.collectionsView)
			return nil
		}
		return event
	})

	self.app.SetRoot(modal, true)
	self.app.SetFocus(list)
}

// confirmRestoreSnapshot shows confirmation before restoring
func (self *Gui) confirmRestoreSnapshot(snapshot history.Snapshot, collectionName string) {
	modal := tview.NewModal()
	modal.SetText(fmt.Sprintf("%s\n\n%s\n%s",
		self.tr.RestoreConfirm,
		snapshot.Timestamp.Format("2006-01-02 15:04:05"),
		self.tr.RestoreWarning))
	modal.AddButtons([]string{self.tr.Restore, self.tr.Cancel})
	modal.SetDoneFunc(func(buttonIndex int, buttonLabel string) {
		if buttonIndex == 0 {
			self.restoreSnapshot(snapshot)
		} else {
			self.showHistoryModal() // Go back to history list
		}
	})

	self.app.SetRoot(modal, true)
}

// restoreSnapshot restores a collection from a snapshot
func (self *Gui) restoreSnapshot(snapshot history.Snapshot) {
	collection := self.collectionManager.GetActiveCollection()
	if collection == nil {
		self.app.SetRoot(self.mainFlex, true)
		return
	}

	restoredCollection, err := self.historyManager.RestoreSnapshot(snapshot.Path)
	if err != nil {
		self.showResponse(fmt.Sprintf("[red]%s:[white] %s", self.tr.Error, err.Error()), false)
		self.app.SetRoot(self.mainFlex, true)
		self.app.SetFocus(self.collectionsView)
		return
	}

	// Replace the current collection's data with restored data
	collection.Info = restoredCollection.Info
	collection.Items = restoredCollection.Items
	collection.Modified = true

	// Reload UI
	self.loadCollections()
	self.updateStatusBar()
	self.showResponse(fmt.Sprintf("[green]%s:[white] %s", self.tr.Restored, snapshot.Timestamp.Format("2006-01-02 15:04:05")), false)

	self.app.SetRoot(self.mainFlex, true)
	self.app.SetFocus(self.collectionsView)
}
