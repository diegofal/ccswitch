package tray

import (
	"reflect"
	"testing"
)

func TestTerminalCommand(t *testing.T) {
	cases := []struct {
		goos, cli string
		cmd       []string
		name      string
		args      []string
	}{
		// start's first quoted argument is the window title; "" keeps the
		// program path from being read as one.
		{"windows", `C:\Program Files\ccswitch\ccswitch.exe`, []string{"add"}, "cmd", []string{"/c", "start", "", `C:\Program Files\ccswitch\ccswitch.exe`, "add"}},
		{"windows", `C:\ccswitch.exe`, []string{"login", "a@example.com"}, "cmd", []string{"/c", "start", "", `C:\ccswitch.exe`, "login", "a@example.com"}},
		{"darwin", "/Applications/cc switch/ccswitch", []string{"add"}, "osascript", []string{
			"-e", `tell application "Terminal" to do script "'/Applications/cc switch/ccswitch' 'add'"`,
			"-e", `tell application "Terminal" to activate`}},
		{"darwin", `/tmp/it's "odd"\x/ccswitch`, []string{"login", "a@example.com"}, "osascript", []string{
			"-e", `tell application "Terminal" to do script "'/tmp/it'\\''s \"odd\"\\x/ccswitch' 'login' 'a@example.com'"`,
			"-e", `tell application "Terminal" to activate`}},
		{"linux", "/opt/cc switch/ccswitch", []string{"add"}, "x-terminal-emulator", []string{"-e", "/opt/cc switch/ccswitch", "add"}},
		{"freebsd", "/usr/local/bin/ccswitch", []string{"login", "a@example.com"}, "x-terminal-emulator", []string{"-e", "/usr/local/bin/ccswitch", "login", "a@example.com"}},
	}
	for _, c := range cases {
		name, args, err := TerminalCommand(c.goos, c.cli, c.cmd...)
		if err != nil {
			t.Errorf("TerminalCommand(%s, %q, %q): %v", c.goos, c.cli, c.cmd, err)
		}
		if name != c.name || !reflect.DeepEqual(args, c.args) {
			t.Errorf("TerminalCommand(%s, %q) =\n  %s %q\nwant\n  %s %q", c.goos, c.cli, name, args, c.name, c.args)
		}
	}
}

// cmd reads & | < > ^ and % in start's arguments, so an address holding one
// must never reach it.
func TestTerminalCommandRefusesWhatCmdWouldRun(t *testing.T) {
	for _, arg := range []string{"a&calc@example.com", "a|b@example.com", "a^b@example.com", "a%PATH%@example.com", `a"b@example.com`, "a<b@example.com", "a>b@example.com", "a(b)@example.com"} {
		if _, _, err := TerminalCommand("windows", `C:\ccswitch.exe`, "login", arg); err == nil {
			t.Errorf("%q: want an error", arg)
		}
	}
	if _, _, err := TerminalCommand("windows", `C:\ccswitch.exe`, "login", "first.last+tag@example.co.uk"); err != nil {
		t.Errorf("an ordinary address: %v", err)
	}
	if _, _, err := TerminalCommand("linux", "/ccswitch", "login", "a;b$(x)@example.com"); err == nil {
		t.Error("linux: an emulator may hand -e to a shell, so the same address must be refused")
	}
	if _, _, err := TerminalCommand("darwin", "/ccswitch", "login", "a&b@example.com"); err != nil {
		t.Errorf("darwin quotes its arguments: %v", err)
	}
}
