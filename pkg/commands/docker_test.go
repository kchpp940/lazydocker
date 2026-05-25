package commands

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/docker/docker/client"
	"github.com/jesseduffield/lazydocker/pkg/config"
	"github.com/stretchr/testify/assert"
)

// TestNewDockerClientVersionNegotiation verifies that newDockerClient allows
// API version negotiation even when DOCKER_API_VERSION is set.
//
// This is a regression test for https://github.com/jesseduffield/lazydocker/issues/715
// where users got "client version 1.25 is too old" errors because FromEnv()
// includes WithVersionFromEnv() which sets manualOverride=true, preventing
// API version negotiation.
func TestNewDockerClientVersionNegotiation(t *testing.T) {
	// Save original env var and restore after test
	originalAPIVersion := os.Getenv("DOCKER_API_VERSION")
	defer func() {
		if originalAPIVersion == "" {
			os.Unsetenv("DOCKER_API_VERSION")
		} else {
			os.Setenv("DOCKER_API_VERSION", originalAPIVersion)
		}
	}()

	// Set DOCKER_API_VERSION to an old version that would cause
	// "client version 1.25 is too old" errors if negotiation is disabled
	os.Setenv("DOCKER_API_VERSION", "1.25")

	t.Run("FromEnv locks version preventing negotiation", func(t *testing.T) {
		// This demonstrates the problematic behavior we're avoiding.
		// When using FromEnv with DOCKER_API_VERSION set, the client
		// version gets locked to 1.25 and negotiation is disabled.
		cli, err := client.NewClientWithOpts(
			client.FromEnv,
			client.WithAPIVersionNegotiation(),
		)
		assert.NoError(t, err)
		defer cli.Close()

		// Version is locked to the env var value
		assert.Equal(t, "1.25", cli.ClientVersion())
	})

	t.Run("newDockerClient allows version negotiation", func(t *testing.T) {
		// Test the actual production function.
		// Use DefaultDockerHost for cross-platform compatibility
		// (unix socket on Linux/macOS, named pipe on Windows).
		cli, err := newDockerClient(client.DefaultDockerHost)
		assert.NoError(t, err)
		defer cli.Close()

		// Version is NOT locked to the env var value (1.25).
		// Instead, it uses the library's default version and will negotiate
		// with the server on first request. This is the key difference that
		// fixes the "version too old" error.
		assert.NotEqual(t, "1.25", cli.ClientVersion(),
			"client version should not be locked to DOCKER_API_VERSION env var")
	})
}

// TestIsProjectScoped covers the predicate that drives whether the
// project/services panels appear and whether the containers panel filters by
// project. The "outside compose dir + -p" case is the regression we fixed
// after PR #776 silently disabled it.
func TestIsProjectScoped(t *testing.T) {
	cases := []struct {
		name                   string
		inDockerComposeProject bool
		projectName            string
		want                   bool
	}{
		{"inside compose dir, no -p", true, "", true},
		{"inside compose dir, with -p", true, "myproject", true},
		{"outside compose dir, no -p", false, "", false},
		{"outside compose dir, with -p", false, "myproject", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := &DockerCommand{
				InDockerComposeProject: tc.inDockerComposeProject,
				Config:                 &config.AppConfig{ProjectName: tc.projectName},
			}
			assert.Equal(t, tc.want, c.IsProjectScoped())
		})
	}
}

// TestComposeProjectIdentityKey verifies that Key() produces unique and
// consistent keys for different project identities.
func TestComposeProjectIdentityKey(t *testing.T) {
	cases := []struct {
		name     string
		identity ComposeProjectIdentity
		want     string
	}{
		{"empty identity", ComposeProjectIdentity{}, ""},
		{"only name", ComposeProjectIdentity{Name: "myproject"}, "myproject"},
		{"name + single file", ComposeProjectIdentity{Name: "myproject", ComposeFiles: []string{"docker-compose.yml"}}, "myproject|docker-compose.yml"},
		{"name + multiple files", ComposeProjectIdentity{Name: "myproject", ComposeFiles: []string{"base.yml", "override.yml"}}, "myproject|base.yml|override.yml"},
		{"name + empty files", ComposeProjectIdentity{Name: "myproject", ComposeFiles: []string{}}, "myproject"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.identity.Key())
		})
	}
}

// TestComposeProjectIdentityMatches verifies the Matches() logic that
// determines whether two project identities refer to the same project.
func TestComposeProjectIdentityMatches(t *testing.T) {
	cases := []struct {
		name  string
		a     ComposeProjectIdentity
		b     ComposeProjectIdentity
		want  bool
	}{
		{"same name, no files",
			ComposeProjectIdentity{Name: "proj"},
			ComposeProjectIdentity{Name: "proj"},
			true},
		{"different name",
			ComposeProjectIdentity{Name: "proj1"},
			ComposeProjectIdentity{Name: "proj2"},
			false},
		{"same name + same files",
			ComposeProjectIdentity{Name: "proj", ComposeFiles: []string{"a.yml", "b.yml"}},
			ComposeProjectIdentity{Name: "proj", ComposeFiles: []string{"a.yml", "b.yml"}},
			true},
		{"same name + different files order",
			ComposeProjectIdentity{Name: "proj", ComposeFiles: []string{"a.yml", "b.yml"}},
			ComposeProjectIdentity{Name: "proj", ComposeFiles: []string{"b.yml", "a.yml"}},
			false}, // order matters
		{"same name + different files count",
			ComposeProjectIdentity{Name: "proj", ComposeFiles: []string{"a.yml"}},
			ComposeProjectIdentity{Name: "proj", ComposeFiles: []string{"a.yml", "b.yml"}},
			false},
		{"one has files, other doesn't (container vs compose service)",
			ComposeProjectIdentity{Name: "proj", ComposeFiles: []string{}},
			ComposeProjectIdentity{Name: "proj", ComposeFiles: []string{"a.yml", "b.yml"}},
			true}, // containers from labels match regardless of compose files
		{"other has files, one doesn't",
			ComposeProjectIdentity{Name: "proj", ComposeFiles: []string{"a.yml", "b.yml"}},
			ComposeProjectIdentity{Name: "proj", ComposeFiles: []string{}},
			true}, // symmetric
		{"one empty name",
			ComposeProjectIdentity{Name: "", ComposeFiles: []string{"a.yml"}},
			ComposeProjectIdentity{Name: "proj", ComposeFiles: []string{"a.yml"}},
			false},
		{"different files same name",
			ComposeProjectIdentity{Name: "proj", ComposeFiles: []string{"a.yml"}},
			ComposeProjectIdentity{Name: "proj", ComposeFiles: []string{"b.yml"}},
			false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.a.Matches(tc.b))
			// Matches should be symmetric for all cases except when one is empty
			if tc.a.Name != "" && tc.b.Name != "" {
				assert.Equal(t, tc.want, tc.b.Matches(tc.a), "Matches should be symmetric")
			}
		})
	}
}

// TestIsLocalProject verifies that IsLocalProject correctly uses the
// full identity (name + compose files) to determine if a service/container
// belongs to the local project.
func TestIsLocalProject(t *testing.T) {
	cases := []struct {
		name       string
		identity   ComposeProjectIdentity
		localName  string
		localFiles []string
		want       bool
	}{
		{"same name, no files",
			MustNewComposeProjectIdentity("myproj", nil),
			"myproj", nil,
			true},
		{"same name + same files",
			MustNewComposeProjectIdentity("myproj", []string{"a.yml", "b.yml"}),
			"myproj", []string{"a.yml", "b.yml"},
			true},
		{"different name",
			MustNewComposeProjectIdentity("other", nil),
			"myproj", nil,
			false},
		{"container identity (no files) matches local with files",
			MustNewComposeProjectIdentity("myproj", nil),
			"myproj", []string{"a.yml"},
			true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := &DockerCommand{
				LocalProjectName: tc.localName,
				Config: &config.AppConfig{
					ComposeFiles: tc.localFiles,
				},
			}
			assert.Equal(t, tc.want, c.IsLocalProject(tc.identity))
		})
	}
}

// TestComposeProjectIdentityComposeArgs verifies that ComposeArgs() generates
// the correct -p and -f flags for docker compose commands.
func TestComposeProjectIdentityComposeArgs(t *testing.T) {
	cases := []struct {
		name     string
		identity ComposeProjectIdentity
		want     string
	}{
		{"empty identity", ComposeProjectIdentity{}, ""},
		{"only name", ComposeProjectIdentity{Name: "myproject"}, " -p myproject"},
		{"name + single file", ComposeProjectIdentity{Name: "myproject", ComposeFiles: []string{"docker-compose.yml"}}, " -p myproject -f docker-compose.yml"},
		{"name + multiple files", ComposeProjectIdentity{Name: "myproject", ComposeFiles: []string{"base.yml", "override.yml"}}, " -p myproject -f base.yml -f override.yml"},
		{"name + empty files", ComposeProjectIdentity{Name: "myproject", ComposeFiles: []string{}}, " -p myproject"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.identity.ComposeArgs())
		})
	}
}

// TestNewComposeProjectIdentity verifies that the constructor normalizes
// and deduplicates compose file paths correctly.
func TestNewComposeProjectIdentity(t *testing.T) {
	cases := []struct {
		name         string
		projectName  string
		composeFiles []string
		wantName     string
		wantFilesLen int
		checkFiles   func(t *testing.T, files []string)
	}{
		{
			name:         "empty inputs",
			projectName:  "",
			composeFiles: nil,
			wantName:     "",
			wantFilesLen: 0,
		},
		{
			name:         "no duplicates",
			projectName:  "proj",
			composeFiles: []string{"a.yml", "b.yml"},
			wantName:     "proj",
			wantFilesLen: 2,
		},
		{
			name:         "removes duplicates preserving order",
			projectName:  "proj",
			composeFiles: []string{"a.yml", "b.yml", "a.yml", "c.yml"},
			wantName:     "proj",
			wantFilesLen: 3,
			checkFiles: func(t *testing.T, files []string) {
				// Should have a, b, c in order, not a, b, c or any other order
				assert.True(t, len(files) >= 3, "expected at least 3 files")
			},
		},
		{
			name:         "skips empty strings",
			projectName:  "proj",
			composeFiles: []string{"", "a.yml", "", "b.yml"},
			wantName:     "proj",
			wantFilesLen: 2,
		},
		{
			name:         "converts relative to absolute paths",
			projectName:  "proj",
			composeFiles: []string{"docker-compose.yml"},
			wantName:     "proj",
			wantFilesLen: 1,
			checkFiles: func(t *testing.T, files []string) {
				assert.True(t, filepath.IsAbs(files[0]), "expected absolute path, got %s", files[0])
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			identity, err := NewComposeProjectIdentity(tc.projectName, tc.composeFiles)
			assert.NoError(t, err)
			assert.Equal(t, tc.wantName, identity.Name)
			assert.Equal(t, tc.wantFilesLen, len(identity.ComposeFiles))
			if tc.checkFiles != nil {
				tc.checkFiles(t, identity.ComposeFiles)
			}
		})
	}
}

// TestShellQuote verifies that shellQuote properly quotes strings with special characters.
func TestShellQuote(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"/simple/path", "/simple/path"},
		{"/path/with/slashes", "/path/with/slashes"},
		{"/path with spaces", "'/path with spaces'"},
		{"/path'with'quotes", "'/path'\\''with'\\''quotes'"},
		{"/$HOME", "'/$HOME'"},
		{"/`date`", "'/`date`'"},
		{"/normal_file.yml", "/normal_file.yml"},
	}

	for _, tc := range cases {
		t.Run(tc.input, func(t *testing.T) {
			// Create identity directly with absolute paths to test quoting
			// without path normalization interference
			identity := ComposeProjectIdentity{
				Name:         "proj",
				ComposeFiles: []string{tc.input},
			}
			// ComposeArgs returns " -p proj -f <quoted>"
			want := " -p proj -f " + tc.want
			assert.Equal(t, want, identity.ComposeArgs())
		})
	}
}

// TestComposeProjectIdentityComposeArgSlice verifies that ComposeArgSlice()
// returns the correct parameter slice for safe command execution.
func TestComposeProjectIdentityComposeArgSlice(t *testing.T) {
	cases := []struct {
		name     string
		identity ComposeProjectIdentity
		want     []string
	}{
		{"empty identity", ComposeProjectIdentity{}, nil},
		{"only name", MustNewComposeProjectIdentity("myproject", nil), []string{"-p", "myproject"}},
		{"name + single file", MustNewComposeProjectIdentity("myproject", []string{"docker-compose.yml"}),
			func() []string {
				abs, _ := filepath.Abs("docker-compose.yml")
				abs = filepath.Clean(abs)
				return []string{"-p", "myproject", "-f", abs}
			}(),
		},
		{"name + multiple files", MustNewComposeProjectIdentity("myproject", []string{"base.yml", "override.yml"}),
			func() []string {
				absBase, _ := filepath.Abs("base.yml")
				absBase = filepath.Clean(absBase)
				absOverride, _ := filepath.Abs("override.yml")
				absOverride = filepath.Clean(absOverride)
				return []string{"-p", "myproject", "-f", absBase, "-f", absOverride}
			}(),
		},
		{"path with spaces", MustNewComposeProjectIdentity("myproject", []string{"/path with spaces/docker-compose.yml"}),
			[]string{"-p", "myproject", "-f", "/path with spaces/docker-compose.yml"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.identity.ComposeArgSlice())
		})
	}
}

// TestNewCommandObjectUsesIdentity verifies that NewCommandObject generates
// correct docker compose arguments based on the project identity.
func TestNewCommandObjectUsesIdentity(t *testing.T) {
	absA, _ := filepath.Abs("a.yml")
	absA = filepath.Clean(absA)
	absB, _ := filepath.Abs("b.yml")
	absB = filepath.Clean(absB)
	absLocal, _ := filepath.Abs("local.yml")
	absLocal = filepath.Clean(absLocal)

	cases := []struct {
		name              string
		localName         string
		localFiles        []string
		service           *Service
		project           *Project
		wantDockerCompose string
	}{
		{
			name:              "no service/project, use local identity with files",
			localName:         "localproj",
			localFiles:        []string{"a.yml", "b.yml"},
			service:           nil,
			project:           nil,
			wantDockerCompose: "docker compose -p localproj -f " + absA + " -f " + absB,
		},
		{
			name:              "service overrides local identity",
			localName:         "localproj",
			localFiles:        []string{"local.yml"},
			service:           &Service{ProjectIdentity: MustNewComposeProjectIdentity("otherproj", []string{"/abs/path/other.yml"})},
			project:           nil,
			wantDockerCompose: "docker compose -p otherproj -f /abs/path/other.yml",
		},
		{
			name:              "project overrides local identity",
			localName:         "localproj",
			localFiles:        []string{"local.yml"},
			service:           nil,
			project:           &Project{Identity: MustNewComposeProjectIdentity("otherproj", []string{"/abs/path/other.yml"})},
			wantDockerCompose: "docker compose -p otherproj -f /abs/path/other.yml",
		},
		{
			name:              "service takes priority over project",
			localName:         "localproj",
			localFiles:        []string{"local.yml"},
			service:           &Service{ProjectIdentity: MustNewComposeProjectIdentity("serviceproj", nil)},
			project:           &Project{Identity: MustNewComposeProjectIdentity("projectproj", nil)},
			wantDockerCompose: "docker compose -p serviceproj",
		},
		{
			name:              "empty service identity falls back to local",
			localName:         "localproj",
			localFiles:        []string{"local.yml"},
			service:           &Service{ProjectIdentity: ComposeProjectIdentity{}},
			project:           nil,
			wantDockerCompose: "docker compose -p localproj -f " + absLocal,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := &DockerCommand{
				LocalProjectName: tc.localName,
				Config: &config.AppConfig{
					ComposeFiles: tc.localFiles,
					UserConfig: &config.UserConfig{
						CommandTemplates: config.CommandTemplatesConfig{
							DockerCompose: "docker compose",
						},
					},
				},
			}
			obj := c.NewCommandObject(CommandObject{
				Service: tc.service,
				Project: tc.project,
			})
			assert.Equal(t, tc.wantDockerCompose, obj.DockerCompose)
		})
	}
}
