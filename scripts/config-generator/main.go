package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/jesseduffield/lazydocker/pkg/config"
	"github.com/jesseduffield/yaml"
)

type Category struct {
	Name  string
	Items []ConfigItem
}

type ConfigItem struct {
	Key         string
	Description string
	DefaultStr  string
	Type        string
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: config-generator <command>")
		fmt.Println("Commands:")
		fmt.Println("  generate-config    - Generate default config.yml")
		fmt.Println("  generate-docs      - Generate Config.md")
		fmt.Println("  generate-all       - Generate both config and docs")
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "generate-config":
		if err := generateConfig(); err != nil {
			fmt.Printf("Error generating config: %v\n", err)
			os.Exit(1)
		}
	case "generate-docs":
		if err := generateDocs(); err != nil {
			fmt.Printf("Error generating docs: %v\n", err)
			os.Exit(1)
		}
	case "generate-all":
		if err := generateConfig(); err != nil {
			fmt.Printf("Error generating config: %v\n", err)
			os.Exit(1)
		}
		if err := generateDocs(); err != nil {
			fmt.Printf("Error generating docs: %v\n", err)
			os.Exit(1)
		}
	default:
		fmt.Printf("Unknown command: %s\n", command)
		os.Exit(1)
	}
}

func generateConfig() error {
	defaultConfig := config.GetDefaultConfig()

	var buf bytes.Buffer
	encoder := yaml.NewEncoder(&buf, yaml.IncludeOmitted)
	if err := encoder.Encode(defaultConfig); err != nil {
		return err
	}

	configPath := filepath.Join(getProjectRoot(), "config", "config.yml")
	if err := os.WriteFile(configPath, buf.Bytes(), 0o644); err != nil {
		return err
	}

	fmt.Printf("Generated config file: %s\n", configPath)
	return nil
}

func generateDocs() error {
	defaultConfig := config.GetDefaultConfig()

	var configBuf bytes.Buffer
	encoder := yaml.NewEncoder(&configBuf, yaml.IncludeOmitted)
	if err := encoder.Encode(defaultConfig); err != nil {
		return err
	}

	metadata := config.GetConfigMetadata()
	categories := buildCategories(metadata)

	docContent := buildDocContent(configBuf.String(), categories)

	docPath := filepath.Join(getProjectRoot(), "docs", "Config.md")
	if err := os.WriteFile(docPath, []byte(docContent), 0o644); err != nil {
		return err
	}

	fmt.Printf("Generated documentation: %s\n", docPath)
	return nil
}

func buildDocContent(defaultConfig string, categories []Category) string {
	var buf strings.Builder

	buf.WriteString(`# User Config:

## Opening The User Config

The location of the user config will differ depending on your OS. You can open it via lazydocker by opening the application, clicking on the 'project' panel at the top left and pressing 'o' (or pressing 'e' if your files open in vim).

Changes to the user config will only take place after closing and re-opening lazydocker

### Locations:

- OSX: ` + "`" + `~/Library/Application Support/jesseduffield/lazydocker/config.yml` + "`" + `
- Linux: ` + "`" + `~/.config/lazydocker/config.yml` + "`" + `
- Windows: ` + "`" + `C:\Users\<User>\AppData\Roaming\lazydocker\config.yml` + "`" + `

JSON schema is available for ` + "`" + `config.yml` + "`" + ` so that IntelliSense in Visual Studio Code
(completion and error checking) is automatically enabled when the [YAML Red Hat][yaml]
extension is installed. However, note that automatic schema detection only works
if your config file is in one of the standard paths mentioned above. If you
override the path to the file, you can still make IntelliSense work by adding

` + "```" + `yaml
# yaml-language-server: $schema=https://json.schemastore.org/lazydocker.json
` + "```" + `

to the top of your config file or via [Visual Studio Code settings.json config][settings].

[yaml]: https://marketplace.visualstudio.com/items?itemName=redhat.vscode-yaml
[settings]: https://github.com/redhat-developer/vscode-yaml#associating-a-schema-to-a-glob-pattern-via-yamlschemas

## Default Configuration

` + "```" + `yml
` + defaultConfig + `
` + "```" + `

## Configuration Reference
`)

	for _, cat := range categories {
		buf.WriteString(fmt.Sprintf("\n### %s\n\n", cat.Name))
		buf.WriteString("| Key | Type | Default | Description |\n")
		buf.WriteString("|-----|------|---------|-------------|\n")
		for _, item := range cat.Items {
			buf.WriteString(fmt.Sprintf("| `%s` | %s | %s | %s |\n",
				item.Key,
				item.Type,
				item.DefaultStr,
				item.Description))
		}
	}

	buf.WriteString(`
## Color Attributes:

For color attributes you can choose an array of attributes (with max one color attribute)
The available attributes are:

- default
- black
- red
- green
- yellow
- blue
- magenta
- cyan
- white
- bold
- reverse # useful for high-contrast
- underline

## Custom Commands

You can add custom commands like so:

` + "```" + `yaml
customCommands:
  containers:
    - name: bash
      attach: true
      command: 'docker exec -it {{ "{{" }} .Container.ID {{ "}}" } bash'
      serviceNames: []
` + "```" + `

You may use the following go templates (such as ` + "`" + `{{ "{{" }} .Container.ID {{ "}}" }` + "`" + ` above) in your commands:
- ` + "`" + `{{ "{{" }} .DockerCompose {{ "}}" }` + "`" + `: the docker compose command (default: ` + "`" + `docker-compose` + "`" + `)
- [` + "`" + `{{ "{{" }} .Container {{ "}}" }` + "`" + `](https://pkg.go.dev/github.com/jesseduffield/lazydocker@v0.20.0/pkg/commands#Container) and its fields. For example: ` + "`" + `{{ "{{" }} .Container.Container.ImageID {{ "}}" }` + "`" + `
- [` + "`" + `{{ "{{" }} .Service {{ "}}" }` + "`" + `](https://pkg.go.dev/github.com/jesseduffield/lazydocker@v0.20.0/pkg/commands#Service) and its fields. For example: ` + "`" + `{{ "{{" }} .Service.Name {{ "}}" }` + "`" + `

## Replacements

You can add replacements like so:

` + "```" + `yaml
replacements:
  imageNamePrefixes:
    '123456789012.dkr.ecr.us-east-1.amazonaws.com': '<prod>'
    '923456789999.dkr.ecr.us-east-1.amazonaws.com': '<dev>'
` + "```" + `

---
*This document is auto-generated. Do not edit manually.*
`)

	return buf.String()
}

func buildCategories(metadata []config.ConfigMetadata) []Category {
	categoryMap := make(map[string][]ConfigItem)

	for _, m := range metadata {
		defaultStr := formatDefault(m.Default)
		categoryMap[m.Category] = append(categoryMap[m.Category], ConfigItem{
			Key:         m.Key,
			Description: m.Description,
			DefaultStr:  defaultStr,
			Type:        m.Type,
		})
	}

	var categoryNames []string
	for name := range categoryMap {
		categoryNames = append(categoryNames, name)
	}
	sort.Strings(categoryNames)

	var categories []Category
	for _, name := range categoryNames {
		items := categoryMap[name]
		sort.Slice(items, func(i, j int) bool {
			return items[i].Key < items[j].Key
		})
		categories = append(categories, Category{
			Name:  name,
			Items: items,
		})
	}

	return categories
}

func formatDefault(value interface{}) string {
	if value == nil {
		return "-"
	}

	switch v := value.(type) {
	case string:
		if v == "" {
			return `""`
		}
		return fmt.Sprintf("`%s`", v)
	case bool:
		return fmt.Sprintf("`%t`", v)
	case int, int32, int64:
		return fmt.Sprintf("`%d`", v)
	case float32, float64:
		return fmt.Sprintf("`%g`", v)
	case time.Duration:
		return fmt.Sprintf("`%s`", v)
	case []string:
		if len(v) == 0 {
			return "`[]`"
		}
		return fmt.Sprintf("`[%s]`", strings.Join(v, ", "))
	case map[string]string:
		if len(v) == 0 {
			return "`{}`"
		}
		return "`{...}`"
	default:
		return "-"
	}
}

func getProjectRoot() string {
	wd, err := os.Getwd()
	if err != nil {
		return "."
	}

	for {
		if _, err := os.Stat(filepath.Join(wd, "go.mod")); err == nil {
			return wd
		}
		parent := filepath.Dir(wd)
		if parent == wd {
			break
		}
		wd = parent
	}
	return "."
}
