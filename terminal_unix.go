//go:build linux || freebsd || openbsd || netbsd || dragonfly

package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
)

var finderDir func() (string, error) // 仅 macOS 支持

// terminalCommand 依次尝试：-t 指定的程序、$TERMINAL、linuxTerminals 中第一个已安装的终端。
func terminalCommand(app, dir string) (*exec.Cmd, error) {
	candidates := linuxTerminals
	if app != "" {
		candidates = []string{app}
	} else if t := strings.TrimSpace(os.Getenv("TERMINAL")); t != "" {
		candidates = append([]string{t}, candidates...)
	}

	for _, name := range candidates {
		path, err := exec.LookPath(name)
		if err != nil {
			continue
		}
		cmd := exec.Command(path, linuxTerminalArgs(path, dir)...)
		cmd.Dir = dir // 未知终端靠工作目录生效
		return cmd, nil
	}
	if app != "" {
		return nil, fmt.Errorf("找不到终端程序 %q", app)
	}
	return nil, errors.New("没有找到可用的终端，请用 -t 或环境变量 GO2TERMINAL_APP 指定")
}

// launch 在新会话中启动终端，不等待其退出（xterm 等会阻塞到窗口关闭）。
func launch(cmd *exec.Cmd) error {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

func notify(msg string) error {
	path, err := exec.LookPath("notify-send")
	if err != nil {
		return err
	}
	return exec.Command(path, "-a", appName, appName, msg).Run()
}
