package cheatsheet

import (
	_ "github.com/jesseduffield/lazydocker/pkg/generate"
	"github.com/jesseduffield/lazydocker/pkg/generate"
)

func Check() {
	if err := generate.Check("keybindings"); err != nil {
		panic(err)
	}
}

func GetKeybindingsDir() string {
	return generate.GetProjectRoot() + "/docs/keybindings"
}
