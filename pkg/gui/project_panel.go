package gui

import (
	"bytes"
	"context"
	"strings"

	"github.com/fatih/color"
	"github.com/jesseduffield/gocui"
	"github.com/jesseduffield/lazydocker/pkg/commands"
	"github.com/jesseduffield/lazydocker/pkg/gui/panels"
	"github.com/jesseduffield/lazydocker/pkg/gui/presentation"
	"github.com/jesseduffield/lazydocker/pkg/gui/types"
	"github.com/jesseduffield/lazydocker/pkg/tasks"
	"github.com/jesseduffield/lazydocker/pkg/utils"
	"github.com/jesseduffield/yaml"
	"github.com/samber/lo"
)

func (gui *Gui) getProjectPanel() *panels.SideListPanel[*commands.Project] {
	return panels.NewSideListPanel(
		gui.intoInterface(),
		gui.Views.Project,
		panels.ResourcePanelConfig[*commands.Project]{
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
						Key:    "credits",
						Title:  gui.Tr.CreditsTitle,
						Render: gui.renderCredits,
					},
				}
			},
			GetItemContextCacheKey: func(project *commands.Project) string {
				return "projects-" + project.Name
			},
			DownMenuItems: func(project *commands.Project) []*types.MenuItem {
				downCommand := utils.ApplyTemplate(
					gui.Config.UserConfig.CommandTemplates.Down,
					gui.DockerCommand.NewCommandObject(commands.CommandObject{Project: project}),
				)

				downWithVolumesCommand := utils.ApplyTemplate(
					gui.Config.UserConfig.CommandTemplates.DownWithVolumes,
					gui.DockerCommand.NewCommandObject(commands.CommandObject{Project: project}),
				)

				options := []*commandOption{
					{
						description: gui.Tr.Down,
						command:     downCommand,
						onPress: func() error {
							return gui.WithWaitingStatus(gui.Tr.DowningStatus, func() error {
								if err := gui.OSCommand.RunCommand(downCommand); err != nil {
									return gui.createErrorPanel(err.Error())
								}
								return nil
							})
						},
					},
					{
						description: gui.Tr.DownWithVolumes,
						command:     downWithVolumesCommand,
						onPress: func() error {
							return gui.WithWaitingStatus(gui.Tr.DowningStatus, func() error {
								if err := gui.OSCommand.RunCommand(downWithVolumesCommand); err != nil {
									return gui.createErrorPanel(err.Error())
								}
								return nil
							})
						},
					},
				}

				return lo.Map(options, func(option *commandOption, _ int) *types.MenuItem {
					return &types.MenuItem{
						LabelColumns: option.getDisplayStrings(),
						OnPress:      option.onPress,
					}
				})
			},
		},
	)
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
	return gui.NewMainViewTask(MainViewTaskOpts{
		TaskType:   MainViewTaskTypeOnce,
		Autoscroll: false,
		Wrap:       gui.Config.UserConfig.Gui.WrapMainPanel,
		ClearView:  true,
		RenderFunc: func(ctx context.Context) (string, error) {
			return gui.creditsStr(), nil
		},
	})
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
	return gui.NewMainViewTask(MainViewTaskOpts{
		TaskType:   MainViewTaskTypeStream,
		Autoscroll: true,
		Wrap:       gui.Config.UserConfig.Gui.WrapMainPanel,
		ClearView:  true,
		StreamConfig: &MainViewStreamConfig{
			StreamFunc: func(ctx context.Context, notifyStopped chan struct{}) error {
				cmd := gui.OSCommand.RunCustomCommand(
					utils.ApplyTemplate(
						gui.Config.UserConfig.CommandTemplates.AllLogs,
						gui.DockerCommand.NewCommandObject(commands.CommandObject{Project: project}),
					),
				)

				cmd.Stdout = gui.Views.Main
				cmd.Stderr = gui.Views.Main

				gui.OSCommand.PrepareForChildren(cmd)
				if err := cmd.Start(); err != nil {
					return err
				}

				go func() {
					<-ctx.Done()
					if err := gui.OSCommand.Kill(cmd); err != nil {
						gui.Log.Error(err)
					}
				}()

				return cmd.Wait()
			},
		},
	})
}

func (gui *Gui) renderDockerComposeConfig(project *commands.Project) tasks.TaskFunc {
	if !gui.DockerCommand.InDockerComposeProject {
		return gui.NewMainViewTask(MainViewTaskOpts{
			TaskType:   MainViewTaskTypeOnce,
			Autoscroll: false,
			Wrap:       gui.Config.UserConfig.Gui.WrapMainPanel,
			ClearView:  true,
			RenderFunc: func(ctx context.Context) (string, error) {
				return "Compose config is only available when launched from a docker-compose project directory", nil
			},
		})
	}
	if project != nil && project.Name != gui.DockerCommand.LocalProjectName && gui.DockerCommand.LocalProjectName != "" {
		return gui.NewMainViewTask(MainViewTaskOpts{
			TaskType:   MainViewTaskTypeOnce,
			Autoscroll: false,
			Wrap:       gui.Config.UserConfig.Gui.WrapMainPanel,
			ClearView:  true,
			RenderFunc: func(ctx context.Context) (string, error) {
				return "Compose config is not available for non-local projects", nil
			},
		})
	}
	return gui.NewMainViewTask(MainViewTaskOpts{
		TaskType:   MainViewTaskTypeOnce,
		Autoscroll: false,
		Wrap:       gui.Config.UserConfig.Gui.WrapMainPanel,
		ClearView:  true,
		RenderFunc: func(ctx context.Context) (string, error) {
			return utils.ColoredYamlString(gui.DockerCommand.DockerComposeConfigForProject(project)), nil
		},
	})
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
