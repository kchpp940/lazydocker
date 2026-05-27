package generate

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/jesseduffield/lazycore/pkg/utils"
)

const GeneratedFileHeader = "This file is auto-generated. DO NOT EDIT manually."

type Generator interface {
	Name() string
	Generate() error
	Check() error
	OutputFiles() []string
}

var generators = []Generator{}

func Register(g Generator) {
	generators = append(generators, g)
}

func All() []Generator {
	return generators
}

func Run(names ...string) error {
	targets := generators
	if len(names) > 0 {
		targets = filterByName(names)
		if len(targets) == 0 {
			return fmt.Errorf("no generators found for names: %v", names)
		}
	}

	for _, g := range targets {
		fmt.Printf("Generating %s...\n", g.Name())
		if err := g.Generate(); err != nil {
			return fmt.Errorf("failed to generate %s: %w", g.Name(), err)
		}
		fmt.Printf("✓ %s generated successfully\n", g.Name())
	}
	return nil
}

func Check(names ...string) error {
	targets := generators
	if len(names) > 0 {
		targets = filterByName(names)
		if len(targets) == 0 {
			return fmt.Errorf("no generators found for names: %v", names)
		}
	}

	hasErrors := false
	for _, g := range targets {
		fmt.Printf("Checking %s...\n", g.Name())
		if err := g.Check(); err != nil {
			fmt.Printf("✗ %s check failed: %v\n", g.Name(), err)
			hasErrors = true
		} else {
			fmt.Printf("✓ %s is up to date\n", g.Name())
		}
	}

	if hasErrors {
		return fmt.Errorf("some generators failed check")
	}
	return nil
}

func filterByName(names []string) []Generator {
	nameSet := make(map[string]bool)
	for _, n := range names {
		nameSet[n] = true
	}

	var result []Generator
	for _, g := range generators {
		if nameSet[g.Name()] {
			result = append(result, g)
		}
	}
	return result
}

func GetProjectRoot() string {
	return utils.GetLazyRootDirectory()
}

func WriteFileWithHeader(path, content string) error {
	fullPath := filepath.Join(GetProjectRoot(), path)
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
		return err
	}

	header := fmt.Sprintf("<!-- %s -->\n\n", GeneratedFileHeader)
	return os.WriteFile(fullPath, []byte(header+content), 0o644)
}

func HasGeneratedHeader(path string) (bool, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	return strings.Contains(string(content), GeneratedFileHeader), nil
}

func ListGeneratedFiles() []string {
	var files []string
	for _, g := range generators {
		files = append(files, g.OutputFiles()...)
	}
	return files
}

var generatedFilePatterns = []*regexp.Regexp{
	regexp.MustCompile(`docs/keybindings/Keybindings_\w+\.md$`),
}

func IsGeneratedFile(path string) bool {
	relPath, err := filepath.Rel(GetProjectRoot(), path)
	if err != nil {
		relPath = path
	}
	relPath = filepath.ToSlash(relPath)

	for _, pattern := range generatedFilePatterns {
		if pattern.MatchString(relPath) {
			return true
		}
	}

	generatedFiles := make(map[string]bool)
	for _, f := range ListGeneratedFiles() {
		generatedFiles[f] = true
	}
	return generatedFiles[relPath]
}
