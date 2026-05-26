package gui

import (
	"fmt"
	"math"
	"strings"

	"github.com/fatih/color"
	"github.com/jesseduffield/gocui"
	"github.com/jesseduffield/lazydocker/pkg/utils"
)

func (gui *Gui) scrollUpMain() error {
	mainView := gui.Views.Main
	mainView.Autoscroll = false
	ox, oy := mainView.Origin()
	newOy := int(math.Max(0, float64(oy-gui.Config.UserConfig.Gui.ScrollHeight)))
	return mainView.SetOrigin(ox, newOy)
}

func (gui *Gui) scrollDownMain() error {
	mainView := gui.Views.Main
	mainView.Autoscroll = false
	ox, oy := mainView.Origin()

	reservedLines := 0
	if !gui.Config.UserConfig.Gui.ScrollPastBottom {
		_, sizeY := mainView.Size()
		reservedLines = sizeY
	}

	totalLines := mainView.ViewLinesHeight()
	if oy+reservedLines >= totalLines {
		return nil
	}

	return mainView.SetOrigin(ox, oy+gui.Config.UserConfig.Gui.ScrollHeight)
}

func (gui *Gui) scrollLeftMain(g *gocui.Gui, v *gocui.View) error {
	mainView := gui.Views.Main
	ox, oy := mainView.Origin()
	newOx := int(math.Max(0, float64(ox-gui.Config.UserConfig.Gui.ScrollHeight)))

	return mainView.SetOrigin(newOx, oy)
}

func (gui *Gui) scrollRightMain(g *gocui.Gui, v *gocui.View) error {
	mainView := gui.Views.Main
	ox, oy := mainView.Origin()

	content := mainView.ViewBufferLines()
	var largestNumberOfCharacters int
	for _, txt := range content {
		if len(txt) > largestNumberOfCharacters {
			largestNumberOfCharacters = len(txt)
		}
	}

	sizeX, _ := mainView.Size()
	if ox+sizeX >= largestNumberOfCharacters {
		return nil
	}

	return mainView.SetOrigin(ox+gui.Config.UserConfig.Gui.ScrollHeight, oy)
}

func (gui *Gui) autoScrollMain(g *gocui.Gui, v *gocui.View) error {
	gui.setLogViewFollow(true)
	return nil
}

func (gui *Gui) toggleFollowLogs(g *gocui.Gui, v *gocui.View) error {
	current := gui.getLogViewFollow()
	gui.setLogViewFollow(!current)
	return gui.renderLogViewStatus()
}

func (gui *Gui) jumpToTopMain(g *gocui.Gui, v *gocui.View) error {
	gui.Views.Main.Autoscroll = false
	_ = gui.Views.Main.SetOrigin(0, 0)
	_ = gui.Views.Main.SetCursor(0, 0)
	return nil
}

func (gui *Gui) onMainTabClick(tabIndex int) error {
	gui.Log.Warn(tabIndex)

	currentSidePanel, ok := gui.currentSidePanel()

	if !ok {
		return nil
	}

	currentSidePanel.SetMainTabIndex(tabIndex)
	return currentSidePanel.HandleSelect()
}

func (gui *Gui) handleEnterMain(g *gocui.Gui, v *gocui.View) error {
	mainView := gui.Views.Main
	mainView.ParentView = v

	return gui.switchFocus(mainView)
}

func (gui *Gui) handleExitMain(g *gocui.Gui, v *gocui.View) error {
	v.ParentView = nil
	return gui.returnFocus()
}

func (gui *Gui) handleMainClick() error {
	if gui.popupPanelFocused() {
		return nil
	}

	currentView := gui.g.CurrentView()

	if currentView.Name() != "main" {
		gui.Views.Main.ParentView = currentView
	}

	return gui.switchFocus(gui.Views.Main)
}

func (gui *Gui) renderLogViewStatus() error {
	state := gui.getCurrentLogViewState()
	if state == nil {
		return nil
	}

	var statusParts []string

	if state.FollowEnabled {
		statusParts = append(statusParts, utils.ColoredString(gui.Tr.Following, color.FgGreen))
	} else {
		statusParts = append(statusParts, utils.ColoredString(gui.Tr.Paused, color.FgYellow))
	}

	if state.HighlightKeyword != "" {
		highlightStr := fmt.Sprintf("%s: %s", gui.Tr.Highlight, state.HighlightKeyword)
		statusParts = append(statusParts, utils.ColoredString(highlightStr, color.FgCyan))
	}

	statusStr := strings.Join(statusParts, " | ")
	return gui.renderString(gui.g, "appStatus", statusStr)
}

func (gui *Gui) handleHighlightKeyword(g *gocui.Gui, v *gocui.View) error {
	return gui.createPromptPanel(gui.Tr.EnterHighlightKeyword, func(g *gocui.Gui, v *gocui.View) error {
		keyword := strings.TrimSpace(v.Buffer())
		gui.setLogViewHighlightKeyword(keyword)
		return gui.renderLogViewStatus()
	})
}

func (gui *Gui) handleClearHighlight(g *gocui.Gui, v *gocui.View) error {
	gui.setLogViewHighlightKeyword("")
	return gui.renderLogViewStatus()
}

func (gui *Gui) handleCopyVisibleLogs(g *gocui.Gui, v *gocui.View) error {
	mainView := gui.Views.Main
	_, oy := mainView.Origin()
	_, sizeY := mainView.Size()

	lines := mainView.ViewBufferLines()
	var visibleLines []string

	endLine := oy + sizeY
	if endLine > len(lines) {
		endLine = len(lines)
	}

	for i := oy; i < endLine; i++ {
		if i < len(lines) {
			visibleLines = append(visibleLines, lines[i])
		}
	}

	content := strings.Join(visibleLines, "\n")
	if err := gui.OSCommand.CopyToClipboard(content); err != nil {
		return gui.createErrorPanel(err.Error())
	}

	return gui.renderString(gui.g, "appStatus", gui.Tr.LogsCopied)
}

func (gui *Gui) handleJumpToTimestamp(g *gocui.Gui, v *gocui.View) error {
	return gui.createPromptPanel(gui.Tr.EnterTimestamp, func(g *gocui.Gui, v *gocui.View) error {
		timestamp := strings.TrimSpace(v.Buffer())
		if timestamp == "" {
			return nil
		}

		mainView := gui.Views.Main
		lines := mainView.ViewBufferLines()

		for i, line := range lines {
			if strings.Contains(line, timestamp) {
				mainView.Autoscroll = false
				gui.setLogViewFollow(false)
				_, sizeY := mainView.Size()
				targetOy := int(math.Max(0, float64(i-sizeY/2)))
				_ = mainView.SetOrigin(0, targetOy)
				return gui.renderLogViewStatus()
			}
		}

		return gui.createErrorPanel(gui.Tr.TimestampNotFound)
	})
}

func (gui *Gui) RestoreLogViewState() {
	state := gui.getCurrentLogViewState()
	if state == nil {
		gui.Views.Main.Autoscroll = true
		return
	}

	gui.Views.Main.Autoscroll = state.FollowEnabled
}
