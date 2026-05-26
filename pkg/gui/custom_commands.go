package gui

import (
	"github.com/fatih/color"
	"github.com/jesseduffield/lazydocker/pkg/commands"
	"github.com/jesseduffield/lazydocker/pkg/config"
	"github.com/jesseduffield/lazydocker/pkg/gui/types"
	"github.com/jesseduffield/lazydocker/pkg/utils"
	"github.com/samber/lo"
)

func (gui *Gui) createCommandMenu(customCommands []config.CustomCommand, buildCommandObject func() commands.CommandObject, title string, waitingStatus string) error {
	menuItems := lo.Map(customCommands, func(command config.CustomCommand, _ int) *types.MenuItem {
		initialDisplayCommand := utils.ApplyTemplate(command.Command, buildCommandObject())

		getLabelColumns := func() []string {
			displayCommand := utils.ApplyTemplate(command.Command, buildCommandObject())
			return []string{
				command.Name,
				utils.ColoredString(utils.WithShortSha(displayCommand), color.FgCyan),
			}
		}

		onPress := func() error {
			if command.InternalFunction != nil {
				return command.InternalFunction()
			}

			commandObject := buildCommandObject()

			if len(command.ServiceNames) > 0 && commandObject.Service != nil {
				matched := false
				for _, name := range command.ServiceNames {
					if name == commandObject.Service.Name {
						matched = true
						break
					}
				}
				if !matched {
					return gui.createErrorPanel(gui.Tr.CommandNotAvailableForThisService)
				}
			}

			resolvedCommand := utils.ApplyTemplate(command.Command, commandObject)

			if command.Shell {
				resolvedCommand = gui.OSCommand.NewCommandStringWithShell(resolvedCommand)
			}

			if command.Attach {
				return gui.runSubprocess(gui.OSCommand.ExecutableFromString(resolvedCommand))
			}

			return gui.WithWaitingStatus(waitingStatus, func() error {
				if err := gui.OSCommand.RunCommand(resolvedCommand); err != nil {
					return gui.createErrorPanel(err.Error())
				}
				return nil
			})
		}

		return &types.MenuItem{
			LabelColumns: []string{
				command.Name,
				utils.ColoredString(utils.WithShortSha(initialDisplayCommand), color.FgCyan),
			},
			GetLabelColumns: getLabelColumns,
			OnPress:        onPress,
		}
	})

	return gui.Menu(CreateMenuOptions{
		Title: title,
		Items: menuItems,
	})
}

func (gui *Gui) createCustomCommandMenu(customCommands []config.CustomCommand, buildCommandObject func() commands.CommandObject) error {
	return gui.createCommandMenu(customCommands, buildCommandObject, gui.Tr.CustomCommandTitle, gui.Tr.RunningCustomCommandStatus)
}

func (gui *Gui) createBulkCommandMenu(customCommands []config.CustomCommand, buildCommandObject func() commands.CommandObject) error {
	return gui.createCommandMenu(customCommands, buildCommandObject, gui.Tr.BulkCommandTitle, gui.Tr.RunningBulkCommandStatus)
}
