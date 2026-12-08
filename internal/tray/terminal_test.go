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
		name, args := TerminalCommand(c.goos, c.cli, c.cmd...)
		if name != c.name || !reflect.DeepEqual(args, c.args) {
			t.Errorf("TerminalCommand(%s, %q) =\n  %s %q\nwant\n  %s %q", c.goos, c.cli, name, args, c.name, c.args)
		}
	}
}
