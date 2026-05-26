package presentation

import (
	"fmt"
	"strings"

	"github.com/fatih/color"
	"github.com/jesseduffield/lazydocker/pkg/commands"
	"github.com/jesseduffield/lazydocker/pkg/config"
	"github.com/jesseduffield/lazydocker/pkg/utils"
)

// alertKindLabel returns a short human label for an alert kind.
func alertKindLabel(kind commands.AlertKind) string {
	switch kind {
	case commands.AlertCPU:
		return "CPU"
	case commands.AlertMemory:
		return "Memory"
	case commands.AlertRestart:
		return "Restarts"
	case commands.AlertUnhealthy:
		return "Unhealthy"
	default:
		return string(kind)
	}
}

// RenderContainerAlertSummary produces a human-readable summary of the
// resource anomaly alerts triggered for the supplied container. When no
// alerts are configured or none are triggered, it returns a short informational
// message instead.
func RenderContainerAlertSummary(cfg *config.AlertsConfig, c *commands.Container) (string, error) {
	if cfg == nil || !cfg.Enabled() {
		return utils.ColoredString("No resource alerts configured.", color.FgCyan) +
			"\n\nSet thresholds under `alerts:` in your config.yml to enable them:\n" +
			"  cpuPercent, memoryPercent, restartCount, unhealthy", nil
	}

	alerts := commands.EvaluateContainerAlerts(cfg, c)
	if len(alerts) == 0 {
		return utils.ColoredString("No resource anomalies detected.", color.FgGreen) +
			fmt.Sprintf("\n\nContainer: %s", c.Name), nil
	}

	var b strings.Builder
	b.WriteString(utils.ColoredString(
		fmt.Sprintf("%d resource alert(s) for %s", len(alerts), c.Name),
		color.FgRed,
	))
	b.WriteString("\n\n")
	for _, a := range alerts {
		b.WriteString("  - ")
		b.WriteString(utils.ColoredString(alertKindLabel(a.Kind), color.FgRed))
		b.WriteString(": ")
		b.WriteString(a.Message)
		b.WriteString("\n")
	}
	return b.String(), nil
}

// RenderServiceAlertSummary produces a human-readable, per-container
// breakdown of the resource anomaly alerts for all containers belonging to
// the supplied service. When no alerts are configured or none are triggered,
// it returns a short informational message instead.
func RenderServiceAlertSummary(cfg *config.AlertsConfig, s *commands.Service) (string, error) {
	if cfg == nil || !cfg.Enabled() {
		return utils.ColoredString("No resource alerts configured.", color.FgCyan) +
			"\n\nSet thresholds under `alerts:` in your config.yml to enable them:\n" +
			"  cpuPercent, memoryPercent, restartCount, unhealthy", nil
	}

	perContainer := commands.EvaluateServiceAlerts(cfg, s)
	if len(perContainer) == 0 {
		return utils.ColoredString("No resource anomalies detected.", color.FgGreen) +
			fmt.Sprintf("\n\nService: %s (%d container(s))", s.Name, len(s.Containers)), nil
	}

	var b strings.Builder
	// Count total alerts across all containers
	total := 0
	for _, ca := range perContainer {
		total += len(ca.Alerts)
	}

	b.WriteString(utils.ColoredString(
		fmt.Sprintf("%d resource alert(s) across %d container(s) in service %s",
			total, len(perContainer), s.Name),
		color.FgRed,
	))
	b.WriteString("\n\n")
	for _, ca := range perContainer {
		b.WriteString(utils.ColoredString(ca.Container.Name, color.FgYellow))
		b.WriteString(":\n")
		for _, a := range ca.Alerts {
			b.WriteString("    - ")
			b.WriteString(utils.ColoredString(alertKindLabel(a.Kind), color.FgRed))
			b.WriteString(": ")
			b.WriteString(a.Message)
			b.WriteString("\n")
		}
	}
	return b.String(), nil
}
