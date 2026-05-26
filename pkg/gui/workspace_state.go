package gui

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/jesseduffield/lazydocker/pkg/gui/panels"
)

type PanelState struct {
	SelectedItemName string `json:"selectedItemName"`
	MainTabIndex     int    `json:"mainTabIndex"`
	FilterString     string `json:"filterString"`
	SortKey          string `json:"sortKey"`
	SortDirection    string `json:"sortDirection"`
}

type WorkspaceState struct {
	ProjectName  string                `json:"projectName"`
	FocusedPanel string                `json:"focusedPanel"`
	Panels       map[string]PanelState `json:"panels"`
	LastSaved    time.Time             `json:"lastSaved"`
}

type workspaceStore map[string]WorkspaceState

const workspaceStateFileName = "workspace-state.json"

var workspaceMutex sync.Mutex

func (gui *Gui) workspaceStateFilePath() string {
	return filepath.Join(gui.Config.ConfigDir, workspaceStateFileName)
}

func (gui *Gui) loadAllWorkspaceStates() (workspaceStore, error) {
	file := gui.workspaceStateFilePath()
	data, err := os.ReadFile(file)
	if err != nil {
		if os.IsNotExist(err) {
			return workspaceStore{}, nil
		}
		return nil, err
	}

	if len(data) == 0 {
		return workspaceStore{}, nil
	}

	var store workspaceStore
	if err := json.Unmarshal(data, &store); err != nil {
		return nil, err
	}
	return store, nil
}

func (gui *Gui) saveAllWorkspaceStates(store workspaceStore) error {
	file := gui.workspaceStateFilePath()
	data, err := json.MarshalIndent(store, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(file, data, 0o644)
}

func (gui *Gui) workspaceKey(projectName string) string {
	contextName := gui.DockerCommand.DockerContextName
	if contextName == "" {
		contextName = "default"
	}

	projectDir := gui.Config.ProjectDir

	composeIdentity := ""
	if normalized := gui.normalizeComposeFiles(gui.Config.ComposeFiles, projectDir); len(normalized) > 0 {
		composeIdentity = "|" + strings.Join(normalized, ",")
	}

	return contextName + "|" + projectDir + composeIdentity
}

func (gui *Gui) normalizeComposeFiles(files []string, baseDir string) []string {
	if len(files) == 0 {
		return nil
	}

	seen := make(map[string]struct{}, len(files))
	normalized := make([]string, 0, len(files))

	for _, f := range files {
		if f == "" {
			continue
		}
		absPath := f
		if !filepath.IsAbs(f) {
			absPath = filepath.Join(baseDir, f)
		}
		absPath = filepath.Clean(absPath)
		if _, ok := seen[absPath]; ok {
			continue
		}
		seen[absPath] = struct{}{}
		normalized = append(normalized, absPath)
	}

	return normalized
}

func (gui *Gui) LoadWorkspaceState(projectName string) (*WorkspaceState, error) {
	workspaceMutex.Lock()
	defer workspaceMutex.Unlock()

	store, err := gui.loadAllWorkspaceStates()
	if err != nil {
		return nil, err
	}
	state, ok := store[gui.workspaceKey(projectName)]
	if !ok {
		return nil, nil
	}
	return &state, nil
}

func (gui *Gui) SaveWorkspaceState() error {
	workspaceMutex.Lock()
	defer workspaceMutex.Unlock()

	projectName := gui.currentProjectName
	if projectName == "" {
		projectName = gui.DockerCommand.LocalProjectName
	}
	if projectName == "" {
		return nil
	}

	store, err := gui.loadAllWorkspaceStates()
	if err != nil {
		return err
	}

	state := gui.captureWorkspaceState()
	state.ProjectName = projectName
	state.LastSaved = time.Now()

	store[gui.workspaceKey(projectName)] = state
	return gui.saveAllWorkspaceStates(store)
}

func (gui *Gui) captureWorkspaceState() WorkspaceState {
	panels := make(map[string]PanelState)

	for _, panel := range gui.allSidePanels() {
		viewName := panel.GetView().Name()
		ps := PanelState{}

		if name := panel.GetSelectedItemName(); name != "" {
			ps.SelectedItemName = name
		}

		ps.MainTabIndex = panel.GetMainTabIndex()

		if filter, ok := gui.PanelFilters[viewName]; ok {
			ps.FilterString = filter
		}

		ps.SortKey = panel.GetSortKey()
		ps.SortDirection = panel.GetSortDirection()

		panels[viewName] = ps
	}

	return WorkspaceState{
		FocusedPanel: gui.currentSideViewName(),
		Panels:       panels,
	}
}

func (gui *Gui) RestoreWorkspaceState() error {
	projectName := gui.currentProjectName
	if projectName == "" {
		projectName = gui.DockerCommand.LocalProjectName
	}
	if projectName == "" {
		return nil
	}

	state, err := gui.LoadWorkspaceState(projectName)
	if err != nil {
		return err
	}
	if state == nil {
		return nil
	}

	gui.applyWorkspaceState(state)
	return nil
}

func (gui *Gui) applyWorkspaceState(state *WorkspaceState) {
	for viewName, panelState := range state.Panels {
		panel := gui.findSidePanelByName(viewName)
		if panel == nil {
			continue
		}

		if panelState.FilterString != "" {
			gui.PanelFilters[viewName] = panelState.FilterString
		}

		panel.SetMainTabIndex(panelState.MainTabIndex)

		if panelState.SortKey != "" {
			panel.SetSortKey(panelState.SortKey)
		}
		if panelState.SortDirection != "" {
			panel.SetSortDirection(panelState.SortDirection)
		}

		_ = panel.RerenderList()

		if panelState.SelectedItemName != "" {
			panel.SetSelectedItemByName(panelState.SelectedItemName)
		}
	}
}

func (gui *Gui) findSidePanelByName(viewName string) panels.ISideListPanel {
	for _, panel := range gui.allSidePanels() {
		if panel.GetView().Name() == viewName {
			return panel
		}
	}
	return nil
}