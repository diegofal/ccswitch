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
	if goos != "darwin" {
		// cmd parses start's arguments as a command line, and a terminal
		// emulator may hand -e to a shell, so only plain characters pass. The
		// path is ours; an email comes from the account's profile. macOS
		// quotes every argument below.
		for _, c := range cmd {
			if strings.TrimFunc(c, plain) != "" {
				return "", nil, fmt.Errorf("%q holds a character a terminal could act on; run ccswitch %s in a terminal yourself", c, strings.Join(cmd, " "))
			}
		}
	}
	switch goos {
	case "windows":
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

// plain is a character no shell or cmd acts on.
func plain(r rune) bool {
	return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("@.-_+", r)
}

// shellQuote quotes s for a POSIX shell.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// appleString is s as an AppleScript string literal.
func appleString(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}
