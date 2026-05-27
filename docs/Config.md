# User Config:

## Opening The User Config

The location of the user config will differ depending on your OS. You can open it via lazydocker by opening the application, clicking on the 'project' panel at the top left and pressing 'o' (or pressing 'e' if your files open in vim).

Changes to the user config will only take place after closing and re-opening lazydocker

### Locations:

- OSX: `~/Library/Application Support/jesseduffield/lazydocker/config.yml`
- Linux: `~/.config/lazydocker/config.yml`
- Windows: `C:\Users\<User>\AppData\Roaming\lazydocker\config.yml`

JSON schema is available for `config.yml` so that IntelliSense in Visual Studio Code
(completion and error checking) is automatically enabled when the [YAML Red Hat][yaml]
extension is installed. However, note that automatic schema detection only works
if your config file is in one of the standard paths mentioned above. If you
override the path to the file, you can still make IntelliSense work by adding

```yaml
# yaml-language-server: $schema=https://json.schemastore.org/lazydocker.json
```

to the top of your config file or via [Visual Studio Code settings.json config][settings].

[yaml]: https://marketplace.visualstudio.com/items?itemName=redhat.vscode-yaml
[settings]: https://github.com/redhat-developer/vscode-yaml#associating-a-schema-to-a-glob-pattern-via-yamlschemas

## Default Configuration

```yml
gui:
  scrollHeight: 2
  language: auto
  scrollPastBottom: false
  mouseEvents: false
  theme:
    activeBorderColor:
    - green
    - bold
    inactiveBorderColor:
    - default
    selectedLineBgColor:
    - blue
    optionsTextColor:
    - blue
  showAllContainers: false
  returnImmediately: false
  wrapMainPanel: true
  legacySortContainers: false
  sidePanelWidth: 0.3333
  showBottomLine: true
  expandFocusedSidePanel: false
  screenMode: normal
  containerStatusHealthStyle: long
  border: rounded
confirmOnQuit: false
logs:
  timestamps: false
  since: 60m
  tail: ""
commandTemplates:
  restartService: '{{ .DockerCompose }} restart {{ .Service.Name }}'
  startService: '{{ .DockerCompose }} start {{ .Service.Name }}'
  upService: '{{ .DockerCompose }} up -d {{ .Service.Name }}'
  up: '{{ .DockerCompose }} up -d'
  down: '{{ .DockerCompose }} down'
  downWithVolumes: '{{ .DockerCompose }} down --volumes'
  dockerCompose: docker compose
  stopService: '{{ .DockerCompose }} stop {{ .Service.Name }}'
  serviceLogs: '{{ .DockerCompose }} logs --since=60m --follow {{ .Service.Name }}'
  viewServiceLogs: '{{ .DockerCompose }} logs --follow {{ .Service.Name }}'
  rebuildService: '{{ .DockerCompose }} up -d --build {{ .Service.Name }}'
  recreateService: '{{ .DockerCompose }} up -d --force-recreate {{ .Service.Name }}'
  allLogs: '{{ .DockerCompose }} logs --tail=300 --follow'
  viewAlLogs: '{{ .DockerCompose }} logs'
  dockerComposeConfig: '{{ .DockerCompose }} config'
  checkDockerComposeConfig: '{{ .DockerCompose }} config --quiet'
  serviceTop: '{{ .DockerCompose }} top {{ .Service.Name }}'
customCommands:
  containers: []
  services: []
  images: []
  volumes: []
  networks: []
bulkCommands:
  containers: []
  services:
  - name: up
    attach: false
    shell: false
    command: '{{ .DockerCompose }} up -d'
    serviceNames: []
  - name: up (attached)
    attach: true
    shell: false
    command: '{{ .DockerCompose }} up'
    serviceNames: []
  - name: stop
    attach: false
    shell: false
    command: '{{ .DockerCompose }} stop'
    serviceNames: []
  - name: pull
    attach: true
    shell: false
    command: '{{ .DockerCompose }} pull'
    serviceNames: []
  - name: build
    attach: true
    shell: false
    command: '{{ .DockerCompose }} build --parallel --force-rm'
    serviceNames: []
  - name: down
    attach: false
    shell: false
    command: '{{ .DockerCompose }} down'
    serviceNames: []
  - name: down with volumes
    attach: false
    shell: false
    command: '{{ .DockerCompose }} down --volumes'
    serviceNames: []
  - name: down with images
    attach: false
    shell: false
    command: '{{ .DockerCompose }} down --rmi all'
    serviceNames: []
  - name: down with volumes and images
    attach: false
    shell: false
    command: '{{ .DockerCompose }} down --volumes --rmi all'
    serviceNames: []
  images: []
  volumes: []
  networks: []
oS:
  openCommand: open {{filename}}
  openLinkCommand: open {{link}}
stats:
  graphs:
  - min: 0
    max: 0
    height: 0
    caption: CPU (%)
    statPath: DerivedStats.CPUPercentage
    color: cyan
    minType: ""
    maxType: ""
  - min: 0
    max: 0
    height: 0
    caption: Memory (%)
    statPath: DerivedStats.MemoryPercentage
    color: green
    minType: ""
    maxType: ""
  maxDuration: 3m0s
replacements:
  imageNamePrefixes: {}
ignore: []

```

## Configuration Reference

### Bulk Commands

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| `bulkCommands` | object | - | 批量命令配置 |
| `bulkCommands.containers` | []CustomCommand | - | 容器的批量命令 |
| `bulkCommands.images` | []CustomCommand | - | 镜像的批量命令 |
| `bulkCommands.networks` | []CustomCommand | - | 网络的批量命令 |
| `bulkCommands.services` | []CustomCommand | - | 服务的批量命令 |
| `bulkCommands.volumes` | []CustomCommand | - | 卷的批量命令 |

### Commands

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| `commandTemplates` | object | - | 命令模板配置 |
| `commandTemplates.allLogs` | string | `{{ .DockerCompose }} logs --tail=300 --follow` | 查看所有服务日志的命令模板 |
| `commandTemplates.checkDockerComposeConfig` | string | `{{ .DockerCompose }} config --quiet` | 检查是否在docker-compose上下文中的命令模板 |
| `commandTemplates.dockerCompose` | string | `docker compose` | Docker Compose命令，可用于指定多个compose文件 |
| `commandTemplates.dockerComposeConfig` | string | `{{ .DockerCompose }} config` | 查看docker-compose配置的命令模板 |
| `commandTemplates.down` | string | `{{ .DockerCompose }} down` | 停止并移除所有服务的命令模板 |
| `commandTemplates.downWithVolumes` | string | `{{ .DockerCompose }} down --volumes` | 停止并移除所有服务及关联卷的命令模板 |
| `commandTemplates.rebuildService` | string | `{{ .DockerCompose }} up -d --build {{ .Service.Name }}` | 重新构建服务的命令模板 |
| `commandTemplates.recreateService` | string | `{{ .DockerCompose }} up -d --force-recreate {{ .Service.Name }}` | 强制重新创建服务的命令模板 |
| `commandTemplates.restartService` | string | `{{ .DockerCompose }} restart {{ .Service.Name }}` | 重启服务的命令模板 |
| `commandTemplates.serviceLogs` | string | `{{ .DockerCompose }} logs --since=60m --follow {{ .Service.Name }}` | 查看服务日志的命令模板 |
| `commandTemplates.serviceTop` | string | `{{ .DockerCompose }} top {{ .Service.Name }}` | 查看服务进程的命令模板 |
| `commandTemplates.startService` | string | `{{ .DockerCompose }} start {{ .Service.Name }}` | 启动服务的命令模板 |
| `commandTemplates.stopService` | string | `{{ .DockerCompose }} stop {{ .Service.Name }}` | 停止服务的命令模板 |
| `commandTemplates.up` | string | `{{ .DockerCompose }} up -d` | 启动所有服务的命令模板 |
| `commandTemplates.upService` | string | `{{ .DockerCompose }} up -d {{ .Service.Name }}` | 启动单个服务的命令模板 |
| `commandTemplates.viewAlLogs` | string | `{{ .DockerCompose }} logs` | 在子进程中查看所有日志的命令模板（无过滤） |
| `commandTemplates.viewServiceLogs` | string | `{{ .DockerCompose }} logs --follow {{ .Service.Name }}` | 在子进程中查看服务日志的命令模板（无过滤） |

### Custom Commands

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| `customCommands` | object | - | 自定义命令配置 |
| `customCommands.containers` | []CustomCommand | - | 容器的自定义命令 |
| `customCommands.images` | []CustomCommand | - | 镜像的自定义命令 |
| `customCommands.networks` | []CustomCommand | - | 网络的自定义命令 |
| `customCommands.services` | []CustomCommand | - | 服务的自定义命令 |
| `customCommands.volumes` | []CustomCommand | - | 卷的自定义命令 |

### GUI

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| `gui` | object | - | GUI相关配置 |
| `gui.border` | string | `rounded` | 窗口边框样式 |
| `gui.containerStatusHealthStyle` | string | `long` | 容器状态和健康状态的显示样式 |
| `gui.expandFocusedSidePanel` | bool | `false` | 是否扩展获得焦点的侧边面板，创建手风琴效果 |
| `gui.language` | string | `auto` | GUI显示语言 |
| `gui.legacySortContainers` | bool | `false` | 是否使用传统方式排序容器（默认按状态排序） |
| `gui.mouseEvents` | bool | `false` | 是否忽略鼠标事件 |
| `gui.returnImmediately` | bool | `false` | 子进程完成后是否立即返回lazydocker，跳过'按enter返回'提示 |
| `gui.screenMode` | string | `normal` | 启动时使用的屏幕模式 |
| `gui.scrollHeight` | int | `2` | 滚动主面板时一次滚动的字符数 |
| `gui.scrollPastBottom` | bool | `false` | 是否可以滚动超过主视图底部 |
| `gui.showAllContainers` | bool | `false` | 是否在容器面板显示所有容器，包括非服务关联的容器 |
| `gui.showBottomLine` | bool | `true` | 是否显示底部状态栏（包含快捷键信息和应用状态） |
| `gui.sidePanelWidth` | float64 | `0.3333` | 侧边面板宽度占屏幕宽度的比例 |
| `gui.theme` | object | - | 主题颜色配置 |
| `gui.theme.activeBorderColor` | []string | `[green, bold]` | 活动边框颜色 |
| `gui.theme.inactiveBorderColor` | []string | `[default]` | 非活动边框颜色 |
| `gui.theme.optionsTextColor` | []string | `[blue]` | 选项文本颜色 |
| `gui.theme.selectedLineBgColor` | []string | `[blue]` | 选中行背景颜色 |
| `gui.wrapMainPanel` | bool | `true` | 主面板是否启用自动换行 |

### General

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| `confirmOnQuit` | bool | `false` | 退出时是否需要确认 |
| `ignore` | []string | `[]` | 过滤列表，包含这些字符串的列表项将被隐藏（用于演示） |

### Logs

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| `logs` | object | - | 日志相关配置 |
| `logs.since` | string | `60m` | 显示从指定时间开始的日志 |
| `logs.tail` | string | "" | 显示最后N行日志，空字符串显示全部 |
| `logs.timestamps` | bool | `false` | 是否显示日志时间戳 |

### OS

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| `oS` | object | - | 操作系统相关配置 |
| `oS.openCommand` | string | `open {{filename}}` | 打开文件的命令 |
| `oS.openLinkCommand` | string | `open {{link}}` | 打开链接的命令 |

### Replacements

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| `replacements` | object | - | 显示替换规则配置 |
| `replacements.imageNamePrefixes` | map[string]string | `{}` | Docker镜像名称前缀替换映射 |

### Stats

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| `stats` | object | - | 统计和图表相关配置 |
| `stats.graphs` | []object | - | 统计图表配置 |
| `stats.maxDuration` | time.Duration | `3m0s` | 收集容器统计信息的最长持续时间 |

## Color Attributes:

For color attributes you can choose an array of attributes (with max one color attribute)
The available attributes are:

- default
- black
- red
- green
- yellow
- blue
- magenta
- cyan
- white
- bold
- reverse # useful for high-contrast
- underline

## Custom Commands

You can add custom commands like so:

```yaml
customCommands:
  containers:
    - name: bash
      attach: true
      command: 'docker exec -it {{ "{{" }} .Container.ID {{ "}}" } bash'
      serviceNames: []
```

You may use the following go templates (such as `{{ "{{" }} .Container.ID {{ "}}" }` above) in your commands:
- `{{ "{{" }} .DockerCompose {{ "}}" }`: the docker compose command (default: `docker-compose`)
- [`{{ "{{" }} .Container {{ "}}" }`](https://pkg.go.dev/github.com/jesseduffield/lazydocker@v0.20.0/pkg/commands#Container) and its fields. For example: `{{ "{{" }} .Container.Container.ImageID {{ "}}" }`
- [`{{ "{{" }} .Service {{ "}}" }`](https://pkg.go.dev/github.com/jesseduffield/lazydocker@v0.20.0/pkg/commands#Service) and its fields. For example: `{{ "{{" }} .Service.Name {{ "}}" }`

## Replacements

You can add replacements like so:

```yaml
replacements:
  imageNamePrefixes:
    '123456789012.dkr.ecr.us-east-1.amazonaws.com': '<prod>'
    '923456789999.dkr.ecr.us-east-1.amazonaws.com': '<dev>'
```

---
*This document is auto-generated. Do not edit manually.*
