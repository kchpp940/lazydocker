package main

import (
	"fmt"
	"os"
	"os/exec"
)

func main() {
	fmt.Fprintln(os.Stderr, "WARNING: This script is deprecated. Please use the unified generator instead:")
	fmt.Fprintln(os.Stderr, "  go run scripts/generate/main.go generate keybindings")
	fmt.Fprintln(os.Stderr, "  go run scripts/generate/main.go check keybindings")
	fmt.Fprintln(os.Stderr, "Or use make targets:")
	fmt.Fprintln(os.Stderr, "  make generate-keybindings")
	fmt.Fprintln(os.Stderr, "  make check-keybindings")
	fmt.Fprintln(os.Stderr)

	var args []string
	if len(os.Args) >= 2 {
		if os.Args[1] == "generate" {
			args = []string{"run", "scripts/generate/main.go", "generate", "keybindings"}
		} else if os.Args[1] == "check" {
			args = []string{"run", "scripts/generate/main.go", "check", "keybindings"}
		} else {
			fmt.Fprintf(os.Stderr, "Unknown command: %s\n", os.Args[1])
			os.Exit(1)
		}
	} else {
		args = []string{"run", "scripts/generate/main.go", "generate", "keybindings"}
	}

	cmd := exec.Command("go", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	if err := cmd.Run(); err != nil {
		os.Exit(1)
	}
}
