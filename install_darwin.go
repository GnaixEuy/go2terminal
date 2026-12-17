package main

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const bundleID = "cn.gnaixeuy.go2terminal"

// install 把当前程序包装成 ~/Applications/go2terminal.app，
// 按住 ⌘ 拖到 Finder 工具栏后，点一下即可在当前 Finder 目录打开终端。
func install(w io.Writer, terminal string) error {
	app, err := appBundlePath()
	if err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if exe, err = filepath.EvalSymlinks(exe); err != nil {
		return err
	}
	if strings.HasPrefix(exe, app+string(filepath.Separator)) {
		return fmt.Errorf("当前运行的就是已安装的 %s，无需重复安装", app)
	}
	if err := removeOwnBundle(app); err != nil {
		return err
	}

	macOS := filepath.Join(app, "Contents", "MacOS")
	if err := os.MkdirAll(macOS, 0o755); err != nil {
		return err
	}
	if err := copyFile(exe, filepath.Join(macOS, appName), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(app, "Contents", "Info.plist"), []byte(infoPlist(terminal)), 0o644); err != nil {
		return err
	}
	// 重新做 ad-hoc 签名，避免 Apple Silicon 上因签名与 bundle 不匹配而无法启动。
	if out, err := exec.Command("codesign", "--force", "--sign", "-", app).CombinedOutput(); err != nil {
		fmt.Fprintf(w, "警告：codesign 失败，应用可能无法启动：%s\n", strings.TrimSpace(string(out)))
	}

	if terminal != "" {
		fmt.Fprintf(w, "默认终端：%s\n", terminal)
	}
	fmt.Fprintf(w, `已安装到 %s
下一步：在 Finder 中打开 ~/Applications，按住 ⌘ 把 %s.app 拖到 Finder 工具栏。
首次点击时 macOS 会请求「控制 Finder」的权限，允许后即可读取当前窗口目录。
`, app, appName)
	return nil
}

func uninstall(w io.Writer) error {
	app, err := appBundlePath()
	if err != nil {
		return err
	}
	if _, err := os.Stat(app); errors.Is(err, os.ErrNotExist) {
		fmt.Fprintf(w, "未安装：%s 不存在\n", app)
		return nil
	}
	if err := removeOwnBundle(app); err != nil {
		return err
	}
	fmt.Fprintf(w, "已删除 %s（Finder 工具栏上的图标需手动拖走）\n", app)
	return nil
}

func appBundlePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Applications", appName+".app"), nil
}

// removeOwnBundle 只删除由 install 生成的 bundle，避免误删同名的其他应用。
func removeOwnBundle(app string) error {
	plist, err := os.ReadFile(filepath.Join(app, "Contents", "Info.plist"))
	if errors.Is(err, os.ErrNotExist) {
		if _, statErr := os.Stat(app); errors.Is(statErr, os.ErrNotExist) {
			return nil
		}
	}
	if err != nil || !bytes.Contains(plist, []byte("<string>"+bundleID+"</string>")) {
		return fmt.Errorf("%s 已存在且不是由 %s 安装的，请手动处理", app, appName)
	}
	return os.RemoveAll(app)
}

func copyFile(src, dst string, perm os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, perm)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func infoPlist(terminal string) string {
	env := ""
	if terminal != "" {
		var b strings.Builder
		_ = xml.EscapeText(&b, []byte(terminal))
		env = "\t<key>LSEnvironment</key>\n\t<dict>\n\t\t<key>GO2TERMINAL_APP</key>\n\t\t<string>" + b.String() + "</string>\n\t</dict>\n"
	}
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleExecutable</key>
	<string>%[1]s</string>
	<key>CFBundleIdentifier</key>
	<string>%[2]s</string>
	<key>CFBundleName</key>
	<string>%[1]s</string>
	<key>CFBundlePackageType</key>
	<string>APPL</string>
	<key>CFBundleShortVersionString</key>
	<string>%[3]s</string>
	<key>LSUIElement</key>
	<true/>
	<key>NSAppleEventsUsageDescription</key>
	<string>读取 Finder 前台窗口的目录，以便在该目录打开终端。</string>
%[4]s</dict>
</plist>
`, appName, bundleID, version, env)
}
