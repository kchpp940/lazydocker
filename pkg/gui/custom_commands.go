package gui

import (
	"fmt"

	"github.com/fatih/color"
	"github.com/jesseduffield/lazydocker/pkg/commands"
	"github.com/jesseduffield/lazydocker/pkg/config"
	"github.com/jesseduffield/lazydocker/pkg/gui/types"
	"github.com/jesseduffield/lazydocker/pkg/utils"
	"github.com/samber/lo"
)

type CommandExecutionContext struct {
	CustomCommand config.CustomCommand

	CommandObject commands.CommandObject

	ResolvedCommand string

	DisplayCommand string

	IsInternalFunction bool

	NeedsShell bool

	NeedsAttach bool

	ProjectIdentity string

	SelectedItems []commands.CommandObject

	IsServiceRestricted bool

	MatchesCurrentService bool

	IsBulkCommand bool

	TargetCount int
}

func (ctx *CommandExecutionContext) IsAvailable() bool {
	if ctx.IsServiceRestricted && !ctx.MatchesCurrentService {
		return false
	}
	if ctx.IsInternalFunction {
		return true
	}
	return ctx.ResolvedCommand != ""
}

func (gui *Gui) BuildCommandExecutionContext(command config.CustomCommand, commandObject commands.CommandObject) *CommandExecutionContext {
	ctx := &CommandExecutionContext{
		CustomCommand: command,
		CommandObject: commandObject,
	}

	if command.InternalFunction != nil {
		ctx.IsInternalFunction = true
	} else {
		ctx.ResolvedCommand = utils.ApplyTemplate(command.Command, commandObject)
		ctx.DisplayCommand = utils.ColoredString(utils.WithShortSha(ctx.ResolvedCommand), color.FgCyan)
		ctx.NeedsShell = command.Shell
		ctx.NeedsAttach = command.Attach
	}

	ctx.ProjectIdentity = gui.resolveProjectIdentity(commandObject)
	gui.checkServiceRestriction(ctx, command, commandObject)

	return ctx
}

func (gui *Gui) checkServiceRestriction(ctx *CommandExecutionContext, command config.CustomCommand, commandObject commands.CommandObject) {
	if len(command.ServiceNames) == 0 {
		ctx.IsServiceRestricted = false
		ctx.MatchesCurrentService = true
		return
	}

	ctx.IsServiceRestricted = true
	ctx.MatchesCurrentService = false

	serviceName := ""
	if commandObject.Service != nil {
		serviceName = commandObject.Service.Name
	} else if commandObject.Container != nil {
		serviceName = commandObject.Container.ServiceName
	}

	for _, name := range command.ServiceNames {
		if name == serviceName {
			ctx.MatchesCurrentService = true
			break
		}
	}
}

func (gui *Gui) resolveProjectIdentity(commandObject commands.CommandObject) string {
	if commandObject.Project != nil {
		return commandObject.Project.Name
	}
	if commandObject.Service != nil {
		return commandObject.Service.ProjectName
	}
	if commandObject.Container != nil {
		return commandObject.Container.ProjectName
	}
	return ""
}

func (gui *Gui) BuildCommandExecutionContexts(customCommands []config.CustomCommand, commandObject commands.CommandObject) []*CommandExecutionContext {
	return lo.Map(customCommands, func(command config.CustomCommand, _ int) *CommandExecutionContext {
		return gui.BuildCommandExecutionContext(command, commandObject)
	})
}

func (gui *Gui) BuildCommandExecutionContextsForMultipleItems(customCommands []config.CustomCommand, commandObjects []commands.CommandObject) []*CommandExecutionContext {
	contexts := make([]*CommandExecutionContext, 0, len(customCommands)*len(commandObjects))
	for _, commandObject := range commandObjects {
		for _, command := range customCommands {
			ctx := gui.BuildCommandExecutionContext(command, commandObject)
			ctx.SelectedItems = commandObjects
			contexts = append(contexts, ctx)
		}
	}
	return contexts
}

func (gui *Gui) BuildBulkCommandContexts(customCommands []config.CustomCommand, commandObjects []commands.CommandObject) []*CommandExecutionContext {
	contexts := make([]*CommandExecutionContext, 0, len(customCommands))

	for _, command := range customCommands {
		var ctx *CommandExecutionContext
		if command.InternalFunction != nil {
			ctx = gui.BuildCommandExecutionContext(command, commands.CommandObject{})
		} else {
			if len(commandObjects) > 0 {
				ctx = gui.BuildCommandExecutionContext(command, commandObjects[0])
			} else {
				ctx = gui.BuildCommandExecutionContext(command, commands.CommandObject{})
			}
		}
		ctx.IsBulkCommand = true
		ctx.TargetCount = len(commandObjects)
		ctx.SelectedItems = commandObjects
		contexts = append(contexts, ctx)
	}

	return contexts
}

func (gui *Gui) ExecuteBulkCommandContexts(contexts []*CommandExecutionContext, waitingStatus string) error {
	return gui.WithWaitingStatus(waitingStatus, func() error {
		for _, ctx := range contexts {
			if !ctx.IsAvailable() {
				continue
			}
			resolvedCommand := ctx.ResolvedCommand
			if ctx.NeedsShell {
				resolvedCommand = gui.OSCommand.NewCommandStringWithShell(resolvedCommand)
			}
			if err := gui.OSCommand.RunCommand(resolvedCommand); err != nil {
				gui.Log.Error(err)
			}
		}
		return nil
	})
}

func (gui *Gui) ExecuteCommandContext(ctx *CommandExecutionContext, waitingStatus string) error {
	if ctx.IsInternalFunction {
		return ctx.CustomCommand.InternalFunction()
	}

	if ctx.IsBulkCommand && len(ctx.SelectedItems) > 0 {
		return gui.executeBulkExternalCommand(ctx, waitingStatus)
	}

	return gui.executeSingleCommand(ctx, waitingStatus)
}

func (gui *Gui) executeSingleCommand(ctx *CommandExecutionContext, waitingStatus string) error {
	resolvedCommand := ctx.ResolvedCommand

	if ctx.NeedsShell {
		resolvedCommand = gui.OSCommand.NewCommandStringWithShell(resolvedCommand)
	}

	if ctx.NeedsAttach {
		return gui.runSubprocess(gui.OSCommand.ExecutableFromString(resolvedCommand))
	}

	return gui.WithWaitingStatus(waitingStatus, func() error {
		if err := gui.OSCommand.RunCommand(resolvedCommand); err != nil {
			return gui.createErrorPanel(err.Error())
		}
		return nil
	})
}

func (gui *Gui) executeBulkExternalCommand(ctx *CommandExecutionContext, waitingStatus string) error {
	return gui.WithWaitingStatus(waitingStatus, func() error {
		for _, commandObject := range ctx.SelectedItems {
			resolvedCommand := utils.ApplyTemplate(ctx.CustomCommand.Command, commandObject)
			if ctx.NeedsShell {
				resolvedCommand = gui.OSCommand.NewCommandStringWithShell(resolvedCommand)
			}
			if err := gui.OSCommand.RunCommand(resolvedCommand); err != nil {
				gui.Log.Error(err)
			}
		}
		return nil
	})
}

func (gui *Gui) createCommandMenuFromContexts(contexts []*CommandExecutionContext, title string, waitingStatus string) error {
	availableContexts := lo.Filter(contexts, func(ctx *CommandExecutionContext, _ int) bool {
		return ctx.IsAvailable()
	})

	menuItems := lo.Map(availableContexts, func(ctx *CommandExecutionContext, _ int) *types.MenuItem {
		displayLabel := ctx.DisplayCommand
		if ctx.IsBulkCommand && ctx.TargetCount > 0 {
			displayLabel = utils.ColoredString(
				fmt.Sprintf("[%d targets] %s", ctx.TargetCount, utils.WithShortSha(ctx.ResolvedCommand)),
				color.FgCyan,
			)
		}

		return &types.MenuItem{
			LabelColumns: []string{
				ctx.CustomCommand.Name,
				displayLabel,
			},
			OnPress: func() error {
				return gui.ExecuteCommandContext(ctx, waitingStatus)
			},
		}
	})

	return gui.Menu(CreateMenuOptions{
		Title: title,
		Items: menuItems,
	})
}

func (gui *Gui) createCommandMenu(customCommands []config.CustomCommand, commandObject commands.CommandObject, title string, waitingStatus string) error {
	contexts := gui.BuildCommandExecutionContexts(customCommands, commandObject)
	return gui.createCommandMenuFromContexts(contexts, title, waitingStatus)
}

func (gui *Gui) createCustomCommandMenu(customCommands []config.CustomCommand, commandObject commands.CommandObject) error {
	return gui.createCommandMenu(customCommands, commandObject, gui.Tr.CustomCommandTitle, gui.Tr.RunningCustomCommandStatus)
}

func (gui *Gui) createBulkCommandMenu(customCommands []config.CustomCommand, commandObject commands.CommandObject) error {
	return gui.createCommandMenu(customCommands, commandObject, gui.Tr.BulkCommandTitle, gui.Tr.RunningBulkCommandStatus)
}
