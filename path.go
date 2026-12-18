package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// resolveDir 决定在哪个目录打开终端：
//  1. 命令行显式传入的目录；
//  2. -finder，或在 macOS 上以 .app 形式启动（工作目录为 /）时，取 Finder 前台窗口目录；
//  3. 当前工作目录（以 .app 启动且读不到 Finder 目录时为主目录）。
//
// 传入的是文件时取其所在目录。finder 为 nil 表示当前平台不支持 Finder。
func resolveDir(opts options, getwd func() (string, error), finder func() (string, error)) (string, error) {
	dir := opts.path
	if dir == "" {
		cwd, err := getwd()
		if err != nil {
			return "", fmt.Errorf("获取当前目录失败：%w", err)
		}
		dir = cwd

		if opts.finder && finder == nil {
			return "", errors.New("-finder 仅支持 macOS")
		}
		if finder != nil && (opts.finder || cwd == "/") {
			fd, err := finder()
			switch {
			case err == nil:
				dir = fd
			case opts.finder:
				return "", fmt.Errorf("读取 Finder 当前目录失败：%w", err)
			case cwd == "/":
				// 自动模式下读取失败（如「最近使用」等虚拟位置），
				// 以 .app 启动时退回主目录，比根目录更有用。
				if home, err := os.UserHomeDir(); err == nil {
					dir = home
				}
			}
		}
	}

	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", fmt.Errorf("解析路径 %q 失败：%w", dir, err)
	}
	info, err := os.Stat(abs)
	if err != nil {
		return "", fmt.Errorf("路径不可用：%w", err)
	}
	if !info.IsDir() {
		abs = filepath.Dir(abs)
	}
	return abs, nil
}
