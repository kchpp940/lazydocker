package config

import "os"

type AppConfig struct {
	Debug       bool   `long:"debug" env:"DEBUG" default:"false"`
	Version     string `long:"version" env:"VERSION" default:"unversioned"`
	Commit      string `long:"commit" env:"COMMIT"`
	BuildDate   string `long:"build-date" env:"BUILD_DATE"`
	Name        string `long:"name" env:"NAME" default:"lazydocker"`
	BuildSource string `long:"build-source" env:"BUILD_SOURCE" default:""`
	UserConfig  *UserConfig
	ConfigDir   string
	ProjectDir  string
	ProjectName string

	configService  *ConfigService
	ProfileService ProfileService
}

type ProfileService interface {
	GetProfiles() map[string]*ComposeProfile
	GetActiveProfile() *ComposeProfile
	GetActiveProfileName() string
	SaveComposeProfile(profile *ComposeProfile) error
	DeleteComposeProfile(name string) error
	SetActiveProfile(name string) error
}

func NewAppConfig(name, version, commit, date string, buildSource string, debuggingFlag bool, composeFiles []string, projectDir string, projectName string) (*AppConfig, error) {
	configService, err := NewConfigService(name)
	if err != nil {
		return nil, err
	}

	userConfig, err := configService.LoadWithComposeFiles(composeFiles)
	if err != nil {
		return nil, err
	}

	appConfig := &AppConfig{
		Name:          name,
		Version:       version,
		Commit:        commit,
		BuildDate:     date,
		Debug:         debuggingFlag || os.Getenv("DEBUG") == "TRUE",
		BuildSource:   buildSource,
		UserConfig:    userConfig,
		ConfigDir:     configService.ConfigDir(),
		ProjectDir:    projectDir,
		ProjectName:   projectName,
		configService: configService,
	}

	return appConfig, nil
}

func (c *AppConfig) WriteToUserConfig(updateConfig func(*UserConfig) error) error {
	return c.configService.Update(updateConfig)
}

func (c *AppConfig) ConfigFilename() string {
	return c.configService.ConfigFilename()
}

func (c *AppConfig) ConfigService() *ConfigService {
	return c.configService
}

func (c *AppConfig) GetActiveProfileName() string {
	if c.ProfileService == nil {
		return ""
	}
	return c.ProfileService.GetActiveProfileName()
}

func (c *AppConfig) GetActiveProfile() *ComposeProfile {
	if c.ProfileService == nil {
		return nil
	}
	return c.ProfileService.GetActiveProfile()
}

func (c *AppConfig) GetComposeProfiles() map[string]*ComposeProfile {
	if c.ProfileService == nil {
		return make(map[string]*ComposeProfile)
	}
	return c.ProfileService.GetProfiles()
}

func (c *AppConfig) SaveComposeProfile(profile *ComposeProfile) error {
	if c.ProfileService == nil {
		return nil
	}
	return c.ProfileService.SaveComposeProfile(profile)
}

func (c *AppConfig) DeleteComposeProfile(name string) error {
	if c.ProfileService == nil {
		return nil
	}
	return c.ProfileService.DeleteComposeProfile(name)
}

func (c *AppConfig) SetActiveProfile(name string) error {
	if c.ProfileService == nil {
		return nil
	}
	return c.ProfileService.SetActiveProfile(name)
}

func LoadUserConfigWithDefaults(configDir string) (*UserConfig, error) {
	reader := NewConfigReader(configDir)
	return reader.ReadWithDefaults()
}

func LoadUserConfig(configDir string, base *UserConfig) (*UserConfig, error) {
	reader := NewConfigReader(configDir)
	return reader.ReadInto(base)
}

func FindOrCreateConfigDirLegacy(projectName string) (string, error) {
	return FindOrCreateConfigDir(projectName)
}

func GetDefaultConfigLegacy() UserConfig {
	return GetDefaultConfig()
}

func ConfigDirLegacy(projectName string) string {
	return GetConfigDir(projectName)
}
