package commands

import (
	"fmt"

	"github.com/jesseduffield/lazydocker/pkg/config"
	"github.com/samber/lo"
)

// AlertKind identifies which threshold a triggered alert corresponds to.
type AlertKind string

const (
	AlertCPU       AlertKind = "cpu"
	AlertMemory    AlertKind = "memory"
	AlertRestart   AlertKind = "restart"
	AlertUnhealthy AlertKind = "unhealthy"
)

// Alert describes a single triggered resource anomaly for a container.
type Alert struct {
	Kind    AlertKind
	Message string
}

// ContainerAlert bundles a container with the alerts triggered for it.
// Used for service-level aggregation where we need the per-container breakdown.
type ContainerAlert struct {
	Container *Container
	Alerts    []Alert
}

// EvaluateContainerAlerts returns the set of alerts triggered for the given
// container based on the supplied config. It is designed to be cheap to call
// on every panel refresh: it reads only values already available on the
// Container (last stats, inspect details) and performs no I/O.
//
// When the config has no thresholds configured (the default) this function
// always returns nil, so it does not affect existing refresh performance.
func EvaluateContainerAlerts(cfg *config.AlertsConfig, c *Container) []Alert {
	if cfg == nil || !cfg.Enabled() {
		return nil
	}

	var alerts []Alert

	if cfg.CPUPercent > 0 {
		if stats, ok := c.GetLastStats(); ok {
			if stats.DerivedStats.CPUPercentage > cfg.CPUPercent {
				alerts = append(alerts, Alert{
					Kind:    AlertCPU,
					Message: fmt.Sprintf("CPU %.2f%% > %.2f%%", stats.DerivedStats.CPUPercentage, cfg.CPUPercent),
				})
			}
		}
	}

	if cfg.MemoryPercent > 0 {
		if stats, ok := c.GetLastStats(); ok {
			if stats.DerivedStats.MemoryPercentage > cfg.MemoryPercent {
				alerts = append(alerts, Alert{
					Kind:    AlertMemory,
					Message: fmt.Sprintf("Memory %.2f%% > %.2f%%", stats.DerivedStats.MemoryPercentage, cfg.MemoryPercent),
				})
			}
		}
	}

	if cfg.RestartCount > 0 && c.DetailsLoaded() {
		if c.Details.RestartCount >= cfg.RestartCount {
			alerts = append(alerts, Alert{
				Kind:    AlertRestart,
				Message: fmt.Sprintf("RestartCount %d >= %d", c.Details.RestartCount, cfg.RestartCount),
			})
		}
	}

	if cfg.Unhealthy && c.DetailsLoaded() {
		if c.Details.State != nil &&
			c.Details.State.Health != nil &&
			c.Details.State.Health.Status == "unhealthy" {
			alerts = append(alerts, Alert{
				Kind:    AlertUnhealthy,
				Message: "Health is unhealthy",
			})
		}
	}

	return alerts
}

// EvaluateServiceAlerts aggregates alerts across all containers belonging to
// the given service. It returns the per-container breakdown so that the main
// view can display which specific containers triggered which alert kinds.
// When the config is disabled, the returned slice is empty.
func EvaluateServiceAlerts(cfg *config.AlertsConfig, s *Service) []ContainerAlert {
	if cfg == nil || !cfg.Enabled() || len(s.Containers) == 0 {
		return nil
	}

	result := lo.FilterMap(s.Containers, func(c *Container, _ int) (ContainerAlert, bool) {
		alerts := EvaluateContainerAlerts(cfg, c)
		return ContainerAlert{Container: c, Alerts: alerts}, len(alerts) > 0
	})

	return result
}

// ServiceAlertKinds returns the deduplicated set of alert kinds triggered
// across all containers of the service, suitable for rendering a badge.
func ServiceAlertKinds(cfg *config.AlertsConfig, s *Service) []AlertKind {
	perContainer := EvaluateServiceAlerts(cfg, s)
	if len(perContainer) == 0 {
		return nil
	}

	seen := make(map[AlertKind]bool)
	var kinds []AlertKind
	for _, ca := range perContainer {
		for _, a := range ca.Alerts {
			if !seen[a.Kind] {
				seen[a.Kind] = true
				kinds = append(kinds, a.Kind)
			}
		}
	}
	return kinds
}
