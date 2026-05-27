package main

import (
	"fmt"
	"os"
	"os/exec"
)

func main() {
	fmt.Fprintln(os.Stderr, "WARNING: This script is deprecated. Please use the unified generator instead:")
	fmt.Fprintln(os.Stderr, "  go run scripts/generate/main.go generate i18n")
	fmt.Fprintln(os.Stderr, "  go run scripts/generate/main.go check i18n")
	fmt.Fprintln(os.Stderr, "Or use make targets:")
	fmt.Fprintln(os.Stderr, "  make generate-i18n")
	fmt.Fprintln(os.Stderr, "  make check-i18n")
	fmt.Fprintln(os.Stderr)

	cmd := exec.Command("go", "run", "scripts/generate/main.go", "generate", "i18n")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	if err := cmd.Run(); err != nil {
		os.Exit(1)
	}
}
