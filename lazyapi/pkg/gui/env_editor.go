package gui

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
	"github.com/lazyapi/lazyapi/pkg/collections"
	"github.com/lazyapi/lazyapi/pkg/variables"
	"github.com/rivo/tview"
)

// updateEnvDropdown updates the environment dropdown for the current collection
func (self *Gui) updateEnvDropdown() {
	collection := self.collectionManager.GetActiveCollection()
	if collection == nil {
		self.envDropdown.SetOptions([]string{"default"}, nil)
		self.envDropdown.SetCurrentOption(0)
		return
	}

	envNames := self.envManager.GetEnvironmentNames(collection.Info.Name)
	if len(envNames) == 0 {
		envNames = []string{"default"}
	}

	cfg := self.envManager.GetConfig(collection.Info.Name)
	activeIndex := 0
	for i, name := range envNames {
		if name == cfg.Active {
			activeIndex = i
			break
		}
	}

	self.envDropdown.SetOptions(envNames, func(text string, index int) {
		self.envManager.SetActiveEnvironment(collection.Info.Name, text)
		self.envManager.SaveConfig(collection.Info.Name)
	})
	self.envDropdown.SetCurrentOption(activeIndex)
}

// showEnvEditorModal shows the environment variables editor
func (self *Gui) showEnvEditorModal() {
	collection := self.collectionManager.GetActiveCollection()
	if collection == nil {
		self.showResponse(fmt.Sprintf("[yellow]%s[white]", self.tr.NoCollectionSelected), false)
		return
	}

	cfg := self.envManager.GetConfig(collection.Info.Name)
	env := self.envManager.GetActiveEnvironment(collection.Info.Name)

	// Create table for variables
	table := tview.NewTable()
	table.SetBorders(true)
	table.SetSelectable(true, false)
	table.SetFixed(1, 0) // Fix header row

	// Header row
	table.SetCell(0, 0, tview.NewTableCell("Key").SetTextColor(tcell.ColorYellow).SetSelectable(false))
	table.SetCell(0, 1, tview.NewTableCell("Value").SetTextColor(tcell.ColorYellow).SetSelectable(false))
	table.SetCell(0, 2, tview.NewTableCell("Scope").SetTextColor(tcell.ColorYellow).SetSelectable(false))

	// Populate table
	row := 1
	if env != nil {
		for _, v := range env.Values {
			table.SetCell(row, 0, tview.NewTableCell(v.Key))
			table.SetCell(row, 1, tview.NewTableCell(v.Value))
			table.SetCell(row, 2, tview.NewTableCell(cfg.Active).SetTextColor(tcell.ColorGreen))
			row++
		}
	}
	for _, v := range cfg.Globals {
		table.SetCell(row, 0, tview.NewTableCell(v.Key))
		table.SetCell(row, 1, tview.NewTableCell(v.Value))
		table.SetCell(row, 2, tview.NewTableCell("global").SetTextColor(tcell.ColorBlue))
		row++
	}

	if row == 1 {
		table.SetCell(1, 0, tview.NewTableCell("(no variables)").SetTextColor(tcell.ColorGray))
		table.SetCell(1, 1, tview.NewTableCell(""))
		table.SetCell(1, 2, tview.NewTableCell(""))
	}

	// Select first row
	table.Select(1, 0)

	// Environment selector
	envSelector := tview.NewDropDown()
	envSelector.SetLabel("Environment: ")
	envNames := self.envManager.GetEnvironmentNames(collection.Info.Name)
	activeIdx := 0
	for i, name := range envNames {
		if name == cfg.Active {
			activeIdx = i
			break
		}
	}
	envSelector.SetOptions(envNames, nil)
	envSelector.SetCurrentOption(activeIdx)

	// Status bar
	statusBar := tview.NewTextView()
	statusBar.SetDynamicColors(true)
	statusBar.SetTextAlign(tview.AlignCenter)
	statusBar.SetText("[yellow]n[white]: Add | [yellow]d[white]: Delete | [yellow]Enter[white]: Edit | [yellow]q[white]: Close")

	// Layout
	content := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(envSelector, 1, 0, false).
		AddItem(table, 0, 1, true).
		AddItem(statusBar, 1, 0, false)
	content.SetBorder(true)
	content.SetTitle(fmt.Sprintf(" Variables - %s ", collection.Info.Name))
	content.SetBorderColor(tcell.ColorGreen)

	modal := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexColumn).
			AddItem(nil, 0, 1, false).
			AddItem(content, 70, 0, true).
			AddItem(nil, 0, 1, false), 20, 0, true).
		AddItem(nil, 0, 1, false)

	table.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			self.app.SetRoot(self.mainFlex, true)
			self.app.SetFocus(self.collectionsView)
			return nil
		case tcell.KeyCtrlN:
			self.showAddVariableModal(collection.Info.Name)
			return nil
		case tcell.KeyEnter:
			row, _ := table.GetSelection()
			if row > 0 {
				key := table.GetCell(row, 0).Text
				value := table.GetCell(row, 1).Text
				scope := table.GetCell(row, 2).Text
				self.showEditVariableModal(collection.Info.Name, key, value, scope == "global")
			}
			return nil
		case tcell.KeyCtrlD:
			row, _ := table.GetSelection()
			if row > 0 {
				key := table.GetCell(row, 0).Text
				scope := table.GetCell(row, 2).Text
				if scope == "global" {
					self.deleteGlobalVariable(collection.Info.Name, key)
				} else {
					self.deleteEnvVariable(collection.Info.Name, key)
				}
				self.showEnvEditorModal() // Refresh
			}
			return nil
		case tcell.KeyRune:
			switch event.Rune() {
			case 'n', 'N':
				self.showAddVariableModal(collection.Info.Name)
				return nil
			case 'q', 'Q':
				self.app.SetRoot(self.mainFlex, true)
				self.app.SetFocus(self.collectionsView)
				return nil
			case 'd', 'D':
				row, _ := table.GetSelection()
				if row > 0 {
					key := table.GetCell(row, 0).Text
					scope := table.GetCell(row, 2).Text
					if scope == "global" {
						self.deleteGlobalVariable(collection.Info.Name, key)
					} else {
						self.deleteEnvVariable(collection.Info.Name, key)
					}
					self.showEnvEditorModal()
				}
				return nil
			}
		}
		return event
	})

	self.app.SetRoot(modal, true)
	self.app.SetFocus(table)
}

// showAddVariableModal shows modal to add a new variable
func (self *Gui) showAddVariableModal(collectionName string) {
	keyInput := tview.NewInputField()
	keyInput.SetLabel("Key: ")
	keyInput.SetFieldWidth(30)

	valueInput := tview.NewInputField()
	valueInput.SetLabel("Value: ")
	valueInput.SetFieldWidth(30)

	scopeDropdown := tview.NewDropDown()
	scopeDropdown.SetLabel("Scope: ")
	scopeDropdown.SetOptions([]string{"Environment", "Global"}, nil)
	scopeDropdown.SetCurrentOption(0)
	scopeDropdown.SetFieldWidth(15)

	form := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(keyInput, 1, 0, true).
		AddItem(valueInput, 1, 0, false).
		AddItem(scopeDropdown, 1, 0, false)
	form.SetBorder(true)
	form.SetTitle(" Add Variable ")
	form.SetBorderColor(tcell.ColorGreen)

	statusBar := tview.NewTextView()
	statusBar.SetDynamicColors(true)
	statusBar.SetTextAlign(tview.AlignCenter)
	statusBar.SetText("[yellow]Tab[white]: Next | [yellow]Enter[white]: Save | [yellow]Esc[white]: Cancel")

	content := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(form, 5, 0, true).
		AddItem(statusBar, 1, 0, false)

	modal := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexColumn).
			AddItem(nil, 0, 1, false).
			AddItem(content, 50, 0, true).
			AddItem(nil, 0, 1, false), 8, 0, true).
		AddItem(nil, 0, 1, false)

	saveVariable := func() {
		key := keyInput.GetText()
		value := valueInput.GetText()
		_, scope := scopeDropdown.GetCurrentOption()

		if key != "" {
			if scope == "Global" {
				self.envManager.SetGlobal(collectionName, key, value)
			} else {
				self.envManager.SetVariable(collectionName, key, value)
			}
			self.envManager.SaveConfig(collectionName)
		}
		self.showEnvEditorModal()
	}

	keyInput.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			self.showEnvEditorModal()
			return nil
		case tcell.KeyTab, tcell.KeyEnter:
			self.app.SetFocus(valueInput)
			return nil
		}
		return event
	})

	valueInput.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			self.showEnvEditorModal()
			return nil
		case tcell.KeyTab:
			self.app.SetFocus(scopeDropdown)
			return nil
		case tcell.KeyEnter:
			saveVariable()
			return nil
		case tcell.KeyBacktab:
			self.app.SetFocus(keyInput)
			return nil
		}
		return event
	})

	scopeDropdown.SetDoneFunc(func(key tcell.Key) {
		if key == tcell.KeyEnter {
			saveVariable()
		} else if key == tcell.KeyEscape {
			self.showEnvEditorModal()
		} else if key == tcell.KeyTab {
			self.app.SetFocus(keyInput)
		} else if key == tcell.KeyBacktab {
			self.app.SetFocus(valueInput)
		}
	})

	self.app.SetRoot(modal, true)
	self.app.SetFocus(keyInput)
}

// showEditVariableModal shows modal to edit an existing variable
func (self *Gui) showEditVariableModal(collectionName, key, value string, isGlobal bool) {
	valueInput := tview.NewInputField()
	valueInput.SetLabel(key + ": ")
	valueInput.SetText(value)
	valueInput.SetFieldWidth(40)

	form := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(valueInput, 1, 0, true)
	form.SetBorder(true)
	form.SetTitle(" Edit Variable ")
	form.SetBorderColor(tcell.ColorYellow)

	statusBar := tview.NewTextView()
	statusBar.SetDynamicColors(true)
	statusBar.SetTextAlign(tview.AlignCenter)
	statusBar.SetText("[yellow]Enter[white]: Save | [yellow]Esc[white]: Cancel")

	content := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(form, 3, 0, true).
		AddItem(statusBar, 1, 0, false)

	modal := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexColumn).
			AddItem(nil, 0, 1, false).
			AddItem(content, 50, 0, true).
			AddItem(nil, 0, 1, false), 6, 0, true).
		AddItem(nil, 0, 1, false)

	valueInput.SetDoneFunc(func(k tcell.Key) {
		if k == tcell.KeyEnter {
			newValue := valueInput.GetText()
			if isGlobal {
				self.envManager.SetGlobal(collectionName, key, newValue)
			} else {
				self.envManager.SetVariable(collectionName, key, newValue)
			}
			self.envManager.SaveConfig(collectionName)
			self.showEnvEditorModal()
		} else if k == tcell.KeyEscape {
			self.showEnvEditorModal()
		}
	})

	self.app.SetRoot(modal, true)
	self.app.SetFocus(valueInput)
}

// deleteEnvVariable deletes a variable from the active environment
func (self *Gui) deleteEnvVariable(collectionName, key string) {
	env := self.envManager.GetActiveEnvironment(collectionName)
	if env == nil {
		return
	}
	for i, v := range env.Values {
		if v.Key == key {
			env.Values = append(env.Values[:i], env.Values[i+1:]...)
			self.envManager.SaveConfig(collectionName)
			return
		}
	}
}

// deleteGlobalVariable deletes a global variable
func (self *Gui) deleteGlobalVariable(collectionName, key string) {
	cfg := self.envManager.GetConfig(collectionName)
	for i, v := range cfg.Globals {
		if v.Key == key {
			cfg.Globals = append(cfg.Globals[:i], cfg.Globals[i+1:]...)
			self.envManager.SaveConfig(collectionName)
			return
		}
	}
}

// getResolvedVariables returns all variables for the current collection, resolved
func (self *Gui) getResolvedVariables() map[string]string {
	collection := self.collectionManager.GetActiveCollection()
	if collection == nil {
		return nil
	}
	return self.envManager.GetAllVariables(collection)
}

// substituteVariables substitutes {{var}} in text with actual values
func (self *Gui) substituteVariables(text string) string {
	vars := self.getResolvedVariables()
	if vars == nil {
		return text
	}
	return variables.Substitute(text, vars)
}

// showImportEnvModal shows modal to import .env file
func (self *Gui) showImportEnvModal() {
	collection := self.collectionManager.GetActiveCollection()
	if collection == nil {
		self.showResponse(fmt.Sprintf("[yellow]%s[white]", self.tr.NoCollectionSelected), false)
		return
	}

	input := tview.NewInputField()
	input.SetLabel("Path to .env: ")
	input.SetFieldWidth(50)
	input.SetPlaceholder("/path/to/.env")

	form := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(input, 1, 0, true)
	form.SetBorder(true)
	form.SetTitle(" Import .env ")
	form.SetBorderColor(tcell.ColorGreen)

	statusBar := tview.NewTextView()
	statusBar.SetDynamicColors(true)
	statusBar.SetTextAlign(tview.AlignCenter)
	statusBar.SetText("[yellow]Enter[white]: Import | [yellow]Esc[white]: Cancel")

	content := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(form, 3, 0, true).
		AddItem(statusBar, 1, 0, false)

	modal := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexColumn).
			AddItem(nil, 0, 1, false).
			AddItem(content, 60, 0, true).
			AddItem(nil, 0, 1, false), 6, 0, true).
		AddItem(nil, 0, 1, false)

	input.SetDoneFunc(func(key tcell.Key) {
		if key == tcell.KeyEnter {
			path := input.GetText()
			if path != "" {
				vars, err := variables.ParseDotEnv(path)
				if err != nil {
					self.showResponse(fmt.Sprintf("[red]Error:[white] %s", err.Error()), false)
				} else {
					// Convert to collections.Variable
					collVars := make([]collections.Variable, len(vars))
					for i, v := range vars {
						collVars[i] = collections.Variable{
							Key:     v.Key,
							Value:   v.Value,
							Type:    v.Type,
							Enabled: v.Enabled,
						}
					}
					self.envManager.ImportDotEnv(collection.Info.Name, collVars)
					self.envManager.SaveConfig(collection.Info.Name)
					self.showResponse(fmt.Sprintf("[green]Imported %d variables from .env[white]", len(vars)), false)
				}
			}
			self.app.SetRoot(self.mainFlex, true)
			self.app.SetFocus(self.collectionsView)
		} else if key == tcell.KeyEscape {
			self.app.SetRoot(self.mainFlex, true)
			self.app.SetFocus(self.collectionsView)
		}
	})

	self.app.SetRoot(modal, true)
	self.app.SetFocus(input)
}
