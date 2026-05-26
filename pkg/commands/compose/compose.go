package compose

import "strings"

// Command holds all the parameters needed to construct a docker compose command.
// Use this struct to pass compose configuration between layers instead of
// concatenating strings manually.
type Command struct {
	// BaseCommand is the base compose command, e.g. "docker compose" or "docker-compose"
	BaseCommand string

	// ProjectName is the -p/--project-name flag value
	ProjectName string

	// ComposeFiles is the list of -f/--file flag values
	ComposeFiles []string

	// EnvFiles is the list of --env-file flag values
	EnvFiles []string

	// Context is the --context flag value for docker context
	Context string

	// WorkingDir is the directory from which to run the command (not part of the command string itself)
	WorkingDir string
}

// NewCommand creates a new ComposeCommand with the given base command.
func NewCommand(baseCommand string) *Command {
	return &Command{
		BaseCommand:  baseCommand,
		ComposeFiles: []string{},
		EnvFiles:     []string{},
	}
}

// WithProjectName sets the project name (-p flag).
func (c *Command) WithProjectName(name string) *Command {
	c.ProjectName = name
	return c
}

// WithComposeFile adds a compose file (-f flag).
func (c *Command) WithComposeFile(file string) *Command {
	if file != "" {
		c.ComposeFiles = append(c.ComposeFiles, file)
	}
	return c
}

// WithComposeFiles adds multiple compose files.
func (c *Command) WithComposeFiles(files []string) *Command {
	for _, f := range files {
		c.WithComposeFile(f)
	}
	return c
}

// WithEnvFile adds an env file (--env-file flag).
func (c *Command) WithEnvFile(file string) *Command {
	if file != "" {
		c.EnvFiles = append(c.EnvFiles, file)
	}
	return c
}

// WithEnvFiles adds multiple env files.
func (c *Command) WithEnvFiles(files []string) *Command {
	for _, f := range files {
		c.WithEnvFile(f)
	}
	return c
}

// WithContext sets the docker context (--context flag).
func (c *Command) WithContext(ctx string) *Command {
	c.Context = ctx
	return c
}

// WithWorkingDir sets the working directory for command execution.
func (c *Command) WithWorkingDir(dir string) *Command {
	c.WorkingDir = dir
	return c
}

// HasProjectName returns true if a project name has been set.
func (c *Command) HasProjectName() bool {
	return c.ProjectName != ""
}

// HasComposeFiles returns true if any compose files have been added.
func (c *Command) HasComposeFiles() bool {
	return len(c.ComposeFiles) > 0
}

// Build constructs the docker compose command string with flags in the
// conventional order:
// baseCommand [--context ctx] [-p project] [-f file1] [-f file2] [--env-file file]
func (c *Command) Build() string {
	parts := []string{c.BaseCommand}

	if c.Context != "" {
		parts = append(parts, "--context", c.Context)
	}

	if c.ProjectName != "" {
		parts = append(parts, "-p", c.ProjectName)
	}

	for _, f := range c.ComposeFiles {
		parts = append(parts, "-f", f)
	}

	for _, f := range c.EnvFiles {
		parts = append(parts, "--env-file", f)
	}

	return strings.Join(parts, " ")
}

// BuildSubcommand builds a command string with a subcommand appended.
// Example: BuildSubcommand("up", "-d") -> "docker compose -p proj up -d"
func (c *Command) BuildSubcommand(subcommand ...string) string {
	base := c.Build()
	if len(subcommand) == 0 {
		return base
	}
	return base + " " + strings.Join(subcommand, " ")
}
