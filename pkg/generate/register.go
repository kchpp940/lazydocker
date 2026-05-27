package generate

func init() {
	Register(&KeybindingsGenerator{})
	Register(&I18nGenerator{})
	Register(&AssetsGenerator{})
}
