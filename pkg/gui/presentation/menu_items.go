package presentation

import "github.com/jesseduffield/lazydocker/pkg/gui/types"

func GetMenuItemDisplayStrings(menuItem *types.MenuItem) []string {
	if menuItem.GetLabelColumns != nil {
		return menuItem.GetLabelColumns()
	}
	return menuItem.LabelColumns
}
