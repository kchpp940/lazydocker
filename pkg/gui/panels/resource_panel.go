package panels

import (
	"github.com/jesseduffield/gocui"
	"github.com/jesseduffield/lazydocker/pkg/commands"
	"github.com/jesseduffield/lazydocker/pkg/config"
	"github.com/jesseduffield/lazydocker/pkg/gui/types"
)

// PanelKeybinding represents a single keybinding for a panel. The ViewName is
// inferred from the panel's view, so it is not included here.
type PanelKeybinding struct {
	Key         interface{}
	Modifier    gocui.Modifier
	Handler     func(*gocui.Gui, *gocui.View) error
	Description string
}

// ResourcePanelConfig is a convenient container for the per-resource data
// mapping that the shared SideListPanel consumes. The cross-cutting concerns
// (filtering, sorting, selection restoration, table column rendering,
// keybinding registration and action menu assembly) all live in SideListPanel
// itself; only the fields below vary from Containers / Services / Images /
// Volumes / Networks.
//
// Example:
//
//	cfg := panels.ResourcePanelConfig[*commands.Container]{
//	    NoItemsMessage:         gui.Tr.NoContainers,
//	    Sort:                   sortContainers,
//	    Filter:                 filterContainers,
//	    GetTableCells:          presentation.GetContainerDisplayStrings,
//	    GetMainTabs:            getContainerTabs,
//	    GetItemContextCacheKey: func(c *commands.Container) string { return "c-" + c.ID },
//	}
//	panel := panels.NewSideListPanel(gui.intoInterface(), gui.Views.Containers, cfg)
type ResourcePanelConfig[T comparable] struct {
	// NoItemsMessage is displayed in the main view when the list is empty and
	// the panel has focus. Leave empty to render nothing.
	NoItemsMessage string

	// Sort is the "less" function used to sort the list. A nil value means
	// "keep the order supplied by the data source".
	Sort func(a, b T) bool

	// Filter is an additional predicate layered on top of the default filter
	// (which includes the typed filter needle and the ignore list).
	Filter func(T) bool

	// GetTableCells returns the cells that are rendered as a table row for
	// the given item.
	GetTableCells func(T) []string

	// GetMainTabs builds the main-view tabs for the selected item. Returning
	// nil or an empty slice disables the main view for this panel.
	GetMainTabs func() []MainTab[T]

	// GetItemContextCacheKey returns the cache key used to decide whether the
	// main view needs to be re-rendered for this item. It should typically
	// include both the item identity and any state that should invalidate the
	// cache (e.g. the container's running state).
	GetItemContextCacheKey func(T) string

	// Hide is a predicate that returns true when the panel should be hidden
	// (e.g. services when not running inside a compose project).
	Hide func() bool

	// OnClick is invoked when the user clicks on an item.
	OnClick func(T) error

	// OnSelect is invoked whenever the selection changes (mouse click or
	// keyboard navigation).
	OnSelect func(T) error

	// OnRerender is invoked after the list has been re-rendered.
	OnRerender func() error

	// DisableFilter disables manual filtering via '/' for this panel.
	DisableFilter bool

	// Keybindings defines the resource-specific keybindings for this panel.
	// The ViewName is automatically set from the panel's view during
	// registration. These are collected by GetInitialKeybindings via
	// ISideListPanel.GetKeybindings.
	Keybindings []PanelKeybinding

	// RemoveMenuItems returns the menu items for the "remove" action on the
	// given item. Returning nil skips the menu and does nothing.
	RemoveMenuItems func(T) []*types.MenuItem

	// RestartMenuItems returns the menu items for the "restart" action on the
	// given item. Only relevant for services. Returning nil skips the menu.
	RestartMenuItems func(T) []*types.MenuItem

	// DownMenuItems returns the menu items for the "down" action on the given
	// item. Only relevant for services/projects. Returning nil skips the menu.
	DownMenuItems func(T) []*types.MenuItem

	// GetCustomCommandContext builds the command object and command list for
	// custom commands on the selected item. Returning (_, nil) skips the menu.
	GetCustomCommandContext func(T) (commands.CommandObject, []config.CustomCommand)

	// GetBulkCommandContext builds the command object and command list for
	// bulk commands. Returning (_, nil) skips the menu.
	GetBulkCommandContext func() (commands.CommandObject, []config.CustomCommand)
}

// NewSideListPanel constructs a SideListPanel from a ResourcePanelConfig and
// the shared IGui. All cross-cutting behaviour (filtering, sorting, selection
// clamping, table rendering, context switching, keybinding registration and
// menu assembly) comes from SideListPanel; this constructor just wires the
// config into the right fields.
func NewSideListPanel[T comparable](
	gui IGui,
	view *gocui.View,
	config ResourcePanelConfig[T],
) *SideListPanel[T] {
	panel := &SideListPanel[T]{
		ListPanel: ListPanel[T]{
			List: NewFilteredList[T](),
			View: view,
		},
		NoItemsMessage:    config.NoItemsMessage,
		Gui:               gui,
		Sort:              config.Sort,
		Filter:            config.Filter,
		GetTableCells:     config.GetTableCells,
		OnClick:           config.OnClick,
		OnSelect:          config.OnSelect,
		OnRerender:        config.OnRerender,
		DisableFilter:     config.DisableFilter,
		Hide:              config.Hide,
		Keybindings:       config.Keybindings,
		RemoveMenuItems:        config.RemoveMenuItems,
		RestartMenuItems:       config.RestartMenuItems,
		DownMenuItems:          config.DownMenuItems,
		GetCustomCommandContext: config.GetCustomCommandContext,
		GetBulkCommandContext:   config.GetBulkCommandContext,
	}

	if config.GetMainTabs != nil || config.GetItemContextCacheKey != nil {
		panel.ContextState = &ContextState[T]{
			GetMainTabs:            config.GetMainTabs,
			GetItemContextCacheKey: config.GetItemContextCacheKey,
		}
	}

	return panel
}

// SetItemsPreservingSelection updates the list items while attempting to keep
// the cursor on the same logical item. It is the shared implementation of the
// "选中项恢复" (selected-item restoration) logic that was previously
// duplicated in Containers, Services, Projects, Images, Volumes and Networks
// refresh handlers.
//
// The algorithm is:
//  1. remember the id (via getId) of the currently selected item, if any;
//  2. swap the underlying items and re-run FilterAndSort;
//  3. look the remembered id up in the new list; if found, move the cursor to
//     it; otherwise fall back to comparing items via equal; if still not
//     found, leave the selection clamped to the new list bounds.
//
// getId must not be nil (pass a function that always returns "" if no id is
// available). equal may be nil to disable the fallback comparison.
func (self *SideListPanel[T]) SetItemsPreservingSelection(
	items []T,
	getId func(T) string,
	equal func(T, T) bool,
) {
	var selectedId string
	var prevItem T
	if self.List != nil {
		if prev, ok := self.List.TryGet(self.SelectedIdx); ok {
			prevItem = prev
			if getId != nil {
				selectedId = getId(prev)
			}
		}
	}

	self.SetItems(items)

	if selectedId == "" && equal == nil {
		return
	}
	if self.List.Len() == 0 {
		return
	}

	if selectedId != "" && getId != nil {
		for i, item := range self.List.GetItems() {
			if getId(item) == selectedId {
				self.SetSelectedLineIdx(i)
				return
			}
		}
	}

	if equal != nil {
		for i, item := range self.List.GetItems() {
			if equal(item, prevItem) {
				self.SetSelectedLineIdx(i)
				return
			}
		}
	}
}

// GetKeybindings returns the panel-specific keybindings. Implements
// ISideListPanel.GetKeybindings so GetInitialKeybindings can collect
// keybindings from all panels.
func (self *SideListPanel[T]) GetKeybindings() []PanelKeybinding {
	return self.Keybindings
}
