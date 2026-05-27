package profiles

import (
	"github.com/jesseduffield/lazydocker/pkg/config"
)

type ProfileService struct {
	configService *config.ConfigService
}

func NewProfileService(cfgService *config.ConfigService) *ProfileService {
	return &ProfileService{
		configService: cfgService,
	}
}

func (s *ProfileService) GetProfiles() map[string]*ComposeProfile {
	userConfig, err := s.configService.Read()
	if err != nil {
		return make(map[string]*ComposeProfile)
	}
	if userConfig == nil || userConfig.Profiles.Profiles == nil {
		return make(map[string]*ComposeProfile)
	}
	return userConfig.Profiles.Profiles
}

func (s *ProfileService) GetActiveProfile() *ComposeProfile {
	userConfig, err := s.configService.Read()
	if err != nil {
		return nil
	}
	if userConfig == nil || userConfig.Profiles.ActiveProfile == "" {
		return nil
	}
	return userConfig.Profiles.Profiles[userConfig.Profiles.ActiveProfile]
}

func (s *ProfileService) GetActiveProfileName() string {
	profile := s.GetActiveProfile()
	if profile != nil {
		return profile.Name
	}
	return ""
}

func (s *ProfileService) SaveComposeProfile(profile *ComposeProfile) error {
	return s.configService.Update(func(uc *config.UserConfig) error {
		if uc.Profiles.Profiles == nil {
			uc.Profiles.Profiles = make(map[string]*ComposeProfile)
		}
		uc.Profiles.Profiles[profile.Name] = profile
		return nil
	})
}

func (s *ProfileService) DeleteComposeProfile(name string) error {
	return s.configService.Update(func(uc *config.UserConfig) error {
		if uc.Profiles.Profiles != nil {
			delete(uc.Profiles.Profiles, name)
			if uc.Profiles.ActiveProfile == name {
				uc.Profiles.ActiveProfile = ""
			}
		}
		return nil
	})
}

func (s *ProfileService) SetActiveProfile(name string) error {
	return s.configService.Update(func(uc *config.UserConfig) error {
		if uc.Profiles.Profiles != nil {
			if _, exists := uc.Profiles.Profiles[name]; exists {
				uc.Profiles.ActiveProfile = name
			}
		}
		return nil
	})
}
