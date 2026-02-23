package gui

import (
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// showSearchModal displays the search/filter modal
func (self *Gui) showSearchModal() {
	searchInput := tview.NewInputField()
	searchInput.SetLabel(self.tr.Search + ": ")
	searchInput.SetFieldWidth(40)
	searchInput.SetBorder(true)
	searchInput.SetTitle(" " + self.tr.Filter + " (Esc to cancel) ")
	searchInput.SetBorderColor(tcell.ColorYellow)

	// Filter as user types
	searchInput.SetChangedFunc(func(text string) {
		self.filterCollections(text)
	})

	searchInput.SetDoneFunc(func(key tcell.Key) {
		if key == tcell.KeyEscape {
			// Restore unfiltered view
			self.loadCollections()
		}
		self.app.SetRoot(self.mainFlex, true)
		self.app.SetFocus(self.collectionsView)
	})

	// Modal layout
	modal := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexColumn).
			AddItem(nil, 0, 1, false).
			AddItem(searchInput, 50, 0, true).
			AddItem(nil, 0, 1, false), 3, 0, true).
		AddItem(nil, 0, 1, false)

	self.app.SetRoot(modal, true)
	self.app.SetFocus(searchInput)
}

// filterCollections filters the collections list by the search term
func (self *Gui) filterCollections(term string) {
	self.collectionsView.Clear()
	term = strings.ToLower(term)

	if term == "" {
		self.loadCollections()
		return
	}

	matchCount := 0
	for _, col := range self.collectionManager.Collections {
		if strings.Contains(strings.ToLower(col.Info.Name), term) {
			self.collectionsView.AddItem(col.Info.Name, "", 0, nil)
			matchCount++
		}
	}

	if matchCount == 0 {
		self.collectionsView.AddItem("[gray]No matches[white]", "", 0, nil)
	}
}

// filterRequests filters the requests list by the search term
func (self *Gui) filterRequests(term string) {
	self.requestsView.Clear()
	term = strings.ToLower(term)

	requests := self.collectionManager.GetAllRequests()

	if term == "" {
		self.loadRequests()
		return
	}

	matchCount := 0
	for _, req := range requests {
		nameLower := strings.ToLower(req.Name)
		urlLower := strings.ToLower(req.Request.URL.Raw)

		if strings.Contains(nameLower, term) || strings.Contains(urlLower, term) {
			color := self.getMethodColorTag(req.Request.Method)
			label := "[" + color + "]" + req.Request.Method + "[white] " + req.Name
			self.requestsView.AddItem(label, "", 0, nil)
			matchCount++
		}
	}

	if matchCount == 0 {
		self.requestsView.AddItem("[gray]No matches[white]", "", 0, nil)
	}
}
