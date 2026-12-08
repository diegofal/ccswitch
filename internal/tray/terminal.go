package tray

import (
	"fmt"
	"strings"
)

// TerminalCommand is the program and arguments that open a terminal window
// running `<cli> <args…>`, for `add` and `login <email>` (PLAN D3, D17): a
// login needs a browser step and a terminal the user can see, which the
// tray has not.
func TerminalCommand(goos, cli string, cmd ...string) (name string, args []string, err error) {
	switch goos {
	case "windows":
		// cmd parses start's arguments as a command line, so a character it
		// acts on would run something. The path is ours; the email comes
		// from the account's profile.
		for _, c := range cmd {
			if strings.ContainsAny(c, "&|<>^%\"()!") {
				return "", nil, fmt.Errorf("%q holds a character the Windows terminal would act on; run ccswitch %s in a terminal yourself", c, strings.Join(cmd, " "))
			}
		}
		return "cmd", append([]string{"/c", "start", "", cli}, cmd...), nil
	case "darwin":
		script := shellQuote(cli)
		for _, c := range cmd {
			script += " " + shellQuote(c)
		}
		return "osascript", []string{
			"-e", `tell application "Terminal" to do script ` + appleString(script),
			"-e", `tell application "Terminal" to activate`,
		}, nil
	}
	return "x-terminal-emulator", append([]string{"-e", cli}, cmd...), nil
}

// shellQuote quotes s for a POSIX shell.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// appleString is s as an AppleScript string literal.
func appleString(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}
