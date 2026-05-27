package cheatsheet

import (
	_ "github.com/jesseduffield/lazydocker/pkg/generate"
	"github.com/jesseduffield/lazydocker/pkg/generate"
)

func Generate() {
	if err := generate.Run("keybindings"); err != nil {
		panic(err)
	}
}
