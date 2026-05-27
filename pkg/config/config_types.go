package config

import "time"

type UserConfig struct {
	Gui              GuiConfig       `yaml:"gui,omitempty"`
	ConfirmOnQuit    bool            `yaml:"confirmOnQuit,omitempty"`
	Logs             LogsConfig      `yaml:"logs,omitempty"`
	CommandTemplates CommandTemplatesConfig `yaml:"commandTemplates,omitempty"`
	CustomCommands   CustomCommands  `yaml:"customCommands,omitempty"`
	BulkCommands     CustomCommands  `yaml:"bulkCommands,omitempty"`
	OS               OSConfig        `yaml:"oS,omitempty"`
	Stats            StatsConfig     `yaml:"stats,omitempty"`
	Replacements     Replacements    `yaml:"replacements,omitempty"`
	Ignore           []string        `yaml:"ignore,omitempty"`
	Profiles         ProfilesConfig  `yaml:"profiles,omitempty"`
}

type ComposeProfile struct {
	Name         string   `yaml:"name"`
	ProjectName  string   `yaml:"projectName,omitempty"`
	ComposeFiles []string `yaml:"composeFiles,omitempty"`
	EnvFiles     []string `yaml:"envFiles,omitempty"`
	WorkingDir   string   `yaml:"workingDir,omitempty"`
}

type ProfilesConfig struct {
	Profiles      map[string]*ComposeProfile `yaml:"profiles,omitempty"`
	ActiveProfile string                     `yaml:"activeProfile,omitempty"`
}

type ThemeConfig struct {
	ActiveBorderColor   []string `yaml:"activeBorderColor,omitempty"`
	InactiveBorderColor []string `yaml:"inactiveBorderColor,omitempty"`
	SelectedLineBgColor []string `yaml:"selectedLineBgColor,omitempty"`
	OptionsTextColor    []string `yaml:"optionsTextColor,omitempty"`
}

type GuiConfig struct {
	ScrollHeight               int        `yaml:"scrollHeight,omitempty"`
	Language                   string     `yaml:"language,omitempty"`
	ScrollPastBottom           bool       `yaml:"scrollPastBottom,omitempty"`
	IgnoreMouseEvents          bool       `yaml:"mouseEvents,omitempty"`
	Theme                      ThemeConfig `yaml:"theme,omitempty"`
	ShowAllContainers          bool       `yaml:"showAllContainers,omitempty"`
	ReturnImmediately          bool       `yaml:"returnImmediately,omitempty"`
	WrapMainPanel              bool       `yaml:"wrapMainPanel,omitempty"`
	LegacySortContainers       bool       `yaml:"legacySortContainers,omitempty"`
	SidePanelWidth             float64    `yaml:"sidePanelWidth"`
	ShowBottomLine             bool       `yaml:"showBottomLine"`
	ExpandFocusedSidePanel     bool       `yaml:"expandFocusedSidePanel"`
	ScreenMode                 string     `yaml:"screenMode,omitempty"`
	ContainerStatusHealthStyle string     `yaml:"containerStatusHealthStyle"`
	Border                     string     `yaml:"border"`
}

type CommandTemplatesConfig struct {
	RestartService           string `yaml:"restartService,omitempty"`
	StartService             string `yaml:"startService,omitempty"`
	UpService                string `yaml:"upService,omitempty"`
	Up                       string `yaml:"up,omitempty"`
	Down                     string `yaml:"down,omitempty"`
	DownWithVolumes          string `yaml:"downWithVolumes,omitempty"`
	DockerCompose            string `yaml:"dockerCompose,omitempty"`
	StopService              string `yaml:"stopService,omitempty"`
	ServiceLogs              string `yaml:"serviceLogs,omitempty"`
	ViewServiceLogs          string `yaml:"viewServiceLogs,omitempty"`
	RebuildService           string `yaml:"rebuildService,omitempty"`
	RecreateService          string `yaml:"recreateService,omitempty"`
	AllLogs                  string `yaml:"allLogs,omitempty"`
	ViewAllLogs              string `yaml:"viewAlLogs,omitempty"`
	DockerComposeConfig      string `yaml:"dockerComposeConfig,omitempty"`
	CheckDockerComposeConfig string `yaml:"checkDockerComposeConfig,omitempty"`
	ServiceTop               string `yaml:"serviceTop,omitempty"`
}

type OSConfig struct {
	OpenCommand     string `yaml:"openCommand,omitempty"`
	OpenLinkCommand string `yaml:"openLinkCommand,omitempty"`
}

type GraphConfig struct {
	Min      float64 `yaml:"min,omitempty"`
	Max      float64 `yaml:"max,omitempty"`
	Height   int     `yaml:"height,omitempty"`
	Caption  string  `yaml:"caption,omitempty"`
	StatPath string  `yaml:"statPath,omitempty"`
	Color    string  `yaml:"color,omitempty"`
	MinType  string  `yaml:"minType,omitempty"`
	MaxType  string  `yaml:"maxType,omitempty"`
}

type StatsConfig struct {
	Graphs      []GraphConfig
	MaxDuration time.Duration `yaml:"maxDuration,omitempty"`
}

type CustomCommands struct {
	Containers []CustomCommand `yaml:"containers,omitempty"`
	Services   []CustomCommand `yaml:"services,omitempty"`
	Images     []CustomCommand `yaml:"images,omitempty"`
	Volumes    []CustomCommand `yaml:"volumes,omitempty"`
	Networks   []CustomCommand `yaml:"networks,omitempty"`
}

type Replacements struct {
	ImageNamePrefixes map[string]string `yaml:"imageNamePrefixes,omitempty"`
}

type CustomCommand struct {
	Name             string   `yaml:"name"`
	Attach           bool     `yaml:"attach"`
	Shell            bool     `yaml:"shell"`
	Command          string   `yaml:"command"`
	ServiceNames     []string `yaml:"serviceNames"`
	InternalFunction func() error `yaml:"-"`
}

type LogsConfig struct {
	Timestamps bool   `yaml:"timestamps,omitempty"`
	Since      string `yaml:"since,omitempty"`
	Tail       string `yaml:"tail,omitempty"`
}
