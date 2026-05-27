package gui

import (
	"bytes"
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/fatih/color"
	"github.com/jesseduffield/gocui"
	"github.com/jesseduffield/lazydocker/pkg/commands"
	"github.com/jesseduffield/lazydocker/pkg/config"
	"github.com/jesseduffield/lazydocker/pkg/gui/panels"
	"github.com/jesseduffield/lazydocker/pkg/gui/presentation"
	"github.com/jesseduffield/lazydocker/pkg/gui/types"
	"github.com/jesseduffield/lazydocker/pkg/tasks"
	"github.com/jesseduffield/lazydocker/pkg/utils"
	"github.com/jesseduffield/yaml"
	"github.com/samber/lo"
)

func (gui *Gui) getProjectPanel() *panels.SideListPanel[*commands.Project] {
	return &panels.SideListPanel[*commands.Project]{
		ContextState: &panels.ContextState[*commands.Project]{
			GetMainTabs: func() []panels.MainTab[*commands.Project] {
				return []panels.MainTab[*commands.Project]{
					{
						Key:    "logs",
						Title:  gui.Tr.LogsTitle,
						Render: gui.renderAllLogs,
					},
					{
						Key:    "config",
						Title:  gui.Tr.DockerComposeConfigTitle,
						Render: gui.renderDockerComposeConfig,
					},
					{
						Key:    "profiles",
						Title:  gui.Tr.ProfilesTitle,
						Render: gui.renderProfiles,
					},
					{
						Key:    "credits",
						Title:  gui.Tr.CreditsTitle,
						Render: gui.renderCredits,
					},
				}
			},
			GetItemContextCacheKey: func(project *commands.Project) string {
				return "projects-" + project.Name
			},
		},

		ListPanel: panels.ListPanel[*commands.Project]{
			List: panels.NewFilteredList[*commands.Project](),
			View: gui.Views.Project,
		},
		NoItemsMessage: "",
		Gui:            gui.intoInterface(),

		Sort: func(a *commands.Project, b *commands.Project) bool {
			return a.Name < b.Name
		},
		GetTableCells: presentation.GetProjectDisplayStrings,
		OnSelect: func(project *commands.Project) error {
			// When a different project is selected, re-filter services and
			// containers to show only those belonging to the selected project.
			return gui.renderContainersAndServices()
		},
		Hide: func() bool {
			return !gui.DockerCommand.IsProjectScoped()
		},
	}
}

func (gui *Gui) refreshProject() error {
	projects := gui.getDiscoveredProjects()

	// Preserve the current selection across refreshes. On the first refresh,
	// select the project specified via -p flag, or fall back to the local project.
	selectedName := gui.getSelectedProjectName()
	if selectedName == "" {
		if gui.Config.ProjectName != "" {
			selectedName = gui.Config.ProjectName
		} else {
			selectedName = gui.DockerCommand.LocalProjectName
		}
	}

	gui.Panels.Projects.SetItems(projects)

	if selectedName != "" {
		for i, p := range gui.Panels.Projects.List.GetItems() {
			if p.Name == selectedName {
				gui.Panels.Projects.SetSelectedLineIdx(i)
				gui.Panels.Projects.Refocus()
				break
			}
		}
	}

	return gui.Panels.Projects.RerenderList()
}

// getDiscoveredProjects returns all docker compose projects by examining container labels.
// The local project (from docker-compose.yml in the current directory, or from -p) is
// included even when it has no running containers, so the user always sees the project
// they explicitly scoped to.
func (gui *Gui) getDiscoveredProjects() []*commands.Project {
	containers := gui.Panels.Containers.List.GetAllItems()
	projectNames := gui.DockerCommand.GetProjectNames(containers)

	// If we're scoped to a project but it has no running containers, still
	// include it. We don't fall back to the directory name here to avoid
	// briefly flashing the wrong project name on startup.
	localName := gui.DockerCommand.LocalProjectName

	if gui.DockerCommand.IsProjectScoped() && localName != "" {
		found := false
		for _, name := range projectNames {
			if name == localName {
				found = true
				break
			}
		}
		if !found {
			projectNames = append([]string{localName}, projectNames...)
		}
	}

	projects := make([]*commands.Project, len(projectNames))
	for i, name := range projectNames {
		projects[i] = &commands.Project{Name: name}
	}

	return projects
}

// getSelectedProjectName returns the name of the currently selected project,
// or empty string if none is selected.
func (gui *Gui) getSelectedProjectName() string {
	project, err := gui.Panels.Projects.GetSelectedItem()
	if err != nil {
		return ""
	}
	return project.Name
}

func (gui *Gui) renderCredits(_project *commands.Project) tasks.TaskFunc {
	return gui.NewSimpleRenderStringTask(func() string { return gui.creditsStr() })
}

func (gui *Gui) creditsStr() string {
	var configBuf bytes.Buffer
	_ = yaml.NewEncoder(&configBuf, yaml.IncludeOmitted).Encode(gui.Config.UserConfig)

	return strings.Join(
		[]string{
			lazydockerTitle(),
			"Copyright (c) 2019 Jesse Duffield",
			"Keybindings: https://github.com/jesseduffield/lazydocker/blob/master/docs/keybindings",
			"Config Options: https://github.com/jesseduffield/lazydocker/blob/master/docs/Config.md",
			"Raise an Issue: https://github.com/jesseduffield/lazydocker/issues",
			utils.ColoredString("Buy Jesse a coffee: https://github.com/sponsors/jesseduffield", color.FgMagenta), // caffeine ain't free
			"Here's your lazydocker config when merged in with the defaults (you can open your config by pressing 'o'):",
			utils.ColoredYamlString(configBuf.String()),
		}, "\n\n")
}

func (gui *Gui) renderAllLogs(project *commands.Project) tasks.TaskFunc {
	return gui.NewTask(TaskOpts{
		Autoscroll: true,
		Wrap:       gui.Config.UserConfig.Gui.WrapMainPanel,
		Func: func(ctx context.Context) {
			gui.clearMainView()

			cmd := gui.OSCommand.RunCustomCommand(
				utils.ApplyTemplate(
					gui.Config.UserConfig.CommandTemplates.AllLogs,
					gui.DockerCommand.NewCommandObject(commands.CommandObject{Project: project}),
				),
			)

			cmd.Stdout = gui.Views.Main
			cmd.Stderr = gui.Views.Main

			gui.OSCommand.PrepareForChildren(cmd)
			_ = cmd.Start()

			go func() {
				<-ctx.Done()
				if err := gui.OSCommand.Kill(cmd); err != nil {
					gui.Log.Error(err)
				}
			}()

			_ = cmd.Wait()
		},
	})
}

func (gui *Gui) renderDockerComposeConfig(project *commands.Project) tasks.TaskFunc {
	if !gui.DockerCommand.InDockerComposeProject && gui.DockerCommand.ActiveProfile == nil {
		return gui.NewSimpleRenderStringTask(func() string {
			return "Compose config is only available when launched from a docker-compose project directory or with an active profile"
		})
	}
	if project != nil && project.Name != gui.DockerCommand.LocalProjectName && gui.DockerCommand.LocalProjectName != "" {
		return gui.NewSimpleRenderStringTask(func() string {
			return "Compose config is not available for non-local projects"
		})
	}
	return gui.NewSimpleRenderStringTask(func() string {
		return utils.ColoredYamlString(gui.DockerCommand.DockerComposeConfigForProject(project))
	})
}

// renderProfiles renders the profiles management view in the main panel.
func (gui *Gui) renderProfiles(_project *commands.Project) tasks.TaskFunc {
	return gui.NewSimpleRenderStringTask(func() string {
		return gui.profilesStr()
	})
}

// profilesStr builds the display string for the profiles management view.
func (gui *Gui) profilesStr() string {
	var sb strings.Builder

	activeProfileName := gui.Config.GetActiveProfileName()
	profiles := gui.Config.GetComposeProfiles()

	sb.WriteString(utils.ColoredString(gui.Tr.ProfilesTitle+":", color.FgCyan))
	sb.WriteString("\n\n")

	if activeProfileName != "" {
		sb.WriteString(utils.ColoredString(gui.Tr.ActiveProfile+": ", color.FgGreen))
		sb.WriteString(utils.ColoredString(activeProfileName, color.FgBlue))
		sb.WriteString("\n\n")
	} else {
		sb.WriteString(utils.ColoredString(gui.Tr.NoActiveProfile, color.FgYellow))
		sb.WriteString("\n\n")
	}

	if len(profiles) == 0 {
		sb.WriteString(gui.Tr.NoProfilesSaved)
		sb.WriteString("\n\n")
	} else {
		sb.WriteString(utils.ColoredString(gui.Tr.SavedProfiles+":\n", color.FgCyan))
		sb.WriteString("\n")

		names := lo.Keys(profiles)
		sort.Strings(names)

		for _, name := range names {
			profile := profiles[name]
			activeMark := "  "
			if name == activeProfileName {
				activeMark = utils.ColoredString("* ", color.FgGreen)
			}
			sb.WriteString(fmt.Sprintf("%s%s\n", activeMark, utils.ColoredString(name, color.FgBlue)))
			if profile.ProjectName != "" {
				pLabel := utils.ColoredString("  -p:", color.FgYellow)
				sb.WriteString(fmt.Sprintf("   %s %s\n", pLabel, profile.ProjectName))
			}
			if len(profile.ComposeFiles) > 0 {
				fLabel := utils.ColoredString("  -f:", color.FgYellow)
				files := strings.Join(profile.ComposeFiles, ", ")
				sb.WriteString(fmt.Sprintf("   %s %s\n", fLabel, files))
			}
			if len(profile.EnvFiles) > 0 {
				efLabel := utils.ColoredString("  --env-file:", color.FgYellow)
				envFiles := strings.Join(profile.EnvFiles, ", ")
				sb.WriteString(fmt.Sprintf("   %s %s\n", efLabel, envFiles))
			}
			if profile.WorkingDir != "" {
				dLabel := utils.ColoredString("  dir:", color.FgYellow)
				sb.WriteString(fmt.Sprintf("   %s %s\n", dLabel, profile.WorkingDir))
			}
			sb.WriteString("\n")
		}
	}

	sb.WriteString(utils.ColoredString(gui.Tr.ProfileKeybindings+":\n", color.FgCyan))
	sb.WriteString(fmt.Sprintf("  %s - %s\n", utils.ColoredString("P", color.FgYellow), gui.Tr.SwitchProfile))
	sb.WriteString(fmt.Sprintf("  %s - %s\n", utils.ColoredString("N", color.FgYellow), gui.Tr.CreateProfile))
	sb.WriteString(fmt.Sprintf("  %s - %s\n", utils.ColoredString("D", color.FgYellow), gui.Tr.DeleteProfile))

	return sb.String()
}

func (gui *Gui) handleOpenConfig(g *gocui.Gui, v *gocui.View) error {
	return gui.openFile(gui.Config.ConfigFilename())
}

func (gui *Gui) handleEditConfig(g *gocui.Gui, v *gocui.View) error {
	return gui.editFile(gui.Config.ConfigFilename())
}

func lazydockerTitle() string {
	return `
   _                     _            _
  | |                   | |          | |
  | | __ _ _____   _  __| | ___   ___| | _____ _ __
  | |/ _` + "`" + ` |_  / | | |/ _` + "`" + ` |/ _ \ / __| |/ / _ \ '__|
  | | (_| |/ /| |_| | (_| | (_) | (__|   <  __/ |
  |_|\__,_/___|\__, |\__,_|\___/ \___|_|\_\___|_|
                __/ |
               |___/
`
}

// handleViewAllLogs switches to a subprocess viewing all the logs from docker-compose
func (gui *Gui) handleViewAllLogs(g *gocui.Gui, v *gocui.View) error {
	project, _ := gui.Panels.Projects.GetSelectedItem()
	c, err := gui.DockerCommand.ViewAllLogs(project)
	if err != nil {
		return gui.createErrorPanel(err.Error())
	}

	return gui.runSubprocess(c)
}

// handleSwitchProfile shows a menu to switch between saved profiles.
func (gui *Gui) handleSwitchProfile(g *gocui.Gui, v *gocui.View) error {
	profiles := gui.Config.GetComposeProfiles()
	if len(profiles) == 0 {
		return gui.createErrorPanel(gui.Tr.NoProfilesSaved)
	}

	names := lo.Keys(profiles)
	sort.Strings(names)

	activeName := gui.Config.GetActiveProfileName()

	menuItems := lo.Map(names, func(name string, _ int) *types.MenuItem {
		profile := profiles[name]
		label := name
		if name == activeName {
			label = utils.ColoredString(name+" ("+gui.Tr.CurrentlyActive+")", color.FgGreen)
		}

		return &types.MenuItem{
			LabelColumns: []string{label, gui.profileSummary(profile)},
			OnPress: func() error {
				return gui.switchToProfile(name)
			},
		}
	})

	// Add "Clear active profile" option if a profile is currently active
	if activeName != "" {
		menuItems = append([]*types.MenuItem{
			{
				LabelColumns: []string{gui.Tr.ClearActiveProfile, ""},
				OnPress: func() error {
					return gui.switchToProfile("")
				},
			},
		}, menuItems...)
	}

	return gui.Menu(CreateMenuOptions{
		Title: gui.Tr.SwitchProfileTitle,
		Items: menuItems,
	})
}

// switchToProfile switches to the profile with the given name and refreshes the UI.
func (gui *Gui) switchToProfile(name string) error {
	if err := gui.DockerCommand.SwitchProfile(name); err != nil {
		return gui.createErrorPanel(err.Error())
	}

	return gui.refreshAll()
}

// handleCreateProfile prompts the user to create a new compose profile from the
// current settings.
func (gui *Gui) handleCreateProfile(g *gocui.Gui, v *gocui.View) error {
	return gui.createPromptPanel(gui.Tr.CreateProfileTitle, func(g *gocui.Gui, v *gocui.View) error {
		name := gui.trimmedContent(v)
		if name == "" {
			return nil
		}

		// Use current project name as the profile project name
		projectName := gui.DockerCommand.LocalProjectName

		profile := &config.ComposeProfile{
			Name:        name,
			ProjectName: projectName,
		}

		// If there's an active profile, inherit its compose files and env files
		if gui.DockerCommand.ActiveProfile != nil {
			profile.ComposeFiles = gui.DockerCommand.ActiveProfile.ComposeFiles
			profile.EnvFiles = gui.DockerCommand.ActiveProfile.EnvFiles
			profile.WorkingDir = gui.DockerCommand.ActiveProfile.WorkingDir
		}

		if err := gui.Config.SaveComposeProfile(profile); err != nil {
			return gui.createErrorPanel(err.Error())
		}

		// Automatically switch to the newly created profile
		if err := gui.DockerCommand.SwitchProfile(name); err != nil {
			return gui.createErrorPanel(err.Error())
		}

		return gui.refreshAll()
	})
}

// handleDeleteProfile shows a menu to delete a saved profile.
func (gui *Gui) handleDeleteProfile(g *gocui.Gui, v *gocui.View) error {
	profiles := gui.Config.GetComposeProfiles()
	if len(profiles) == 0 {
		return gui.createErrorPanel(gui.Tr.NoProfilesSaved)
	}

	names := lo.Keys(profiles)
	sort.Strings(names)

	menuItems := lo.Map(names, func(name string, _ int) *types.MenuItem {
		return &types.MenuItem{
			LabelColumns: []string{name, gui.profileSummary(profiles[name])},
			OnPress: func() error {
				return gui.createConfirmationPanel(gui.Tr.Confirm,
					fmt.Sprintf(gui.Tr.ConfirmDeleteProfile, name),
					func(g *gocui.Gui, v *gocui.View) error {
						if err := gui.DockerCommand.DeleteProfile(name); err != nil {
							return gui.createErrorPanel(err.Error())
						}
						return gui.refreshAll()
					}, nil)
			},
		}
	})

	return gui.Menu(CreateMenuOptions{
		Title: gui.Tr.DeleteProfileTitle,
		Items: menuItems,
	})
}

// profileSummary returns a short summary string for a profile.
func (gui *Gui) profileSummary(profile *config.ComposeProfile) string {
	var parts []string
	if profile.ProjectName != "" {
		parts = append(parts, "-p "+profile.ProjectName)
	}
	if len(profile.ComposeFiles) > 0 {
		parts = append(parts, "-f "+strings.Join(profile.ComposeFiles, " -f "))
	}
	if len(profile.EnvFiles) > 0 {
		parts = append(parts, "--env-file "+strings.Join(profile.EnvFiles, " --env-file "))
	}
	if profile.WorkingDir != "" {
		parts = append(parts, "dir: "+profile.WorkingDir)
	}
	return strings.Join(parts, " ")
}

// refreshAll refreshes all panels.
func (gui *Gui) refreshAll() error {
	if err := gui.refreshContainersAndServices(); err != nil {
		return err
	}
	if err := gui.refreshProject(); err != nil {
		return err
	}
	return nil
}
