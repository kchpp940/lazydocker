package commands

import (
	"path/filepath"
	"strings"
)

// ComposeProjectIdentity represents the complete identity of a docker compose project.
// It combines the project name and compose files to uniquely identify a project.
// This is used to properly associate services and containers with their correct
// project, especially when using -p or multiple -f flags.
type ComposeProjectIdentity struct {
	// Name is the project name (from -p flag, directory name, or compose file name: directive)
	Name string
	// ComposeFiles are the compose files specified via -f flags (may be empty for default compose setups).
	// Files are stored as absolute paths, deduplicated, and order is preserved.
	ComposeFiles []string
}

// NewComposeProjectIdentity creates a new ComposeProjectIdentity with normalized compose files.
// It converts relative paths to absolute paths and removes duplicates while preserving order.
func NewComposeProjectIdentity(name string, composeFiles []string) (ComposeProjectIdentity, error) {
	identity := ComposeProjectIdentity{Name: name}

	if len(composeFiles) == 0 {
		return identity, nil
	}

	// Normalize files: convert to absolute paths and deduplicate
	seen := make(map[string]bool)
	normalized := make([]string, 0, len(composeFiles))

	for _, f := range composeFiles {
		// Skip empty strings
		if f == "" {
			continue
		}

		// Convert to absolute path
		absPath, err := filepath.Abs(f)
		if err != nil {
			// Fall back to original path if we can't make it absolute
			absPath = f
		}

		// Clean the path (resolve . and ..)
		absPath = filepath.Clean(absPath)

		// Deduplicate
		if seen[absPath] {
			continue
		}
		seen[absPath] = true
		normalized = append(normalized, absPath)
	}

	identity.ComposeFiles = normalized
	return identity, nil
}

// MustNewComposeProjectIdentity is like NewComposeProjectIdentity but panics on error.
// Only use this in tests or when you're sure the paths are valid.
func MustNewComposeProjectIdentity(name string, composeFiles []string) ComposeProjectIdentity {
	identity, err := NewComposeProjectIdentity(name, composeFiles)
	if err != nil {
		panic(err)
	}
	return identity
}

// Key returns a string that uniquely identifies this project for comparison purposes.
// The key is guaranteed to be the same for projects that should be considered identical.
// Format: "name|file1.yml|file2.yml" for projects with files, "name" for projects without.
func (i ComposeProjectIdentity) Key() string {
	if i.Name == "" {
		return ""
	}
	if len(i.ComposeFiles) == 0 {
		return i.Name
	}
	return i.Name + "|" + strings.Join(i.ComposeFiles, "|")
}

// Matches returns true if this identity refers to the same project as another identity.
// Two identities match if they have the same project name AND (same compose files
// or one has empty compose files indicating the project was derived from container labels
// which don't include compose file information).
func (i ComposeProjectIdentity) Matches(other ComposeProjectIdentity) bool {
	if i.Name != other.Name {
		return false
	}
	// If either has no compose files specified, consider it a match.
	// This handles the case where containers derive project from labels
	// but don't have compose file information, while services from the
	// compose config do have compose file information.
	if len(i.ComposeFiles) == 0 || len(other.ComposeFiles) == 0 {
		return true
	}
	// Otherwise require exact match of compose files (order matters)
	if len(i.ComposeFiles) != len(other.ComposeFiles) {
		return false
	}
	for j, f := range i.ComposeFiles {
		if f != other.ComposeFiles[j] {
			return false
		}
	}
	return true
}

// IsEmpty returns true if this identity has no project name.
func (i ComposeProjectIdentity) IsEmpty() bool {
	return i.Name == ""
}

// MakeServiceID returns the unique ID for a service within this project.
func (i ComposeProjectIdentity) MakeServiceID(serviceName string) string {
	return i.Key() + "-" + serviceName
}

// shellQuote quotes a string for safe use as a shell argument.
// It handles paths with spaces, special characters, etc.
func shellQuote(s string) string {
	// If the string doesn't contain any shell-special characters, return as-is
	specialChars := " \t\n\r\"'`$\\|&;()<>*?[]{}~"
	if !strings.ContainsAny(s, specialChars) {
		return s
	}
	// Use single quotes, escaping any single quotes within the string
	return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'"
}

// ComposeArgSlice returns the docker compose arguments as a slice of strings.
// This is the safest way to pass arguments to docker compose, avoiding
// shell injection and handling paths with spaces correctly.
// Example: ["-p", "myproject", "-f", "/path with spaces/base.yml", "-f", "/path/override.yml"]
func (i ComposeProjectIdentity) ComposeArgSlice() []string {
	if i.IsEmpty() {
		return nil
	}
	args := make([]string, 0, 2+len(i.ComposeFiles)*2)
	args = append(args, "-p", i.Name)
	for _, f := range i.ComposeFiles {
		args = append(args, "-f", f)
	}
	return args
}

// ComposeArgs returns the docker compose command arguments (-p and -f flags)
// as a properly shell-quoted string that can be safely appended to a command.
// Paths containing spaces or special characters are properly quoted.
// Examples:
//
//	{Name: "proj"}                              → " -p proj"
//	{Name: "proj", ComposeFiles: ["a.yml"]}     → " -p proj -f a.yml"
//	{Name: "proj", ComposeFiles: ["/path with spaces/b.yml"]}
//	                                            → " -p proj -f '/path with spaces/b.yml'"
func (i ComposeProjectIdentity) ComposeArgs() string {
	if i.IsEmpty() {
		return ""
	}
	var sb strings.Builder
	sb.WriteString(" -p ")
	sb.WriteString(shellQuote(i.Name))
	for _, f := range i.ComposeFiles {
		sb.WriteString(" -f ")
		sb.WriteString(shellQuote(f))
	}
	return sb.String()
}
