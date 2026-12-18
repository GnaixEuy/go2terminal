package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// 右键菜单只写当前用户的注册表（HKCU），不需要管理员权限。
var contextMenuKeys = []string{
	`HKCU\Software\Classes\Directory\Background\shell\` + appName, // 文件夹空白处右键
	`HKCU\Software\Classes\Directory\shell\` + appName,            // 文件夹图标右键
}

func install(w io.Writer, terminal string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if exe, err = filepath.Abs(exe); err != nil {
		return err
	}
	command := fmt.Sprintf(`"%s" "%%V"`, exe)
	if terminal != "" {
		command = fmt.Sprintf(`"%s" -t "%s" "%%V"`, exe, terminal)
	}
	for _, key := range contextMenuKeys {
		steps := [][]string{
			{"add", key, "/ve", "/d", "在此处打开终端 (go2terminal)", "/f"},
			{"add", key, "/v", "Icon", "/d", exe, "/f"},
			{"add", key + `\command`, "/ve", "/d", command, "/f"},
		}
		for _, args := range steps {
			if err := reg(args...); err != nil {
				return err
			}
		}
	}
	fmt.Fprintf(w, "已添加右键菜单「在此处打开终端」，指向 %s\n移动该程序后需重新执行 install。Windows 11 中位于「显示更多选项」。\n", exe)
	return nil
}

func uninstall(w io.Writer) error {
	for _, key := range contextMenuKeys {
		if err := reg("query", key); err != nil {
			continue // 不存在
		}
		if err := reg("delete", key, "/f"); err != nil {
			return err
		}
	}
	fmt.Fprintln(w, "已移除右键菜单")
	return nil
}

func reg(args ...string) error {
	out, err := exec.Command("reg.exe", args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("reg %s 失败：%w：%s", strings.Join(args[:2], " "), err, strings.TrimSpace(string(out)))
	}
	return nil
}
