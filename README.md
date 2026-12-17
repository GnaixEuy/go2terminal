# go2terminal

在文件夹里一键打开终端，并直接定位到该目录。支持 macOS、Windows、Linux。

| 平台 | 默认终端（按顺序探测） | 推荐用法 |
| --- | --- | --- |
| macOS | iTerm → Terminal | `go2terminal install` 后把 App 拖到 Finder 工具栏 |
| Windows | Windows Terminal → PowerShell 7 → Windows PowerShell → cmd | `go2terminal install` 添加右键菜单 |
| Linux / BSD | `$TERMINAL` → x-terminal-emulator → gnome-terminal → konsole → xfce4-terminal → kitty → alacritty → wezterm → foot → tilix → terminator → xterm | 放进 `PATH` 后在命令行或文件管理器自定义动作中调用 |

## 安装

从 [Releases](https://github.com/GnaixEuy/go2terminal/releases) 下载对应平台的二进制，或用 Go 安装（需 Go 1.21+）：

```bash
go install github.com/GnaixEuy/go2terminal@latest
```

> macOS 下载的二进制未经公证，首次运行前执行 `xattr -d com.apple.quarantine ./go2terminal`。

### macOS：Finder 工具栏按钮

```bash
go2terminal install
```

会生成 `~/Applications/go2terminal.app`。在 Finder 中按住 ⌘ 把它拖到工具栏，之后在任意 Finder 窗口点它，就会在该窗口的目录打开终端。首次使用时允许「控制 Finder」权限即可。

### Windows：右键菜单

```powershell
go2terminal.exe install
```

在文件夹或文件夹空白处右键，选择「在此处打开终端 (go2terminal)」（Windows 11 在「显示更多选项」中）。只写当前用户注册表，不需要管理员权限；移动程序后需重新执行 `install`。也可以在资源管理器地址栏直接输入 `go2terminal` 回车。

`uninstall` 用于撤销以上安装。

## 命令行用法

```text
go2terminal [选项] [目录]

  -t 程序     指定终端（也可用环境变量 GO2TERMINAL_APP）
              macOS 为应用名，如 Warp、Ghostty；Windows/Linux 为可执行文件名或路径
  -n          只打印将要执行的命令，不打开终端
  -notify     打开成功后发送系统通知
  -finder     macOS：使用 Finder 前台窗口的目录
  -v          显示版本
```

目录的确定顺序：命令行参数 → macOS 从 `.app` 启动（或加 `-finder`）时取 Finder 前台窗口 → 当前工作目录。传入文件时打开其所在目录。出错时会在终端输出并发送系统通知。

## 开发

```bash
go test ./...
go build -ldflags "-X main.version=dev" .
```

打 `v*` 标签后，GitHub Actions 会自动构建各平台二进制并发布 Release。Windows 发布包使用 GUI 子系统构建（右键菜单启动时不会闪出黑框），因此在命令行里看不到 `-n`、`-h` 的输出；需要这些输出时请用 `go install` 构建的版本。
