<div align="center">

<img src="docs/images/logo.svg" width="112" alt="go2terminal logo">

# go2terminal

**在当前文件夹一键打开终端。** 支持 macOS、Windows、Linux 的轻量小工具，单个二进制，无运行时依赖。

[![CI](https://github.com/GnaixEuy/go2terminal/actions/workflows/ci.yml/badge.svg)](https://github.com/GnaixEuy/go2terminal/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/GnaixEuy/go2terminal?include_prereleases&sort=semver)](https://github.com/GnaixEuy/go2terminal/releases)
[![Go Version](https://img.shields.io/github/go-mod/go-version/GnaixEuy/go2terminal)](go.mod)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
![Platform](https://img.shields.io/badge/platform-macOS%20%7C%20Windows%20%7C%20Linux-lightgrey)

简体中文 | [English](README.en.md)

<img src="docs/images/demo-macos.svg" width="820" alt="macOS：点击 Finder 工具栏中的 go2terminal 按钮，在当前目录打开终端">

</div>

## 目录

- [特性](#特性)
- [安装](#安装)
- [快速上手](#快速上手)
- [命令行用法](#命令行用法)
- [支持的终端](#支持的终端)
- [工作原理](#工作原理)
- [常见问题](#常见问题)
- [卸载](#卸载)
- [开发](#开发)
- [许可证](#许可证)

## 特性

- **一键直达**：macOS 是 Finder 工具栏按钮，Windows 是右键菜单，打开的终端已在当前目录。
- **自动选终端**：优先用你装了的更好的终端（iTerm、Windows Terminal 等），找不到再回退到系统自带的。
- **可指定终端**：`-t Warp`、`-t kitty`，或环境变量 `GO2TERMINAL_APP`，安装时也能固定下来。
- **命令行友好**：可传目录或文件（取所在目录）；`-n` 只打印将执行的命令，方便排查。
- **安装干净**：macOS 只生成 `~/Applications/go2terminal.app`，Windows 只写当前用户注册表，不需要管理员权限，`uninstall` 可一键撤销。
- **出错可见**：从图形界面启动时看不到终端输出，出错会额外发一条系统通知。

## 安装

### 下载预编译版本

在 [Releases](https://github.com/GnaixEuy/go2terminal/releases) 下载对应平台的文件：

| 系统 | 文件 |
| --- | --- |
| macOS（Apple 芯片） | `go2terminal-darwin-arm64` |
| macOS（Intel） | `go2terminal-darwin-amd64` |
| Windows | `go2terminal-windows-amd64.exe` / `go2terminal-windows-arm64.exe` |
| Linux | `go2terminal-linux-amd64` / `go2terminal-linux-arm64` |

下载后建议改名为 `go2terminal`（Windows 为 `go2terminal.exe`）并放到固定位置。macOS / Linux 需要加执行权限：

```bash
chmod +x go2terminal
```

> [!NOTE]
> macOS 上的预编译文件没有经过 Apple 公证，首次运行会被 Gatekeeper 拦截。确认来源可信后执行：
>
> ```bash
> xattr -d com.apple.quarantine ./go2terminal
> ```

### 使用 Go 安装

需要 Go 1.21 及以上：

```bash
go install github.com/GnaixEuy/go2terminal@latest
```

### 从源码构建

```bash
git clone https://github.com/GnaixEuy/go2terminal.git
```

```bash
cd go2terminal && go build -o go2terminal .
```

## 快速上手

### macOS：Finder 工具栏按钮

1. 执行安装，会生成 `~/Applications/go2terminal.app`：

   ```bash
   ./go2terminal install
   ```

   想默认用其他终端（如 Warp），安装时加上 `-t`：

   ```bash
   ./go2terminal install -t Warp
   ```

2. 在 Finder 中打开「前往 › 个人 › 应用程序」（即 `~/Applications`），**按住 ⌘** 把 `go2terminal.app` 拖到 Finder 窗口的工具栏上。
3. 在任意 Finder 窗口点这个按钮，就会在该窗口的目录打开终端。首次点击时 macOS 会请求「控制 Finder」的权限，点「好」即可。

### Windows：右键菜单

<p align="center">
  <img src="docs/images/demo-windows.svg" width="820" alt="Windows：在资源管理器中右键选择「在此处打开终端 (go2terminal)」">
</p>

1. 把 `go2terminal.exe` 放到固定位置（例如 `%LOCALAPPDATA%\Programs\go2terminal\`），然后执行：

   ```powershell
   .\go2terminal.exe install
   ```

   如需固定终端，例如总是用 PowerShell 7：`.\go2terminal.exe install -t pwsh.exe`

2. 在文件夹上或文件夹空白处右键，选择「在此处打开终端 (go2terminal)」。Windows 11 中该项位于「显示更多选项」里。

也可以不安装：把程序所在目录加入 `PATH`，然后在资源管理器地址栏输入 `go2terminal` 回车。

### Linux

主流文件管理器已经自带「在终端中打开」，go2terminal 主要作为命令行工具使用：放进 `PATH` 后在任意目录执行 `go2terminal`，或在文件管理器的自定义动作里调用 `go2terminal %f`（例如 Thunar 自定义动作、Nautilus 脚本）。

## 命令行用法

<p align="center">
  <img src="docs/images/cli.svg" width="720" alt="命令行用法示例">
</p>

```text
go2terminal [选项] [目录或文件]
go2terminal install [-t 终端]
go2terminal uninstall
```

| 选项 | 说明 |
| --- | --- |
| `-t <终端>` | 指定终端。macOS 为应用名（如 `Warp`），Windows / Linux 为可执行文件名或完整路径 |
| `-n` | 只打印将要执行的命令，不真正打开终端 |
| `-notify` | 打开成功后也发送系统通知 |
| `-finder` | 仅 macOS：使用 Finder 前台窗口的目录 |
| `-v` | 显示版本 |
| `-h` | 显示帮助 |

| 环境变量 | 说明 |
| --- | --- |
| `GO2TERMINAL_APP` | 默认终端，等同于 `-t`；命令行参数优先 |
| `TERMINAL` | 仅 Linux / BSD：未指定终端时优先尝试 |

示例：

```bash
go2terminal                      # 在当前目录打开默认终端
go2terminal ~/Downloads          # 在指定目录打开
go2terminal ./main.go            # 传入文件，打开其所在目录
go2terminal -t kitty .           # 用 kitty 打开
go2terminal -n                   # 只看会执行什么命令
```

## 支持的终端

未指定 `-t` 时按下表顺序自动选择第一个可用的终端：

| 系统 | 自动探测顺序 | 用 `-t` 指定 |
| --- | --- | --- |
| macOS | iTerm2 → Terminal | 任意能以文件夹打开的终端应用，如 `Warp` |
| Windows | Windows Terminal → PowerShell 7 → Windows PowerShell → cmd | `wt.exe`、`pwsh.exe`、`cmd.exe` 或任意终端的完整路径 |
| Linux / BSD | `$TERMINAL` → x-terminal-emulator → gnome-terminal → konsole → xfce4-terminal → kitty → alacritty → wezterm → foot → tilix → terminator → xterm | 上述任一终端，或其他接受工作目录的终端 |

## 工作原理

```mermaid
flowchart TD
    A[启动 go2terminal] --> B{命令行传了目录？}
    B -- 是 --> P[使用该目录<br/>是文件则取所在目录]
    B -- 否 --> C{macOS 且以 .app 启动<br/>或指定了 -finder？}
    C -- 否 --> W[使用当前工作目录]
    C -- 是 --> D{能读到 Finder<br/>前台窗口目录？}
    D -- 是 --> F[使用 Finder 目录]
    D -- 否 --> H[使用主目录]
    P --> T[选择终端：-t → GO2TERMINAL_APP → 自动探测]
    W --> T
    F --> T
    H --> T
    T --> O[在该目录打开终端]
```

- **macOS**：通过 `open -a <终端> <目录>` 打开；Finder 目录用 AppleScript 读取，因此需要「自动化 › Finder」权限。
- **Windows**：Windows Terminal 用 `wt -d <目录>`，PowerShell / cmd 在新控制台窗口中以该目录为工作目录启动。
- **Linux**：给常见终端传对应的目录参数（如 `--working-directory`），同时设置工作目录，兼容其他终端。

## 常见问题

<details>
<summary><b>macOS 提示「无法打开，因为无法验证开发者」</b></summary>

预编译文件未经 Apple 公证。确认文件来源后执行 `xattr -d com.apple.quarantine ./go2terminal`，或在 Finder 中右键文件选择「打开」。用 `go install` 或源码构建的版本不会有这个问题。
</details>

<details>
<summary><b>macOS 点工具栏按钮后，打开的是主目录而不是当前目录</b></summary>

说明没能读到 Finder 窗口目录，常见原因：

- 没有授予权限：到「系统设置 › 隐私与安全性 › 自动化」，确认 go2terminal 下的 Finder 已勾选。
- 当前窗口是「最近使用」「隔空投送」、搜索结果等虚拟位置，它们没有对应的真实目录。
</details>

<details>
<summary><b>macOS 上设置了 GO2TERMINAL_APP 但工具栏按钮不生效</b></summary>

从 Finder 启动的应用读不到 shell 配置文件（如 `~/.zshrc`）里的环境变量。请用 `go2terminal install -t <终端>` 重新安装，把终端写入应用配置。
</details>

<details>
<summary><b>Windows 11 右键菜单里找不到</b></summary>

Windows 11 默认只显示精简菜单，go2terminal 在「显示更多选项」（或按住 Shift 再右键）中。如果移动过 `go2terminal.exe`，需要重新执行 `install`。
</details>

<details>
<summary><b>Windows 上在命令行执行 -h、-n 没有输出</b></summary>

Release 中的 Windows 版本按图形界面程序构建，避免右键启动时闪出黑色控制台窗口，代价是命令行中看不到输出。需要命令行输出时，请使用 `go install` 或源码构建的版本。
</details>

<details>
<summary><b>Linux 上提示「没有找到可用的终端」</b></summary>

你的终端不在自动探测列表里。用 `-t` 指定，或设置环境变量 `TERMINAL` / `GO2TERMINAL_APP`，例如 `export TERMINAL=ghostty`。
</details>

## 卸载

```bash
go2terminal uninstall
```

- macOS：删除 `~/Applications/go2terminal.app`，工具栏上的按钮需要按住 ⌘ 手动拖走。只会删除由 go2terminal 生成的应用。
- Windows：移除右键菜单项。
- 最后删除 go2terminal 程序本身即可。

## 开发

```bash
go test ./...
```

```bash
go build -ldflags "-X main.version=dev" -o go2terminal .
```

- 平台相关代码按文件名后缀拆分：`terminal_darwin.go`、`terminal_windows.go`、`terminal_unix.go`，与平台无关的参数规则在 `terminals.go`，便于在任意系统上测试。
- 推送 `v*` 标签后，[Release 工作流](.github/workflows/release.yml) 会构建全部平台的二进制并发布到 GitHub Releases。

欢迎提交 Issue 和 Pull Request：新增终端支持时，请在 `terminals.go` 中补充参数规则并在 `main_test.go` 中加上测试。

## 许可证

本项目基于 [MIT 许可证](LICENSE) 开源。
