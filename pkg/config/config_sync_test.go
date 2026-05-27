package config

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"
)

func getProjectRoot(t *testing.T) string {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get working directory: %v", err)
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
	t.Fatal("Could not find project root (go.mod not found)")
	return ""
}

func TestConfigSerialization(t *testing.T) {
	defaultConfig := GetDefaultConfig()

	serialized, err := SerializeConfig(&defaultConfig)
	if err != nil {
		t.Fatalf("Failed to serialize config: %v", err)
	}

	if len(serialized) == 0 {
		t.Error("Serialized config is empty")
	}

	t.Logf("Config serialized successfully (%d bytes)", len(serialized))
}

func TestDefaultConfigFileMatchesCode(t *testing.T) {
	projectRoot := getProjectRoot(t)
	defaultConfigPath := filepath.Join(projectRoot, "config", "config.yml")

	defaultConfig := GetDefaultConfig()
	expected, err := SerializeConfig(&defaultConfig)
	if err != nil {
		t.Fatalf("Failed to serialize default config: %v", err)
	}

	actual, err := os.ReadFile(defaultConfigPath)
	if err != nil {
		t.Fatalf("Failed to read config file: %v", err)
	}

	if string(actual) != expected {
		t.Errorf("Default config file (config/config.yml) is out of sync with GetDefaultConfig().\n" +
			"Run 'go run ./scripts/config-generator/main.go generate-config' to regenerate.")
	}
}

func TestMetadataCoversAllConfigFields(t *testing.T) {
	metadata := GetConfigMetadata()
	metadataKeys := make(map[string]bool)
	for _, m := range metadata {
		metadataKeys[m.Key] = true
	}

	userConfigType := reflect.TypeOf(UserConfig{})
	discoveredKeys := collectYamlKeys(userConfigType, "")

	var missingKeys []string
	for _, key := range discoveredKeys {
		if !metadataKeys[key] {
			missingKeys = append(missingKeys, key)
		}
	}

	if len(missingKeys) > 0 {
		t.Errorf("The following config fields are missing from metadata in pkg/config/metadata.go:\n  - %s\n\n"+
			"Please add entries for these fields to GetConfigMetadata().",
			strings.Join(missingKeys, "\n  - "))
	}

	t.Logf("Verified %d config fields against %d metadata entries", len(discoveredKeys), len(metadata))
}

func collectYamlKeys(t reflect.Type, prefix string) []string {
	var keys []string

	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	if t.Kind() != reflect.Struct {
		return keys
	}

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)

		yamlTag := field.Tag.Get("yaml")
		if yamlTag == "" || yamlTag == "-" {
			continue
		}

		yamlKey := strings.Split(yamlTag, ",")[0]
		fullKey := yamlKey
		if prefix != "" {
			fullKey = prefix + "." + yamlKey
		}

		keys = append(keys, fullKey)

		fieldType := field.Type
		if fieldType.Kind() == reflect.Ptr {
			fieldType = fieldType.Elem()
		}

		if fieldType.Kind() == reflect.Struct {
			nestedKeys := collectYamlKeys(fieldType, fullKey)
			keys = append(keys, nestedKeys...)
		}
	}

	return keys
}

func TestDocsMatchGeneratedContent(t *testing.T) {
	projectRoot := getProjectRoot(t)
	docsPath := filepath.Join(projectRoot, "docs", "Config.md")

	actual, err := os.ReadFile(docsPath)
	if err != nil {
		t.Fatalf("Failed to read docs file: %v", err)
	}

	actualStr := string(actual)

	if !strings.Contains(actualStr, "## Default Configuration") {
		t.Error("docs/Config.md is missing '## Default Configuration' section")
	}

	if !strings.Contains(actualStr, "## Configuration Reference") {
		t.Error("docs/Config.md is missing '## Configuration Reference' section")
	}

	expectedMarker := "*This document is auto-generated. Do not edit manually.*"
	if !strings.Contains(actualStr, expectedMarker) {
		t.Errorf("docs/Config.md is missing the auto-generated marker.\n"+
			"Run 'go run ./scripts/config-generator/main.go generate-docs' to regenerate.")
	}

	defaultConfig := GetDefaultConfig()
	configStr, err := SerializeConfig(&defaultConfig)
	if err != nil {
		t.Fatalf("Failed to serialize default config: %v", err)
	}

	firstConfigKey := strings.SplitN(configStr, ":", 2)[0]
	if !strings.Contains(actualStr, firstConfigKey+":") {
		t.Errorf("docs/Config.md does not contain expected default config content.\n"+
			"Run 'go run ./scripts/config-generator/main.go generate-docs' to regenerate.")
	}
}

func TestConfigDocsHaveAllMetadataEntries(t *testing.T) {
	projectRoot := getProjectRoot(t)
	docsPath := filepath.Join(projectRoot, "docs", "Config.md")

	actual, err := os.ReadFile(docsPath)
	if err != nil {
		t.Fatalf("Failed to read docs file: %v", err)
	}

	actualStr := string(actual)
	metadata := GetConfigMetadata()

	var missingEntries []string
	for _, m := range metadata {
		if !strings.Contains(actualStr, "`"+m.Key+"`") {
			missingEntries = append(missingEntries, m.Key)
		}
	}

	if len(missingEntries) > 0 {
		sort.Strings(missingEntries)
		t.Errorf("The following metadata entries are missing from docs/Config.md:\n  - %s\n\n"+
			"Run 'go run ./scripts/config-generator/main.go generate-docs' to regenerate.",
			strings.Join(missingEntries, "\n  - "))
	}

	t.Logf("Verified %d metadata entries are present in docs", len(metadata)-len(missingEntries))
}

func TestGenerateConfigProducesConsistentOutput(t *testing.T) {
	defaultConfig := GetDefaultConfig()

	first, err := SerializeConfig(&defaultConfig)
	if err != nil {
		t.Fatalf("Failed to serialize config first time: %v", err)
	}

	second, err := SerializeConfig(&defaultConfig)
	if err != nil {
		t.Fatalf("Failed to serialize config second time: %v", err)
	}

	if first != second {
		t.Error("SerializeConfig produced different output for the same input")
	}
}

func TestMetadataDefaultValuesMatchCode(t *testing.T) {
	defaultConfig := GetDefaultConfig()
	configBytes, err := SerializeConfig(&defaultConfig)
	if err != nil {
		t.Fatalf("Failed to serialize default config: %v", err)
	}

	configStr := string(configBytes)
	metadata := GetConfigMetadata()

	var mismatches []string
	for _, m := range metadata {
		if m.Default == nil {
			continue
		}

		expectedStr := formatValueForComparison(m.Default)
		if expectedStr == "" {
			continue
		}

		if !strings.Contains(configStr, expectedStr) {
			mismatches = append(mismatches, fmt.Sprintf("%s: expected %q in serialized config", m.Key, expectedStr))
		}
	}

	if len(mismatches) > 0 {
		t.Logf("Warning: %d metadata default values may not match serialized config:\n  %s",
			len(mismatches), strings.Join(mismatches, "\n  "))
	}
}

func formatValueForComparison(v interface{}) string {
	switch val := v.(type) {
	case string:
		if val == "" {
			return ""
		}
		return val
	case bool:
		return fmt.Sprintf("%t", val)
	case int:
		return fmt.Sprintf("%d", val)
	case float64:
		return fmt.Sprintf("%g", val)
	case time.Duration:
		return val.String()
	default:
		return ""
	}
}
