package types

type MenuItem struct {
	Label string

	// alternative to Label. Allows specifying columns which will be auto-aligned
	LabelColumns []string

	OnPress func() error

	// Only applies when Label is used
	OpensMenu bool

	// GetLabelColumns, when set, is called every time the menu item is rendered
	// to get fresh label columns. This allows dynamic command display text
	// that reflects the current selection state.
	GetLabelColumns func() []string
}
