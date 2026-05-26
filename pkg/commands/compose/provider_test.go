package compose

import "testing"

func TestNewCommandProvider(t *testing.T) {
	provider := NewCommandProvider("docker compose", []string{"docker-compose.yml"}, "myproject")
	if provider.BaseCommand() != "docker compose" {
		t.Fatalf("Expected base command %q but got %q", "docker compose", provider.BaseCommand())
	}
	if !provider.HasGlobalProjectName() {
		t.Fatal("Expected HasGlobalProjectName to be true")
	}
	if !provider.HasGlobalComposeFiles() {
		t.Fatal("Expected HasGlobalComposeFiles to be true")
	}
}

func TestCommandProvider_NewCommand(t *testing.T) {
	provider := NewCommandProvider("docker compose", []string{"base.yml"}, "globalproj")
	cmd := provider.NewCommand()
	actual := cmd.Build()
	expected := "docker compose -p globalproj -f base.yml"
	if actual != expected {
		t.Fatalf("Expected %q but got %q", expected, actual)
	}
}

func TestCommandProvider_NewCommandForProject_Override(t *testing.T) {
	provider := NewCommandProvider("docker compose", []string{"base.yml"}, "globalproj")
	cmd := provider.NewCommandForProject("otherproj")
	actual := cmd.Build()
	expected := "docker compose -p otherproj -f base.yml"
	if actual != expected {
		t.Fatalf("Expected %q but got %q", expected, actual)
	}
}

func TestCommandProvider_NewCommandForProject_Empty(t *testing.T) {
	provider := NewCommandProvider("docker compose", []string{"base.yml"}, "globalproj")
	cmd := provider.NewCommandForProject("")
	actual := cmd.Build()
	expected := "docker compose -p globalproj -f base.yml"
	if actual != expected {
		t.Fatalf("Expected %q but got %q", expected, actual)
	}
}

func TestCommandProvider_NewCommandForService(t *testing.T) {
	provider := NewCommandProvider("docker compose", []string{"base.yml"}, "globalproj")
	cmd := provider.NewCommandForService("serviceproj")
	actual := cmd.Build()
	expected := "docker compose -p serviceproj -f base.yml"
	if actual != expected {
		t.Fatalf("Expected %q but got %q", expected, actual)
	}
}

func TestCommandProvider_NoGlobalConfig(t *testing.T) {
	provider := NewCommandProvider("docker compose", nil, "")
	cmd := provider.NewCommand()
	actual := cmd.Build()
	expected := "docker compose"
	if actual != expected {
		t.Fatalf("Expected %q but got %q", expected, actual)
	}
	if provider.HasGlobalProjectName() {
		t.Fatal("Expected HasGlobalProjectName to be false")
	}
	if provider.HasGlobalComposeFiles() {
		t.Fatal("Expected HasGlobalComposeFiles to be false")
	}
}

func TestCommandProvider_Getters(t *testing.T) {
	provider := NewCommandProvider("docker compose", []string{"a.yml", "b.yml"}, "proj")
	if provider.GetGlobalProjectName() != "proj" {
		t.Fatalf("Expected global project name %q but got %q", "proj", provider.GetGlobalProjectName())
	}
	files := provider.GetGlobalComposeFiles()
	if len(files) != 2 || files[0] != "a.yml" || files[1] != "b.yml" {
		t.Fatalf("Expected [a.yml b.yml] but got %v", files)
	}
}

func TestCommandProvider_UpdateBaseCommand(t *testing.T) {
	provider := NewCommandProvider("docker compose", nil, "")
	provider.UpdateBaseCommand("docker-compose")
	if provider.BaseCommand() != "docker-compose" {
		t.Fatalf("Expected base command %q but got %q", "docker-compose", provider.BaseCommand())
	}
	cmd := provider.NewCommand()
	actual := cmd.Build()
	expected := "docker-compose"
	if actual != expected {
		t.Fatalf("Expected %q but got %q", expected, actual)
	}
}

func TestCommandProvider_MultipleComposeFiles(t *testing.T) {
	provider := NewCommandProvider("docker compose", []string{"a.yml", "b.yml", "c.yml"}, "")
	cmd := provider.NewCommand()
	actual := cmd.Build()
	expected := "docker compose -f a.yml -f b.yml -f c.yml"
	if actual != expected {
		t.Fatalf("Expected %q but got %q", expected, actual)
	}
}
