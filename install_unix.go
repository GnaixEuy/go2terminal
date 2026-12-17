//go:build linux || freebsd || openbsd || netbsd || dragonfly

package main

import (
	"errors"
	"io"
)

var errNoInstall = errors.New("Linux 下无需安装：主流文件管理器已自带「在终端中打开」，也可把 go2terminal 放进 PATH 直接使用")

func install(io.Writer, string) error { return errNoInstall }

func uninstall(io.Writer) error { return errNoInstall }
