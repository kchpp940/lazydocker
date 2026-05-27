package generate

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"

	"github.com/jesseduffield/lazydocker/pkg/app"
	"github.com/jesseduffield/lazydocker/pkg/config"
	"github.com/jesseduffield/lazydocker/pkg/gui"
	"github.com/jesseduffield/lazydocker/pkg/i18n"
	"github.com/pmezard/go-difflib/difflib"
)

type KeybindingsGenerator struct{}

func (g *KeybindingsGenerator) Name() string {
	return "keybindings"
}

func (g *KeybindingsGenerator) OutputFiles() []string {
	var files []string
	for lang := range i18n.GetTranslationSets() {
		files = append(files, fmt.Sprintf("docs/keybindings/Keybindings_%s.md", lang))
	}
	return files
}

func (g *KeybindingsGenerator) Generate() error {
	dir := filepath.Join(GetProjectRoot(), "docs/keybindings")

	tmpDir, err := os.MkdirTemp("", "lazydocker_config")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmpDir)
	os.Setenv("CONFIG_DIR", tmpDir)

	mConfig, err := config.NewAppConfig("lazydocker", "", "", "", "", true, nil, "", "")
	if err != nil {
		return err
	}

	for lang := range i18n.GetTranslationSets() {
		os.Setenv("LC_ALL", lang)
		mApp, _ := app.NewApp(mConfig)
		mApp.Gui.SetupFakeGui()

		filename := fmt.Sprintf("Keybindings_%s.md", lang)
		path := filepath.Join(dir, filename)

		bindingSections := g.getBindingSections(mApp)
		content := g.formatSections(mApp, bindingSections)
		content = fmt.Sprintf(
			"_This file is auto-generated. To update, make the changes in the "+
				"pkg/i18n directory and then run `make generate` or `go run scripts/generate/main.go keybindings` from the project root._\n\n%s",
			content,
		)

		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			return err
		}
	}

	return nil
}

func (g *KeybindingsGenerator) Check() error {
	dir := filepath.Join(GetProjectRoot(), "docs/keybindings")
	tmpDir := filepath.Join(os.TempDir(), "lazydocker_keybindings")

	if err := os.RemoveAll(tmpDir); err != nil {
		return fmt.Errorf("failed to clean temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	if err := os.MkdirAll(tmpDir, 0o700); err != nil {
		return fmt.Errorf("failed to create temp dir: %w", err)
	}

	configTmpDir, err := os.MkdirTemp("", "lazydocker_config")
	if err != nil {
		return err
	}
	defer os.RemoveAll(configTmpDir)
	os.Setenv("CONFIG_DIR", configTmpDir)

	mConfig, err := config.NewAppConfig("lazydocker", "", "", "", "", true, nil, "", "")
	if err != nil {
		return err
	}

	for lang := range i18n.GetTranslationSets() {
		os.Setenv("LC_ALL", lang)
		mApp, _ := app.NewApp(mConfig)
		mApp.Gui.SetupFakeGui()

		filename := fmt.Sprintf("Keybindings_%s.md", lang)
		tmpPath := filepath.Join(tmpDir, filename)

		bindingSections := g.getBindingSections(mApp)
		content := g.formatSections(mApp, bindingSections)
		content = fmt.Sprintf(
			"_This file is auto-generated. To update, make the changes in the "+
				"pkg/i18n directory and then run `make generate` or `go run scripts/generate/main.go keybindings` from the project root._\n\n%s",
			content,
		)

		if err := os.WriteFile(tmpPath, []byte(content), 0o644); err != nil {
			return err
		}
	}

	actualContent := g.obtainContent(dir)
	expectedContent := g.obtainContent(tmpDir)

	if expectedContent == "" {
		return fmt.Errorf("empty expected content")
	}

	if actualContent != expectedContent {
		if err := difflib.WriteUnifiedDiff(os.Stdout, difflib.UnifiedDiff{
			A:        difflib.SplitLines(expectedContent),
			B:        difflib.SplitLines(actualContent),
			FromFile: "Expected",
			FromDate: "",
			ToFile:   "Actual",
			ToDate:   "",
			Context:  1,
		}); err != nil {
			return err
		}
		return fmt.Errorf(
			"\nKeybindings docs are out of date. Please run `make generate` at the project root and commit the changes",
		)
	}

	return nil
}

func (g *KeybindingsGenerator) getBindingSections(mApp *app.App) []*bindingSection {
	bindingSections := []*bindingSection{}

	for _, binding := range mApp.Gui.GetInitialKeybindings() {
		if binding.Description == "" {
			continue
		}

		viewName := binding.ViewName
		if viewName == "" {
			viewName = "global"
		}

		titleMap := map[string]string{
			"global":     mApp.Tr.GlobalTitle,
			"main":       mApp.Tr.MainTitle,
			"project":    mApp.Tr.ProjectTitle,
			"services":   mApp.Tr.ServicesTitle,
			"containers": mApp.Tr.ContainersTitle,
			"images":     mApp.Tr.ImagesTitle,
			"volumes":    mApp.Tr.VolumesTitle,
			"networks":   mApp.Tr.NetworksTitle,
		}

		bindingSections = g.addBinding(titleMap[viewName], bindingSections, binding)
	}

	return bindingSections
}

func (g *KeybindingsGenerator) addBinding(title string, bindingSections []*bindingSection, binding *gui.Binding) []*bindingSection {
	if binding.Description == "" {
		return bindingSections
	}

	for _, section := range bindingSections {
		if title == section.title {
			section.bindings = append(section.bindings, binding)
			return bindingSections
		}
	}

	section := &bindingSection{
		title:    title,
		bindings: []*gui.Binding{binding},
	}

	return append(bindingSections, section)
}

func (g *KeybindingsGenerator) formatSections(mApp *app.App, bindingSections []*bindingSection) string {
	content := fmt.Sprintf("# Lazydocker %s\n", mApp.Tr.Menu)

	for _, section := range bindingSections {
		content += g.formatTitle(section.title)
		content += "<pre>\n"
		for _, binding := range section.bindings {
			content += g.formatBinding(binding)
		}
		content += "</pre>\n"
	}

	return content
}

func (g *KeybindingsGenerator) formatTitle(title string) string {
	return fmt.Sprintf("\n## %s\n\n", title)
}

func (g *KeybindingsGenerator) formatBinding(binding *gui.Binding) string {
	return fmt.Sprintf("  <kbd>%s</kbd>: %s\n", binding.GetKey(), binding.Description)
}

func (g *KeybindingsGenerator) obtainContent(dir string) string {
	re := regexp.MustCompile(`Keybindings_\w+\.md$`)

	content := ""
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if re.MatchString(path) {
			bytes, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			content += fmt.Sprintf("\n%s\n\n", filepath.Base(path))
			content += string(bytes)
		}
		return nil
	})

	return content
}

type bindingSection struct {
	title    string
	bindings []*gui.Binding
}
