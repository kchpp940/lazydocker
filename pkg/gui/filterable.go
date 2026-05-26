package gui

import (
	"strings"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/jesseduffield/lazydocker/pkg/commands"
	"github.com/jesseduffield/lazydocker/pkg/gui/panels"
)

func ContainerMatchesFilter(c *commands.Container, filter panels.ParsedFilter) bool {
	if filter.HasCondition("status") && !filter.MatchField("status", c.Container.State) {
		return false
	}

	if filter.HasCondition("state") && !filter.MatchField("state", c.Container.State) {
		return false
	}

	if filter.HasCondition("name") && !filter.MatchField("name", c.Name) {
		return false
	}

	if filter.HasCondition("project") && !filter.MatchField("project", c.ProjectName) {
		return false
	}

	if filter.HasCondition("service") && !filter.MatchField("service", c.ServiceName) {
		return false
	}

	imageName := strings.TrimPrefix(c.Container.Image, "sha256:")
	if filter.HasCondition("image") && !filter.MatchField("image", imageName) {
		return false
	}

	if filter.HasCondition("port") {
		ports := extractContainerPorts(c.Container.Ports)
		if !filter.MatchPorts(ports) {
			return false
		}
	}

	if filter.HasCondition("label") {
		var labels map[string]string
		if c.DetailsLoaded() && c.Details.Config != nil {
			labels = c.Details.Config.Labels
		} else {
			labels = c.Container.Labels
		}
		if !filter.MatchLabels(labels) {
			return false
		}
	}

	if filter.HasCondition("created") && !filter.MatchTime("created", time.Unix(c.Container.Created, 0)) {
		return false
	}

	displayStrings := getContainerFilterStrings(c)
	for _, s := range displayStrings {
		if filter.MatchString(s) {
			return true
		}
	}

	return filter.FreeText == ""
}

func getContainerFilterStrings(c *commands.Container) []string {
	return []string{
		c.Name,
		c.Container.State,
		c.ProjectName,
		c.ServiceName,
		strings.TrimPrefix(c.Container.Image, "sha256:"),
	}
}

func extractContainerPorts(ports []container.Port) []int {
	result := make([]int, 0, len(ports)*2)
	for _, p := range ports {
		if p.PublicPort > 0 {
			result = append(result, int(p.PublicPort))
		}
		if p.PrivatePort > 0 {
			result = append(result, int(p.PrivatePort))
		}
	}
	return result
}

func ServiceMatchesFilter(s *commands.Service, filter panels.ParsedFilter) bool {
	if filter.HasCondition("name") && !filter.MatchField("name", s.Name) {
		return false
	}

	if filter.HasCondition("project") && !filter.MatchField("project", s.ProjectName) {
		return false
	}

	if s.Container != nil {
		if filter.HasCondition("status") && !filter.MatchField("status", s.Container.Container.State) {
			return false
		}
		if filter.HasCondition("state") && !filter.MatchField("state", s.Container.Container.State) {
			return false
		}
	}

	displayStrings := []string{s.Name, s.ProjectName}
	if s.Container != nil {
		displayStrings = append(displayStrings, s.Container.Container.State)
	}

	for _, str := range displayStrings {
		if filter.MatchString(str) {
			return true
		}
	}

	return filter.FreeText == ""
}

func ImageMatchesFilter(i *commands.Image, filter panels.ParsedFilter) bool {
	if filter.HasCondition("name") && !filter.MatchField("name", i.Name) {
		return false
	}

	if filter.HasCondition("tag") && !filter.MatchField("tag", i.Tag) {
		return false
	}

	if filter.HasCondition("image") && !filter.MatchField("image", i.Name+":"+i.Tag) {
		return false
	}

	if filter.HasCondition("id") && !filter.MatchField("id", i.ID) {
		return false
	}

	if filter.HasCondition("label") && !filter.MatchLabels(i.Image.Labels) {
		return false
	}

	if filter.HasCondition("created") && !filter.MatchTime("created", time.Unix(i.Image.Created, 0)) {
		return false
	}

	displayStrings := []string{i.Name, i.Tag, i.ID}
	for _, str := range displayStrings {
		if filter.MatchString(str) {
			return true
		}
	}

	return filter.FreeText == ""
}

func VolumeMatchesFilter(v *commands.Volume, filter panels.ParsedFilter) bool {
	if filter.HasCondition("name") && !filter.MatchField("name", v.Name) {
		return false
	}

	if filter.HasCondition("driver") && !filter.MatchField("driver", v.Volume.Driver) {
		return false
	}

	if filter.HasCondition("scope") && !filter.MatchField("scope", v.Volume.Scope) {
		return false
	}

	if filter.HasCondition("label") && !filter.MatchLabels(v.Volume.Labels) {
		return false
	}

	if filter.HasCondition("created") {
		if createdTime, err := time.Parse(time.RFC3339, v.Volume.CreatedAt); err == nil {
			if !filter.MatchTime("created", createdTime) {
				return false
			}
		}
	}

	displayStrings := []string{v.Name, v.Volume.Driver, v.Volume.Scope}
	for _, str := range displayStrings {
		if filter.MatchString(str) {
			return true
		}
	}

	return filter.FreeText == ""
}

func NetworkMatchesFilter(n *commands.Network, filter panels.ParsedFilter) bool {
	if filter.HasCondition("name") && !filter.MatchField("name", n.Name) {
		return false
	}

	if filter.HasCondition("driver") && !filter.MatchField("driver", n.Network.Driver) {
		return false
	}

	if filter.HasCondition("scope") && !filter.MatchField("scope", n.Network.Scope) {
		return false
	}

	if filter.HasCondition("label") && !filter.MatchLabels(n.Network.Labels) {
		return false
	}

	if filter.HasCondition("id") && !filter.MatchField("id", n.Network.ID) {
		return false
	}

	displayStrings := []string{n.Name, n.Network.Driver, n.Network.Scope, n.Network.ID}
	for _, str := range displayStrings {
		if filter.MatchString(str) {
			return true
		}
	}

	return filter.FreeText == ""
}
