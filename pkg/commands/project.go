package commands

// Project represents a docker compose project.
type Project struct {
	Identity ComposeProjectIdentity
}

// Name returns the project name for display purposes.
func (p *Project) Name() string {
	return p.Identity.Name
}

// Key returns a unique identifier for this project.
func (p *Project) Key() string {
	return p.Identity.Key()
}

// IsLocal returns true if this is the local project (the one we're managing via compose commands).
func (p *Project) IsLocal(dockerCmd *DockerCommand) bool {
	return dockerCmd.IsLocalProject(p.Identity)
}
