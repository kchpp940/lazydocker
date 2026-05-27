package main

import (
	"fmt"
	"os"

	_ "github.com/jesseduffield/lazydocker/pkg/generate"
	"github.com/jesseduffield/lazydocker/pkg/generate"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "generate", "gen":
		var targets []string
		if len(os.Args) > 2 {
			targets = os.Args[2:]
		}
		if err := generate.Run(targets...); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("\nAll generators completed successfully!")

	case "check":
		var targets []string
		if len(os.Args) > 2 {
			targets = os.Args[2:]
		}
		if err := generate.Check(targets...); err != nil {
			fmt.Fprintf(os.Stderr, "\nError: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("\nAll checks passed!")

	case "list", "ls":
		fmt.Println("Available generators:")
		for _, g := range generate.All() {
			fmt.Printf("  - %s\n", g.Name())
			fmt.Printf("    Output files:\n")
			for _, f := range g.OutputFiles() {
				fmt.Printf("      - %s\n", f)
			}
		}

	case "help", "-h", "--help":
		printUsage()

	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n", command)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`Unified code generation tool for lazydocker

Usage:
  go run scripts/generate/main.go <command> [generators...]

Commands:
  generate, gen  Run generators (all or specified)
  check          Verify generated files are up to date
  list, ls       List available generators
  help           Show this help message

Examples:
  go run scripts/generate/main.go generate           # Run all generators
  go run scripts/generate/main.go generate keybindings  # Run specific generator
  go run scripts/generate/main.go check              # Check all generators
  go run scripts/generate/main.go check i18n         # Check specific generator
  go run scripts/generate/main.go list               # List all generators`)
	fmt.Println()
}
