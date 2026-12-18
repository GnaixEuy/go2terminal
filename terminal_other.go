//go:build !darwin && !windows && !linux && !freebsd && !openbsd && !netbsd && !dragonfly

package main

import (
	"errors"
	"io"
	"os/exec"
	"runtime"
)

var finderDir func() (string, error)

var errUnsupportedOS = errors.New("当前操作系统暂不支持：" + runtime.GOOS)

func terminalCommand(app, dir string) (*exec.Cmd, error) { return nil, errUnsupportedOS }

func launch(cmd *exec.Cmd) error { return errUnsupportedOS }

func notify(msg string) error { return errUnsupportedOS }

func install(io.Writer, string) error { return errUnsupportedOS }

func uninstall(io.Writer) error { return errUnsupportedOS }
