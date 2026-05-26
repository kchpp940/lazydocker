package compose

import "testing"

func TestNewCommand(t *testing.T) {
	cmd := NewCommand("docker compose")
	if cmd.BaseCommand != "docker compose" {
		t.Fatalf("Expected base command %q but got %q", "docker compose", cmd.BaseCommand)
	}
	if len(cmd.ComposeFiles) != 0 {
		t.Fatalf("Expected 0 compose files but got %d", len(cmd.ComposeFiles))
	}
}

func TestCommand_Build_Basic(t *testing.T) {
	cmd := NewCommand("docker compose")
	actual := cmd.Build()
	expected := "docker compose"
	if actual != expected {
		t.Fatalf("Expected %q but got %q", expected, actual)
	}
}

func TestCommand_WithProjectName(t *testing.T) {
	cmd := NewCommand("docker compose").
		WithProjectName("myproject")
	actual := cmd.Build()
	expected := "docker compose -p myproject"
	if actual != expected {
		t.Fatalf("Expected %q but got %q", expected, actual)
	}
}

func TestCommand_WithComposeFile(t *testing.T) {
	cmd := NewCommand("docker compose").
		WithComposeFile("docker-compose.yml")
	actual := cmd.Build()
	expected := "docker compose -f docker-compose.yml"
	if actual != expected {
		t.Fatalf("Expected %q but got %q", expected, actual)
	}
}

func TestCommand_WithMultipleComposeFiles(t *testing.T) {
	cmd := NewCommand("docker compose").
		WithComposeFile("docker-compose.yml").
		WithComposeFile("override.yml")
	actual := cmd.Build()
	expected := "docker compose -f docker-compose.yml -f override.yml"
	if actual != expected {
		t.Fatalf("Expected %q but got %q", expected, actual)
	}
}

func TestCommand_WithComposeFiles(t *testing.T) {
	cmd := NewCommand("docker compose").
		WithComposeFiles([]string{"a.yml", "b.yml", "c.yml"})
	actual := cmd.Build()
	expected := "docker compose -f a.yml -f b.yml -f c.yml"
	if actual != expected {
		t.Fatalf("Expected %q but got %q", expected, actual)
	}
}

func TestCommand_WithEnvFile(t *testing.T) {
	cmd := NewCommand("docker compose").
		WithEnvFile(".env")
	actual := cmd.Build()
	expected := "docker compose --env-file .env"
	if actual != expected {
		t.Fatalf("Expected %q but got %q", expected, actual)
	}
}

func TestCommand_WithContext(t *testing.T) {
	cmd := NewCommand("docker compose").
		WithContext("mycontext")
	actual := cmd.Build()
	expected := "docker compose --context mycontext"
	if actual != expected {
		t.Fatalf("Expected %q but got %q", expected, actual)
	}
}

func TestCommand_FullCommand(t *testing.T) {
	cmd := NewCommand("docker compose").
		WithContext("mycontext").
		WithProjectName("myproject").
		WithComposeFile("docker-compose.yml").
		WithComposeFile("override.yml").
		WithEnvFile(".env")
	actual := cmd.Build()
	expected := "docker compose --context mycontext -p myproject -f docker-compose.yml -f override.yml --env-file .env"
	if actual != expected {
		t.Fatalf("Expected %q but got %q", expected, actual)
	}
}

func TestCommand_HasProjectName(t *testing.T) {
	cmd1 := NewCommand("docker compose")
	if cmd1.HasProjectName() {
		t.Fatal("Expected HasProjectName to be false for command without project name")
	}

	cmd2 := NewCommand("docker compose").WithProjectName("test")
	if !cmd2.HasProjectName() {
		t.Fatal("Expected HasProjectName to be true for command with project name")
	}
}

func TestCommand_HasComposeFiles(t *testing.T) {
	cmd1 := NewCommand("docker compose")
	if cmd1.HasComposeFiles() {
		t.Fatal("Expected HasComposeFiles to be false for command without compose files")
	}

	cmd2 := NewCommand("docker compose").WithComposeFile("test.yml")
	if !cmd2.HasComposeFiles() {
		t.Fatal("Expected HasComposeFiles to be true for command with compose files")
	}
}

func TestCommand_BuildSubcommand(t *testing.T) {
	cmd := NewCommand("docker compose").
		WithProjectName("myproject")
	actual := cmd.BuildSubcommand("up", "-d")
	expected := "docker compose -p myproject up -d"
	if actual != expected {
		t.Fatalf("Expected %q but got %q", expected, actual)
	}
}

func TestCommand_BuildSubcommand_NoArgs(t *testing.T) {
	cmd := NewCommand("docker compose").
		WithProjectName("myproject")
	actual := cmd.BuildSubcommand()
	expected := "docker compose -p myproject"
	if actual != expected {
		t.Fatalf("Expected %q but got %q", expected, actual)
	}
}

func TestCommand_EmptyStringsIgnored(t *testing.T) {
	cmd := NewCommand("docker compose").
		WithProjectName("").
		WithComposeFile("").
		WithEnvFile("").
		WithContext("")
	actual := cmd.Build()
	expected := "docker compose"
	if actual != expected {
		t.Fatalf("Expected %q but got %q", expected, actual)
	}
}

func TestCommand_DockerComposeLegacy(t *testing.T) {
	cmd := NewCommand("docker-compose").
		WithProjectName("proj").
		WithComposeFile("docker-compose.yml")
	actual := cmd.Build()
	expected := "docker-compose -p proj -f docker-compose.yml"
	if actual != expected {
		t.Fatalf("Expected %q but got %q", expected, actual)
	}
}

func TestCommand_WithWorkingDir(t *testing.T) {
	cmd := NewCommand("docker compose").
		WithWorkingDir("/path/to/project")
	if cmd.WorkingDir != "/path/to/project" {
		t.Fatalf("Expected working dir %q but got %q", "/path/to/project", cmd.WorkingDir)
	}
	// Working dir should not be part of the command string
	actual := cmd.Build()
	expected := "docker compose"
	if actual != expected {
		t.Fatalf("Expected %q but got %q", expected, actual)
	}
}
