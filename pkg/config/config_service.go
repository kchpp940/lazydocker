package config

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/jesseduffield/yaml"
)

var legacyKeyMappings = map[string]string{
	"gui.scrollHeight":               "gui.scrollHeight",
	"gui.language":                   "gui.language",
	"gui.scrollPastBottom":           "gui.scrollPastBottom",
	"gui.mouseEvents":                "gui.mouseEvents",
	"gui.theme":                      "gui.theme",
	"gui.showAllContainers":          "gui.showAllContainers",
	"gui.returnImmediately":          "gui.returnImmediately",
	"gui.wrapMainPanel":              "gui.wrapMainPanel",
	"gui.legacySortContainers":       "gui.legacySortContainers",
	"gui.sidePanelWidth":             "gui.sidePanelWidth",
	"gui.showBottomLine":             "gui.showBottomLine",
	"gui.expandFocusedSidePanel":     "gui.expandFocusedSidePanel",
	"gui.screenMode":                 "gui.screenMode",
	"gui.containerStatusHealthStyle": "gui.containerStatusHealthStyle",
	"gui.border":                     "gui.border",
	"confirmOnQuit":                  "confirmOnQuit",
	"logs.timestamps":                "logs.timestamps",
	"logs.since":                     "logs.since",
	"logs.tail":                      "logs.tail",
	"oS.openCommand":                 "oS.openCommand",
	"oS.openLinkCommand":             "oS.openLinkCommand",
	"stats.maxDuration":              "stats.maxDuration",
	"stats.graphs":                   "stats.graphs",
	"commandTemplates":               "commandTemplates",
	"customCommands":                 "customCommands",
	"bulkCommands":                   "bulkCommands",
	"replacements.imageNamePrefixes": "replacements.imageNamePrefixes",
	"ignore":                         "ignore",
	"profiles":                       "profiles",
}

type ConfigService struct {
	configDir string
	reader    *ConfigReader
	writer    *ConfigWriter
}

func NewConfigService(projectName string) (*ConfigService, error) {
	configDir, err := FindOrCreateConfigDir(projectName)
	if err != nil {
		return nil, err
	}

	return &ConfigService{
		configDir: configDir,
		reader:    NewConfigReader(configDir),
		writer:    NewConfigWriter(configDir),
	}, nil
}

func NewConfigServiceWithDir(configDir string) *ConfigService {
	return &ConfigService{
		configDir: configDir,
		reader:    NewConfigReader(configDir),
		writer:    NewConfigWriter(configDir),
	}
}

func (s *ConfigService) ConfigDir() string {
	return s.configDir
}

func (s *ConfigService) ConfigFilename() string {
	return filepath.Join(s.configDir, "config.yml")
}

func (s *ConfigService) Load() (*UserConfig, error) {
	return s.reader.ReadWithDefaults()
}

func (s *ConfigService) LoadWithComposeFiles(composeFiles []string) (*UserConfig, error) {
	userConfig, err := s.reader.ReadWithDefaults()
	if err != nil {
		return nil, err
	}

	if len(composeFiles) > 0 {
		userConfig.CommandTemplates.DockerCompose += " -f " + strings.Join(composeFiles, " -f ")
	}

	return userConfig, nil
}

func (s *ConfigService) Read() (*UserConfig, error) {
	return s.reader.Read()
}

func (s *ConfigService) Write(config *UserConfig) error {
	return s.writer.Write(config)
}

func (s *ConfigService) Update(updateFn func(*UserConfig) error) error {
	return s.writer.Update(updateFn)
}

func (s *ConfigService) DefaultConfig() UserConfig {
	return GetDefaultConfig()
}

func (s *ConfigService) Reader() *ConfigReader {
	return s.reader
}

func (s *ConfigService) Writer() *ConfigWriter {
	return s.writer
}

func (s *ConfigService) DefaultConfigYAML() (string, error) {
	defaultConfig := GetDefaultConfig()
	var buf bytes.Buffer
	encoder := yaml.NewEncoder(&buf)
	if err := encoder.Encode(defaultConfig); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func (s *ConfigService) UserConfigYAML() (string, error) {
	userConfig, err := s.reader.Read()
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	encoder := yaml.NewEncoder(&buf)
	if err := encoder.Encode(userConfig); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func (s *ConfigService) MergedConfigYAML() (string, error) {
	mergedConfig, err := s.reader.ReadWithDefaults()
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	encoder := yaml.NewEncoder(&buf)
	if err := encoder.Encode(mergedConfig); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func (s *ConfigService) StatusPageInfo() map[string]interface{} {
	info := make(map[string]interface{})
	info["configDir"] = s.configDir
	info["configFile"] = s.ConfigFilename()

	userConfig, err := s.reader.Read()
	if err == nil {
		info["userConfig"] = userConfig
	} else {
		info["userConfigError"] = err.Error()
	}

	defaultConfig := GetDefaultConfig()
	info["defaultConfig"] = defaultConfig

	return info
}

func (s *ConfigService) NormalizeLegacyKeys(configMap map[string]interface{}) map[string]interface{} {
	normalized := make(map[string]interface{})
	for key, value := range configMap {
		if newKey, exists := legacyKeyMappings[key]; exists {
			normalized[newKey] = value
		} else {
			normalized[key] = value
		}
	}
	return normalized
}

func (s *ConfigService) ValidateConfig(config *UserConfig) []string {
	var errors []string

	if config.Gui.SidePanelWidth <= 0 || config.Gui.SidePanelWidth >= 1 {
		errors = append(errors, "gui.sidePanelWidth must be between 0 and 1 (exclusive)")
	}

	validScreenModes := map[string]bool{"normal": true, "half": true, "fullscreen": true}
	if !validScreenModes[config.Gui.ScreenMode] {
		errors = append(errors, fmt.Sprintf("gui.screenMode must be one of: normal, half, fullscreen (got: %s)", config.Gui.ScreenMode))
	}

	validBorderStyles := map[string]bool{"rounded": true, "single": true, "double": true, "hidden": true}
	if !validBorderStyles[config.Gui.Border] {
		errors = append(errors, fmt.Sprintf("gui.border must be one of: rounded, single, double, hidden (got: %s)", config.Gui.Border))
	}

	validStyles := map[string]bool{"long": true, "short": true, "icon": true}
	if !validStyles[config.Gui.ContainerStatusHealthStyle] {
		errors = append(errors, fmt.Sprintf("gui.containerStatusHealthStyle must be one of: long, short, icon (got: %s)", config.Gui.ContainerStatusHealthStyle))
	}

	return errors
}
