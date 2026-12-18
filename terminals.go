package main

import (
	"path/filepath"
	"strings"
)

// 与平台无关的终端参数规则，单独放在这里便于在任意系统上测试。

// linuxTerminals 是 Linux/BSD 下自动探测终端的顺序。
var linuxTerminals = []string{
	"x-terminal-emulator", // Debian/Ubuntu 的系统默认终端
	"gnome-terminal",
	"konsole",
	"xfce4-terminal",
	"kitty",
	"alacritty",
	"wezterm",
	"foot",
	"tilix",
	"terminator",
	"xterm",
}

// linuxTerminalArgs 返回让指定终端在 dir 打开所需的参数（不含程序本身）。
// 未知终端返回 nil，调用方依靠进程工作目录生效。
func linuxTerminalArgs(program, dir string) []string {
	switch strings.TrimSuffix(filepath.Base(program), ".desktop") {
	case "gnome-terminal", "xfce4-terminal", "tilix", "foot", "alacritty":
		return []string{"--working-directory=" + dir}
	case "konsole":
		return []string{"--workdir", dir}
	case "kitty":
		return []string{"--directory", dir}
	case "wezterm":
		return []string{"start", "--cwd", dir}
	case "terminator":
		return []string{"--working-directory=" + dir}
	}
	return nil
}

// windowsTerminalArgs 返回 Windows Terminal (wt.exe) 在 dir 打开新窗口的参数。
// wt 把 ';' 当作子命令分隔符，路径中的 ';' 需要转义。
func windowsTerminalArgs(dir string) []string {
	return []string{"-d", strings.ReplaceAll(dir, ";", `\;`)}
}

// isWindowsTerminal 判断 -t 指定的程序是否为 Windows Terminal。
func isWindowsTerminal(program string) bool {
	base := strings.ToLower(filepath.Base(strings.ReplaceAll(program, `\`, "/")))
	return base == "wt" || base == "wt.exe"
}
