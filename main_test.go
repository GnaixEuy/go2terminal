package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestResolveDir(t *testing.T) {
	tmp := t.TempDir()
	sub := filepath.Join(tmp, "with space")
	file := filepath.Join(sub, "a.txt")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}

	root, err := filepath.Abs("/") // Windows 上为 C:\
	if err != nil {
		t.Fatal(err)
	}

	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}

	cwd := func(d string) func() (string, error) { return func() (string, error) { return d, nil } }
	finderOK := func() (string, error) { return sub, nil }
	finderErr := func() (string, error) { return "", errors.New("no window") }

	tests := []struct {
		name    string
		opts    options
		getwd   func() (string, error)
		finder  func() (string, error)
		want    string
		wantErr string
	}{
		{name: "默认当前目录", getwd: cwd(tmp), finder: finderOK, want: tmp},
		{name: "显式目录优先", opts: options{path: sub}, getwd: cwd(tmp), finder: finderOK, want: sub},
		{name: "文件取所在目录", opts: options{path: file}, getwd: cwd(tmp), want: sub},
		{name: "cwd 为根目录时用 Finder", getwd: cwd("/"), finder: finderOK, want: sub},
		{name: "Finder 失败且 cwd 为根目录时退回主目录", getwd: cwd("/"), finder: finderErr, want: home},
		{name: "-finder 以外的 cwd 不调 Finder", getwd: cwd(tmp), finder: finderErr, want: tmp},
		{name: "-finder 强制使用", opts: options{finder: true}, getwd: cwd(tmp), finder: finderOK, want: sub},
		{name: "-finder 失败报错", opts: options{finder: true}, getwd: cwd(tmp), finder: finderErr, wantErr: "Finder"},
		{name: "-finder 非 macOS 报错", opts: options{finder: true}, getwd: cwd(tmp), wantErr: "仅支持 macOS"},
		{name: "非 macOS 根目录不调 Finder", getwd: cwd("/"), want: root},
		{name: "路径不存在", opts: options{path: filepath.Join(tmp, "nope")}, getwd: cwd(tmp), wantErr: "路径不可用"},
		{name: "获取 cwd 失败", getwd: func() (string, error) { return "", errors.New("boom") }, wantErr: "当前目录"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := resolveDir(tt.opts, tt.getwd, tt.finder)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err = %v, want containing %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseFlags(t *testing.T) {
	t.Setenv("GO2TERMINAL_APP", "FromEnv")

	opts, _, err := parseFlags([]string{"-n", "/tmp"}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if !opts.dryRun || opts.path != "/tmp" || opts.app != "FromEnv" {
		t.Fatalf("unexpected opts: %+v", opts)
	}

	opts, _, err = parseFlags([]string{"-t", "kitty"}, io.Discard)
	if err != nil || opts.app != "kitty" {
		t.Fatalf("flag should override env: %+v, %v", opts, err)
	}

	if _, _, err := parseFlags([]string{"a", "b"}, io.Discard); err == nil {
		t.Fatal("expected error for two paths")
	}
}

func TestLinuxTerminalArgs(t *testing.T) {
	dir := "/home/u/my dir"
	tests := map[string][]string{
		"/usr/bin/gnome-terminal": {"--working-directory=" + dir},
		"konsole":                 {"--workdir", dir},
		"kitty":                   {"--directory", dir},
		"wezterm":                 {"start", "--cwd", dir},
		"alacritty":               {"--working-directory=" + dir},
		"x-terminal-emulator":     nil,
		"xterm":                   nil,
	}
	for program, want := range tests {
		if got := linuxTerminalArgs(program, dir); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %q, want %q", program, got, want)
		}
	}
}

func TestWindowsTerminal(t *testing.T) {
	if got := windowsTerminalArgs(`C:\a;b`); !reflect.DeepEqual(got, []string{"-d", `C:\a\;b`}) {
		t.Fatalf("got %q", got)
	}
	for _, p := range []string{"wt", "wt.exe", `C:\Users\u\AppData\Local\Microsoft\WindowsApps\wt.exe`, "WT.EXE"} {
		if !isWindowsTerminal(p) {
			t.Errorf("%s should be Windows Terminal", p)
		}
	}
	if isWindowsTerminal("pwsh.exe") {
		t.Error("pwsh.exe is not Windows Terminal")
	}
}
