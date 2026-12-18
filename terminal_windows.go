package main

import (
	"os/exec"
	"syscall"

	"github.com/electricbubble/go-toast"
)

var finderDir func() (string, error) // 仅 macOS 支持

const createNewConsole = 0x00000010

// terminalCommand 未指定时依次尝试 Windows Terminal、PowerShell 7、Windows PowerShell、cmd。
func terminalCommand(app, dir string) (*exec.Cmd, error) {
	candidates := []string{"wt.exe", "pwsh.exe", "powershell.exe", "cmd.exe"}
	if app != "" {
		candidates = []string{app}
	}

	var lastErr error
	for _, name := range candidates {
		path, err := exec.LookPath(name)
		if err != nil {
			lastErr = err
			continue
		}
		var cmd *exec.Cmd
		if isWindowsTerminal(path) {
			cmd = exec.Command(path, windowsTerminalArgs(dir)...)
		} else {
			// PowerShell / cmd 不带参数即为交互式，靠工作目录定位。
			cmd = exec.Command(path)
		}
		cmd.Dir = dir
		return cmd, nil
	}
	return nil, lastErr
}

// launch 让控制台类终端拥有独立窗口，且不等待其退出。
func launch(cmd *exec.Cmd) error {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNewConsole}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

func notify(msg string) error {
	return toast.Push(msg, toast.WithTitle(appName))
}
