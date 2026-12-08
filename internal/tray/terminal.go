package tray

import "strings"

// TerminalCommand is the program and arguments that open a terminal window
// running `<cli> <args…>`, for `add` and `login <email>` (PLAN D3, D17): a
// login needs a browser step and a terminal the user can see, which the
// tray has not.
func TerminalCommand(goos, cli string, cmd ...string) (name string, args []string) {
	switch goos {
	case "windows":
		return "cmd", append([]string{"/c", "start", "", cli}, cmd...)
	case "darwin":
		script := shellQuote(cli)
		for _, c := range cmd {
			script += " " + shellQuote(c)
		}
		return "osascript", []string{
			"-e", `tell application "Terminal" to do script ` + appleString(script),
			"-e", `tell application "Terminal" to activate`,
		}
	}
	return "x-terminal-emulator", append([]string{"-e", cli}, cmd...)
}

// shellQuote quotes s for a POSIX shell.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// appleString is s as an AppleScript string literal.
func appleString(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}
