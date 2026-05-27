package gui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/docker/docker/api/types/image"
	"github.com/fatih/color"
	"github.com/jesseduffield/gocui"
	"github.com/jesseduffield/lazydocker/pkg/commands"
	"github.com/jesseduffield/lazydocker/pkg/config"
	"github.com/jesseduffield/lazydocker/pkg/gui/panels"
	"github.com/jesseduffield/lazydocker/pkg/gui/presentation"
	"github.com/jesseduffield/lazydocker/pkg/gui/types"
	"github.com/jesseduffield/lazydocker/pkg/tasks"
	"github.com/jesseduffield/lazydocker/pkg/utils"
	"github.com/samber/lo"
)

func (gui *Gui) getImagesPanel() *panels.SideListPanel[*commands.Image] {
	noneLabel := "<none>"

	return panels.NewSideListPanel(
		gui.intoInterface(),
		gui.Views.Images,
		panels.ResourcePanelConfig[*commands.Image]{
			NoItemsMessage: gui.Tr.NoImages,
			Sort: func(a *commands.Image, b *commands.Image) bool {
				if a.Name == noneLabel && b.Name != noneLabel {
					return false
				}

				if a.Name != noneLabel && b.Name == noneLabel {
					return true
				}

				if a.Name != b.Name {
					return a.Name < b.Name
				}

				if a.Tag != b.Tag {
					return a.Tag < b.Tag
				}

				return a.ID < b.ID
			},
			GetTableCells: presentation.GetImageDisplayStrings,
			GetMainTabs: func() []panels.MainTab[*commands.Image] {
				return []panels.MainTab[*commands.Image]{
					{
						Key:    "config",
						Title:  gui.Tr.ConfigTitle,
						Render: gui.renderImageConfigTask,
					},
				}
			},
			GetItemContextCacheKey: func(image *commands.Image) string {
				return "images-" + image.ID
			},
			Keybindings: []panels.PanelKeybinding{
				{
					Key:         'c',
					Modifier:    gocui.ModNone,
					Handler:     gui.handleImagesCustomCommand,
					Description: gui.Tr.RunCustomCommand,
				},
				{
					Key:         'd',
					Modifier:    gocui.ModNone,
					Handler:     gui.handleImagesRemoveMenu,
					Description: gui.Tr.RemoveImage,
				},
				{
					Key:         'b',
					Modifier:    gocui.ModNone,
					Handler:     gui.handleImagesBulkCommand,
					Description: gui.Tr.ViewBulkCommands,
				},
			},
			RemoveMenuItems: func(img *commands.Image) []*types.MenuItem {
				type removeImageOption struct {
					description   string
					command       string
					configOptions image.RemoveOptions
				}

				shortSha := img.ID[7:17]

				options := []*removeImageOption{
					{
						description:   gui.Tr.Remove,
						command:       "docker image rm " + shortSha,
						configOptions: image.RemoveOptions{PruneChildren: true, Force: false},
					},
					{
						description:   gui.Tr.RemoveWithoutPrune,
						command:       "docker image rm --no-prune " + shortSha,
						configOptions: image.RemoveOptions{PruneChildren: false, Force: false},
					},
					{
						description:   gui.Tr.RemoveWithForce,
						command:       "docker image rm --force " + shortSha,
						configOptions: image.RemoveOptions{PruneChildren: true, Force: true},
					},
					{
						description:   gui.Tr.RemoveWithoutPruneWithForce,
						command:       "docker image rm --no-prune --force " + shortSha,
						configOptions: image.RemoveOptions{PruneChildren: false, Force: true},
					},
				}

				return lo.Map(options, func(option *removeImageOption, _ int) *types.MenuItem {
					return &types.MenuItem{
						LabelColumns: []string{
							option.description,
							color.New(color.FgRed).Sprint(option.command),
						},
						OnPress: func() error {
							if err := img.Remove(option.configOptions); err != nil {
								return gui.createErrorPanel(err.Error())
							}

							return nil
						},
					}
				})
			},
			GetCustomCommandContext: func(img *commands.Image) (commands.CommandObject, []config.CustomCommand) {
				return gui.DockerCommand.NewCommandObject(commands.CommandObject{
						Image: img,
					}),
					gui.Config.UserConfig.CustomCommands.Images
			},
			GetBulkCommandContext: func() (commands.CommandObject, []config.CustomCommand) {
				baseBulkCommands := []config.CustomCommand{
					{
						Name:             gui.Tr.PruneImages,
						InternalFunction: gui.handlePruneImages,
					},
				}
				return gui.DockerCommand.NewCommandObject(commands.CommandObject{}),
					append(baseBulkCommands, gui.Config.UserConfig.BulkCommands.Images...)
			},
		},
	)
}

func (gui *Gui) renderImageConfigTask(image *commands.Image) tasks.TaskFunc {
	return gui.NewMainViewTask(MainViewTaskOpts{
		TaskType:   MainViewTaskTypeOnce,
		Autoscroll: false,
		Wrap:       false,
		ClearView:  true,
		RenderFunc: func(ctx context.Context) (string, error) {
			return gui.imageConfigStr(image), nil
		},
	})
}

func (gui *Gui) imageConfigStr(image *commands.Image) string {
	padding := 10
	output := ""
	output += utils.WithPadding("Name: ", padding) + image.Name + "\n"
	output += utils.WithPadding("ID: ", padding) + image.Image.ID + "\n"
	output += utils.WithPadding("Tags: ", padding) + utils.ColoredString(strings.Join(image.Image.RepoTags, ", "), color.FgGreen) + "\n"
	output += utils.WithPadding("Size: ", padding) + utils.FormatDecimalBytes(int(image.Image.Size)) + "\n"
	output += utils.WithPadding("Created: ", padding) + fmt.Sprintf("%v", time.Unix(image.Image.Created, 0).Format(time.RFC1123)) + "\n"

	history, err := image.RenderHistory()
	if err != nil {
		gui.Log.Error(err)
	}

	output += "\n\n" + history

	return output
}

func (gui *Gui) reloadImages() error {
	if err := gui.refreshStateImages(); err != nil {
		return err
	}

	return gui.Panels.Images.RerenderList()
}

func (gui *Gui) refreshStateImages() error {
	images, err := gui.DockerCommand.RefreshImages()
	if err != nil {
		return err
	}

	// Preserve the user's selected image across a refresh so the cursor does
	// not jump back to the top of the list.
	gui.Panels.Images.SetItemsPreservingSelection(
		images,
		func(img *commands.Image) string { return img.ID },
		nil,
	)

	return nil
}

func (gui *Gui) FilterString(view *gocui.View) string {
	if gui.State.Filter.panel != nil && gui.State.Filter.panel.GetView() != view {
		return ""
	}

	return gui.State.Filter.needle
}

func (gui *Gui) handleImagesRemoveMenu(g *gocui.Gui, v *gocui.View) error {
	img, err := gui.Panels.Images.GetSelectedItem()
	if err != nil {
		return nil
	}

	return gui.Menu(CreateMenuOptions{
		Title: "",
		Items: gui.Panels.Images.RemoveMenuItems(img),
	})
}

func (gui *Gui) handlePruneImages() error {
	return gui.createConfirmationPanel(gui.Tr.Confirm, gui.Tr.ConfirmPruneImages, func(g *gocui.Gui, v *gocui.View) error {
		return gui.WithWaitingStatus(gui.Tr.PruningStatus, func() error {
			err := gui.DockerCommand.PruneImages()
			if err != nil {
				return gui.createErrorPanel(err.Error())
			}
			return gui.reloadImages()
		})
	}, nil)
}

func (gui *Gui) handleImagesCustomCommand(g *gocui.Gui, v *gocui.View) error {
	img, err := gui.Panels.Images.GetSelectedItem()
	if err != nil {
		return nil
	}

	commandObject, customCommands := gui.Panels.Images.GetCustomCommandContext(img)

	return gui.createCustomCommandMenu(customCommands, commandObject)
}

func (gui *Gui) handleImagesBulkCommand(g *gocui.Gui, v *gocui.View) error {
	commandObject, bulkCommands := gui.Panels.Images.GetBulkCommandContext()

	return gui.createBulkCommandMenu(bulkCommands, commandObject)
}
