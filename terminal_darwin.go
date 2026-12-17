package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var finderDir = macFinderDir

// finderScript 取 Finder 前台窗口目录；没有窗口时取桌面。
// 「最近使用」「搜索结果」等虚拟位置无法转成路径，会返回错误。
const finderScript = `tell application "Finder"
	if (count of Finder windows) is 0 then return POSIX path of (desktop as alias)
	return POSIX path of (target of front Finder window as alias)
end tell`

func macFinderDir() (string, error) {
	out, err := exec.Command("osascript", "-e", finderScript).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("%w：%s", err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}

// terminalCommand 用 `open -a` 打开终端；未指定时优先 iTerm，其次系统 Terminal。
func terminalCommand(app, dir string) (*exec.Cmd, error) {
	if app == "" {
		app = "Terminal"
		if iTermInstalled() {
			app = "iTerm"
		}
	}
	return exec.Command("open", "-a", app, dir), nil
}

func iTermInstalled() bool {
	home, _ := os.UserHomeDir()
	for _, p := range []string{"/Applications/iTerm.app", filepath.Join(home, "Applications", "iTerm.app")} {
		if _, err := os.Stat(p); err == nil {
			return true
		}
	}
	// 装在其他位置时再借助 Spotlight 查找（Spotlight 关闭时会找不到）。
	out, err := exec.Command("mdfind", "kMDItemCFBundleIdentifier == 'com.googlecode.iterm2'").Output()
	return err == nil && strings.TrimSpace(string(out)) != ""
}

func launch(cmd *exec.Cmd) error {
	out, err := cmd.CombinedOutput()
	if err != nil && len(out) > 0 {
		return fmt.Errorf("%w：%s", err, strings.TrimSpace(string(out)))
	}
	return err
}

func notify(msg string) error {
	script := fmt.Sprintf(`display notification %s with title %s`, appleScriptString(msg), appleScriptString(appName))
	return exec.Command("osascript", "-e", script).Run()
}

func appleScriptString(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	return `"` + strings.ReplaceAll(s, `"`, `\"`) + `"`
}
