// go2terminal 在指定目录（默认当前目录，macOS 从 Finder 启动时取 Finder 前台窗口目录）打开终端。
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

const appName = "go2terminal"

// version 由构建时 -ldflags "-X main.version=..." 注入。
var version = "dev"

type options struct {
	app    string // 指定终端程序，空表示自动选择
	dryRun bool   // 只打印将要执行的命令
	notify bool   // 成功时也发送系统通知
	finder bool   // macOS：强制使用 Finder 前台窗口目录
	path   string // 命令行传入的目录，空表示自动推断
}

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		if !errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(os.Stderr, appName+":", err)
			// 从 Finder/资源管理器启动时看不到终端输出，额外发一条系统通知。
			_ = notify(err.Error())
		}
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	if len(args) > 0 {
		switch args[0] {
		case "install":
			// 从 Finder/资源管理器启动时读不到 shell 中的环境变量，
			// 所以把 -t 指定的终端写进安装结果。
			fs := flag.NewFlagSet(appName+" install", flag.ContinueOnError)
			fs.SetOutput(stderr)
			app := fs.String("t", os.Getenv("GO2TERMINAL_APP"), "安装后默认使用的终端程序")
			if err := fs.Parse(args[1:]); err != nil {
				return err
			}
			return install(stdout, *app)
		case "uninstall":
			return uninstall(stdout)
		}
	}

	opts, showVersion, err := parseFlags(args, stderr)
	if err != nil {
		return err
	}
	if showVersion {
		fmt.Fprintln(stdout, appName, version)
		return nil
	}

	dir, err := resolveDir(opts, os.Getwd, finderDir)
	if err != nil {
		return err
	}

	cmd, err := terminalCommand(opts.app, dir)
	if err != nil {
		return err
	}
	if opts.dryRun {
		fmt.Fprintln(stdout, describe(cmd))
		return nil
	}
	if err := launch(cmd); err != nil {
		return fmt.Errorf("启动终端失败（%s）：%w", describe(cmd), err)
	}
	if opts.notify {
		_ = notify("已在终端打开：" + dir)
	}
	return nil
}

func parseFlags(args []string, stderr io.Writer) (options, bool, error) {
	var opts options
	var showVersion bool

	fs := flag.NewFlagSet(appName, flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&opts.app, "t", os.Getenv("GO2TERMINAL_APP"), "指定终端程序（也可用环境变量 GO2TERMINAL_APP）")
	fs.BoolVar(&opts.dryRun, "n", false, "只打印将要执行的命令，不真正打开终端")
	fs.BoolVar(&opts.notify, "notify", false, "打开成功后也发送系统通知")
	fs.BoolVar(&opts.finder, "finder", false, "macOS：使用 Finder 前台窗口的目录")
	fs.BoolVar(&showVersion, "v", false, "显示版本")
	fs.Usage = func() {
		fmt.Fprintf(stderr, `用法:
  %[1]s [选项] [目录]   在目录中打开终端（默认当前目录）
  %[1]s install [-t 终端]  安装到系统（macOS: ~/Applications/%[1]s.app；Windows: 右键菜单）
  %[1]s uninstall       卸载 install 安装的内容

选项:
`, appName)
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return opts, false, err
	}
	switch fs.NArg() {
	case 0:
	case 1:
		opts.path = fs.Arg(0)
	default:
		fs.Usage()
		return opts, false, fmt.Errorf("只能指定一个目录，收到 %d 个参数", fs.NArg())
	}
	return opts, showVersion, nil
}

// describe 把命令格式化成便于阅读和复制的一行。
func describe(cmd *exec.Cmd) string {
	parts := make([]string, 0, len(cmd.Args))
	for _, a := range cmd.Args {
		if a == "" || strings.ContainsAny(a, " \t\"'") {
			a = fmt.Sprintf("%q", a)
		}
		parts = append(parts, a)
	}
	s := strings.Join(parts, " ")
	if cmd.Dir != "" {
		s += fmt.Sprintf("  (工作目录: %s)", cmd.Dir)
	}
	return s
}
