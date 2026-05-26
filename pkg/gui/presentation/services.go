package presentation

import (
	"strings"

	"github.com/fatih/color"
	"github.com/jesseduffield/lazydocker/pkg/commands"
	"github.com/jesseduffield/lazydocker/pkg/config"
	"github.com/jesseduffield/lazydocker/pkg/utils"
)

func GetServiceDisplayStrings(guiConfig *config.GuiConfig, alertsConfig *config.AlertsConfig, service *commands.Service) []string {
	if service.Container == nil {
		var containerState string
		switch guiConfig.ContainerStatusHealthStyle {
		case "short":
			containerState = "n"
		case "icon":
			containerState = "."
		case "long":
			fallthrough
		default:
			containerState = "none"
		}

		return []string{
			utils.ColoredString(containerState, color.FgBlue),
			"",
			service.Name,
			"",
			"",
			"",
			"",
		}
	}

	container := service.Container
	return []string{
		getContainerDisplayStatus(guiConfig, container),
		getContainerDisplaySubstatus(guiConfig, container),
		service.Name,
		getDisplayCPUPerc(container),
		utils.ColoredString(displayPorts(container), color.FgYellow),
		utils.ColoredString(displayContainerImage(container), color.FgMagenta),
		getServiceAlertBadge(alertsConfig, service),
	}
}

// getServiceAlertBadge returns a red badge summarising the deduplicated alert
// kinds across all containers that belong to the service, or an empty string
// when no threshold is exceeded by any container.
func getServiceAlertBadge(alertsConfig *config.AlertsConfig, s *commands.Service) string {
	kinds := commands.ServiceAlertKinds(alertsConfig, s)
	if len(kinds) == 0 {
		return ""
	}

	letters := make([]string, len(kinds))
	for i, k := range kinds {
		switch k {
		case commands.AlertCPU:
			letters[i] = "C"
		case commands.AlertMemory:
			letters[i] = "M"
		case commands.AlertRestart:
			letters[i] = "R"
		case commands.AlertUnhealthy:
			letters[i] = "U"
		default:
			letters[i] = "?"
		}
	}
	return utils.ColoredString("["+strings.Join(letters, "")+"]", color.FgRed)
}
