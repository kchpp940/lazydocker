package gui

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/gocui"
	"github.com/jesseduffield/lazydocker/pkg/commands"
	"github.com/jesseduffield/lazydocker/pkg/gui/panels"
)

func (gui *Gui) handleOpenFilter() error {
	panel, ok := gui.currentListPanel()
	if !ok {
		return nil
	}

	if panel.IsFilterDisabled() {
		return nil
	}

	gui.State.Filter.active = true
	gui.State.Filter.panel = panel
	// Initialize pending state with current committed value
	gui.State.Filter.pendingNeedle = gui.State.Filter.committedNeedle
	gui.State.Filter.pendingParsedFilter = gui.State.Filter.committedParsedFilter
	gui.State.Filter.unsupportedFields = nil

	// Set the text area content to the current filter value
	if gui.State.Filter.committedNeedle != "" {
		gui.Views.Filter.ClearTextArea()
		gui.Views.Filter.WriteString(gui.State.Filter.committedNeedle)
		gui.Views.Filter.SetCursor(len(gui.State.Filter.committedNeedle), 0)
	}

	return gui.switchFocus(gui.Views.Filter)
}

func (gui *Gui) handleToggleGlobalFilter() error {
	gui.State.Filter.global = !gui.State.Filter.global
	return nil
}

func (gui *Gui) onNewFilterNeedle(value string) error {
	parsedFilter := panels.ParseFilter(value)
	var unsupportedFields []string

	// Clear any previous filter warning
	gui.statusManager.removeStatus("filter-warning")

	// Validate fields for the current panel (not global mode)
	if !gui.State.Filter.global && gui.State.Filter.panel != nil {
		unsupportedFields = gui.validateFilterFields(gui.State.Filter.panel, parsedFilter)
	}

	// Always update pending state
	gui.State.Filter.pendingNeedle = value
	gui.State.Filter.pendingParsedFilter = parsedFilter
	gui.State.Filter.unsupportedFields = unsupportedFields

	// If there are unsupported fields, show warning but DO NOT modify committed state
	// The previous valid filter remains active
	if len(unsupportedFields) > 0 {
		gui.showFilterWarning(unsupportedFields)
		return nil
	}

	// Validation passed: apply the filter to the list for real-time preview
	// Note: committed state is only updated when user presses Enter
	gui.applyFilterToPanelsWithFilter(parsedFilter)

	return nil
}

func (gui *Gui) validateFilterFields(panel panels.ISideListPanel, filter panels.ParsedFilter) []string {
	switch p := panel.(type) {
	case *panels.SideListPanel[*commands.Container]:
		return filter.ValidateFields(p.SupportedFields)
	case *panels.SideListPanel[*commands.Service]:
		return filter.ValidateFields(p.SupportedFields)
	case *panels.SideListPanel[*commands.Image]:
		return filter.ValidateFields(p.SupportedFields)
	case *panels.SideListPanel[*commands.Volume]:
		return filter.ValidateFields(p.SupportedFields)
	case *panels.SideListPanel[*commands.Network]:
		return filter.ValidateFields(p.SupportedFields)
	default:
		return nil
	}
}

func (gui *Gui) getPanelSupportedFields(panel panels.ISideListPanel) []string {
	switch p := panel.(type) {
	case *panels.SideListPanel[*commands.Container]:
		return p.SupportedFields
	case *panels.SideListPanel[*commands.Service]:
		return p.SupportedFields
	case *panels.SideListPanel[*commands.Image]:
		return p.SupportedFields
	case *panels.SideListPanel[*commands.Volume]:
		return p.SupportedFields
	case *panels.SideListPanel[*commands.Network]:
		return p.SupportedFields
	default:
		return nil
	}
}

func (gui *Gui) showFilterWarning(unsupportedFields []string) {
	warning := gui.buildFilterWarningMessage(unsupportedFields)
	gui.statusManager.removeStatus("filter-warning")

	newStatus := appStatus{
		name:       warning,
		statusType: "filter-warning",
		duration:   0,
	}
	gui.statusManager.statuses = append([]appStatus{newStatus}, gui.statusManager.statuses...)
}

func (gui *Gui) buildFilterWarningMessage(unsupportedFields []string) string {
	if len(unsupportedFields) == 1 {
		return fmt.Sprintf("Warning: field '%s' is not supported by this panel.", unsupportedFields[0])
	}
	fields := strings.Join(unsupportedFields, "', '")
	return fmt.Sprintf("Warning: fields '%s' are not supported by this panel.", fields)
}

func (gui *Gui) applyFilterToPanels() {
	gui.applyFilterToPanelsWithFilter(gui.State.Filter.committedParsedFilter)
}

func (gui *Gui) applyFilterToPanelsWithFilter(parsedFilter panels.ParsedFilter) {
	if gui.State.Filter.global {
		gui.setPanelParsedFilter(gui.Panels.Containers, parsedFilter)
		gui.setPanelParsedFilter(gui.Panels.Services, parsedFilter)
		gui.setPanelParsedFilter(gui.Panels.Images, parsedFilter)
		gui.setPanelParsedFilter(gui.Panels.Volumes, parsedFilter)
		gui.setPanelParsedFilter(gui.Panels.Networks, parsedFilter)

		_ = gui.Panels.Containers.RerenderList()
		_ = gui.Panels.Services.RerenderList()
		_ = gui.Panels.Images.RerenderList()
		_ = gui.Panels.Volumes.RerenderList()
		_ = gui.Panels.Networks.RerenderList()
	} else if gui.State.Filter.panel != nil {
		switch p := gui.State.Filter.panel.(type) {
		case *panels.SideListPanel[*commands.Container]:
			p.ParsedFilter = parsedFilter
		case *panels.SideListPanel[*commands.Service]:
			p.ParsedFilter = parsedFilter
		case *panels.SideListPanel[*commands.Image]:
			p.ParsedFilter = parsedFilter
		case *panels.SideListPanel[*commands.Volume]:
			p.ParsedFilter = parsedFilter
		case *panels.SideListPanel[*commands.Network]:
			p.ParsedFilter = parsedFilter
		}

		gui.ResetOrigin(gui.State.Filter.panel.GetView())
		_ = gui.State.Filter.panel.RerenderList()
	}
}

func (gui *Gui) setPanelParsedFilter(panel interface{}, parsedFilter panels.ParsedFilter) {
	switch p := panel.(type) {
	case *panels.SideListPanel[*commands.Container]:
		p.ParsedFilter = parsedFilter
	case *panels.SideListPanel[*commands.Service]:
		p.ParsedFilter = parsedFilter
	case *panels.SideListPanel[*commands.Image]:
		p.ParsedFilter = parsedFilter
	case *panels.SideListPanel[*commands.Volume]:
		p.ParsedFilter = parsedFilter
	case *panels.SideListPanel[*commands.Network]:
		p.ParsedFilter = parsedFilter
	}
}

func (gui *Gui) wrapEditor(f func(v *gocui.View, key gocui.Key, ch rune, mod gocui.Modifier) bool) func(v *gocui.View, key gocui.Key, ch rune, mod gocui.Modifier) bool {
	return func(v *gocui.View, key gocui.Key, ch rune, mod gocui.Modifier) bool {
		matched := f(v, key, ch, mod)
		if matched {
			if err := gui.onNewFilterNeedle(v.TextArea.GetContent()); err != nil {
				gui.Log.Error(err)
			}
		}
		return matched
	}
}

func (gui *Gui) escapeFilterPrompt() error {
	// When escaping, restore the committed filter state
	// The pending input is discarded, but any previously committed filter remains
	gui.State.Filter.pendingNeedle = ""
	gui.State.Filter.pendingParsedFilter = panels.ParsedFilter{}
	gui.State.Filter.unsupportedFields = nil
	gui.statusManager.removeStatus("filter-warning")

	// Restore the committed filter to the panel
	gui.applyFilterToPanels()

	gui.State.Filter.active = false
	panel := gui.State.Filter.panel
	gui.State.Filter.panel = nil
	gui.Views.Filter.ClearTextArea()

	if panel != nil {
		gui.ResetOrigin(panel.GetView())
	}

	return gui.returnFocus()
}

func (gui *Gui) clearFilter() error {
	gui.State.Filter.committedNeedle = ""
	gui.State.Filter.committedParsedFilter = panels.ParsedFilter{}
	gui.State.Filter.pendingNeedle = ""
	gui.State.Filter.pendingParsedFilter = panels.ParsedFilter{}
	gui.State.Filter.active = false
	gui.State.Filter.unsupportedFields = nil
	panel := gui.State.Filter.panel
	gui.State.Filter.panel = nil
	gui.Views.Filter.ClearTextArea()

	gui.statusManager.removeStatus("filter-warning")

	emptyFilter := panels.ParsedFilter{}
	gui.setPanelParsedFilter(gui.Panels.Containers, emptyFilter)
	gui.setPanelParsedFilter(gui.Panels.Services, emptyFilter)
	gui.setPanelParsedFilter(gui.Panels.Images, emptyFilter)
	gui.setPanelParsedFilter(gui.Panels.Volumes, emptyFilter)
	gui.setPanelParsedFilter(gui.Panels.Networks, emptyFilter)

	_ = gui.Panels.Containers.RerenderList()
	_ = gui.Panels.Services.RerenderList()
	_ = gui.Panels.Images.RerenderList()
	_ = gui.Panels.Volumes.RerenderList()
	_ = gui.Panels.Networks.RerenderList()

	if panel == nil {
		return nil
	}

	gui.ResetOrigin(panel.GetView())

	return nil
}

// returns to the list view with the filter still applied
func (gui *Gui) commitFilter() error {
	// If there are unsupported fields, do NOT commit - keep the previous committed filter
	// and restore the list to show the previous committed filter
	if len(gui.State.Filter.unsupportedFields) > 0 {
		// Restore the committed filter to the panel
		gui.applyFilterToPanels()

		gui.statusManager.removeStatus("filter-warning")
		gui.State.Filter.active = false
		gui.State.Filter.panel = nil
		gui.State.Filter.pendingNeedle = ""
		gui.State.Filter.pendingParsedFilter = panels.ParsedFilter{}
		gui.State.Filter.unsupportedFields = nil

		return gui.returnFocus()
	}

	// If pending input is empty, clear the filter entirely
	if gui.State.Filter.pendingNeedle == "" {
		if err := gui.clearFilter(); err != nil {
			return err
		}
		return gui.returnFocus()
	}

	// Validation passed: commit the pending filter
	gui.State.Filter.committedNeedle = gui.State.Filter.pendingNeedle
	gui.State.Filter.committedParsedFilter = gui.State.Filter.pendingParsedFilter

	gui.State.Filter.active = false
	gui.State.Filter.panel = nil
	gui.State.Filter.unsupportedFields = nil

	return gui.returnFocus()
}

func (gui *Gui) filterPrompt() string {
	return fmt.Sprintf("%s: ", gui.Tr.FilterPrompt)
}
