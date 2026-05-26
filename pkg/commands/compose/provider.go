package compose

// CommandProvider is the central source for generating docker compose commands.
// All layers (GUI, custom commands, service operations, project operations)
// should use this provider instead of building command strings manually.
//
// The provider holds the base compose configuration (from config and CLI args)
// and provides methods to build commands for different contexts.
type CommandProvider struct {
	baseCommand        string
	globalComposeFiles []string
	globalProjectName  string
}

// NewCommandProvider creates a new command provider.
// baseCommand: typically "docker compose" or "docker-compose" from config
// composeFiles: from CLI -f flags
// projectName: from CLI -p flag
func NewCommandProvider(baseCommand string, composeFiles []string, projectName string) *CommandProvider {
	return &CommandProvider{
		baseCommand:        baseCommand,
		globalComposeFiles: composeFiles,
		globalProjectName:  projectName,
	}
}

// BaseCommand returns the base compose command string.
func (p *CommandProvider) BaseCommand() string {
	return p.baseCommand
}

// NewCommand creates a new ComposeCommand with global configuration pre-applied.
func (p *CommandProvider) NewCommand() *Command {
	cmd := NewCommand(p.baseCommand).
		WithComposeFiles(p.globalComposeFiles)

	if p.globalProjectName != "" {
		cmd.WithProjectName(p.globalProjectName)
	}

	return cmd
}

// NewCommandForProject creates a command for a specific project, overriding global project name.
func (p *CommandProvider) NewCommandForProject(projectName string) *Command {
	cmd := p.NewCommand()
	if projectName != "" {
		cmd.WithProjectName(projectName)
	}
	return cmd
}

// NewCommandForService creates a command for a specific service.
func (p *CommandProvider) NewCommandForService(projectName string) *Command {
	return p.NewCommandForProject(projectName)
}

// HasGlobalProjectName returns true if a global project name was set.
func (p *CommandProvider) HasGlobalProjectName() bool {
	return p.globalProjectName != ""
}

// HasGlobalComposeFiles returns true if global compose files were set.
func (p *CommandProvider) HasGlobalComposeFiles() bool {
	return len(p.globalComposeFiles) > 0
}

// GetGlobalProjectName returns the global project name.
func (p *CommandProvider) GetGlobalProjectName() string {
	return p.globalProjectName
}

// GetGlobalComposeFiles returns the global compose files.
func (p *CommandProvider) GetGlobalComposeFiles() []string {
	return p.globalComposeFiles
}

// UpdateBaseCommand updates the base command (used when switching between "docker compose" and "docker-compose").
func (p *CommandProvider) UpdateBaseCommand(newBaseCommand string) {
	p.baseCommand = newBaseCommand
}
