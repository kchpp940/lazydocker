package config

import (
	"os"
	"path/filepath"

	"github.com/jesseduffield/yaml"
)

type ConfigWriter struct {
	configDir string
}

func NewConfigWriter(configDir string) *ConfigWriter {
	return &ConfigWriter{
		configDir: configDir,
	}
}

func (w *ConfigWriter) ConfigDir() string {
	return w.configDir
}

func (w *ConfigWriter) ConfigFilename() string {
	return filepath.Join(w.configDir, "config.yml")
}

func (w *ConfigWriter) Write(config *UserConfig) error {
	file, err := os.OpenFile(w.ConfigFilename(), os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o666)
	if err != nil {
		return err
	}
	defer file.Close()

	return yaml.NewEncoder(file).Encode(config)
}

func (w *ConfigWriter) Update(updateFn func(*UserConfig) error) error {
	reader := NewConfigReader(w.configDir)
	userConfig, err := reader.Read()
	if err != nil {
		return err
	}

	if err := updateFn(userConfig); err != nil {
		return err
	}

	return w.Write(userConfig)
}
