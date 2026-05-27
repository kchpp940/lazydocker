package config

import (
	"os"
	"path/filepath"

	"github.com/OpenPeeDeeP/xdg"
	"github.com/jesseduffield/yaml"
)

type ConfigReader struct {
	configDir string
}

func NewConfigReader(configDir string) *ConfigReader {
	return &ConfigReader{
		configDir: configDir,
	}
}

func (r *ConfigReader) ConfigDir() string {
	return r.configDir
}

func (r *ConfigReader) ConfigFilename() string {
	return filepath.Join(r.configDir, "config.yml")
}

func (r *ConfigReader) Read() (*UserConfig, error) {
	fileName := r.ConfigFilename()

	if _, err := os.Stat(fileName); err != nil {
		if os.IsNotExist(err) {
			file, err := os.Create(fileName)
			if err != nil {
				return nil, err
			}
			file.Close()
		} else {
			return nil, err
		}
	}

	content, err := os.ReadFile(fileName)
	if err != nil {
		return nil, err
	}

	var config UserConfig
	if err := yaml.Unmarshal(content, &config); err != nil {
		return nil, err
	}

	return &config, nil
}

func (r *ConfigReader) ReadWithDefaults() (*UserConfig, error) {
	defaultConfig := GetDefaultConfig()
	return r.ReadInto(&defaultConfig)
}

func (r *ConfigReader) ReadInto(base *UserConfig) (*UserConfig, error) {
	fileName := r.ConfigFilename()

	if _, err := os.Stat(fileName); err != nil {
		if os.IsNotExist(err) {
			file, err := os.Create(fileName)
			if err != nil {
				return nil, err
			}
			file.Close()
		} else {
			return nil, err
		}
	}

	content, err := os.ReadFile(fileName)
	if err != nil {
		return nil, err
	}

	if err := yaml.Unmarshal(content, base); err != nil {
		return nil, err
	}

	return base, nil
}

func GetConfigDir(projectName string) string {
	legacyConfigDirectory := configDirForVendor("jesseduffield", projectName)
	if _, err := os.Stat(legacyConfigDirectory); !os.IsNotExist(err) {
		return legacyConfigDirectory
	}
	return configDirForVendor("", projectName)
}

func FindOrCreateConfigDir(projectName string) (string, error) {
	folder := GetConfigDir(projectName)

	err := os.MkdirAll(folder, 0o755)
	if err != nil {
		return "", err
	}

	return folder, nil
}

func configDirForVendor(vendor string, projectName string) string {
	envConfigDir := os.Getenv("CONFIG_DIR")
	if envConfigDir != "" {
		return envConfigDir
	}
	configDirs := xdg.New(vendor, projectName)
	return configDirs.ConfigHome()
}
