package cli

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/diegofal/ccswitch/internal/core"
	"github.com/diegofal/ccswitch/internal/domain"
)

const barWidth = 10

// writeStatus prints the state as a table, the active account first and
// the others soonest usable first (domain.ByAvailability):
//
//   - ana@example.com · Max 20x
//     weekly            ▓░░░░░░░░░    1%  resets Sat 18:00
//     home@example.net · Pro · not in the auto-switch pool
//     unreadable: login ended — log in again
//     log in again: ccswitch login home@example.net
//
// then the Codex login when there is one, the auto-switch setting, the Claude Code versions, the undo offer and,
// when lastError, the last operation's error. A read older than
// core.MaxAge carries "as of HH:MM" on every row, so an old number never
// reads as current.
func writeStatus(w *out, st domain.State, set domain.Settings, now time.Time, lastError bool) {
	if len(st.Accounts) == 0 {
		w.println("No accounts yet: `ccswitch check` captures the live login, `ccswitch add` adds another.")
	}
	var others []domain.AccountState
	for _, a := range st.Accounts {
		if a.Email == st.Active {
			writeAccount(w, a, true, set, now)
		} else {
			others = append(others, a)
		}
	}
	for _, a := range domain.ByAvailability(others, set.ThresholdPercent, now) {
		writeAccount(w, a, false, set, now)
	}
	if st.Codex != nil {
		writeCodex(w, *st.Codex, set, now)
	}
	w.println()
	if set.Auto {
		w.printf("Auto-switch on at %s %%\n", domain.PercentText(set.ThresholdPercent))
	} else {
		w.printf("Auto-switch off (would switch at %s %%)\n", domain.PercentText(set.ThresholdPercent))
	}
	w.println(versionsText(st))
	if u := st.Undo; u != nil && now.Before(u.Until) {
		w.printf("`ccswitch undo` switches back to %s until %s\n", u.From, clock(u.Until))
	}
	if lastError && st.LastError != "" {
		w.printf("Last error: %s\n", st.LastError)
	}
}

func writeAccount(w *out, a domain.AccountState, active bool, set domain.Settings, now time.Time) {
	head := []string{a.Email}
	if a.Plan != "" {
		head = append(head, a.Plan)
	}
	if !a.InPool {
		head = append(head, "not in the auto-switch pool")
	}
	marker := " "
	if active {
		marker = "*"
	}
	w.printf("%s %s\n", marker, strings.Join(head, " · "))

	if !domain.LoginEnded(a.LoginEndsAt, now) {
		writeUsage(w, a.Usage, set, now)
	}
	switch {
	case domain.LoginEnding(a.LoginEndsAt, now):
		w.printf("    %s: ccswitch login %s\n", domain.LoginEndText(a.LoginEndsAt, now), a.Email)
	case a.Usage.LoginEnded():
		w.printf("    log in again: ccswitch login %s\n", a.Email)
	}
}

// writeCodex prints the Codex login like an account, and under its limits
// the limit resets it can still spend.
func writeCodex(w *out, c domain.CodexState, set domain.Settings, now time.Time) {
	head := []string{"Codex"}
	for _, s := range []string{c.Email, c.Plan} {
		if s != "" {
			head = append(head, s)
		}
	}
	w.printf("  %s\n", strings.Join(head, " · "))
	writeUsage(w, c.Usage, set, now)
	if text := domain.CodexSpentText(c); text != "" {
		w.println("    " + text)
	}
	if text := domain.CodexResetsText(c, now); text != "" {
		w.printf("    %s · `ccswitch codex reset` uses one\n", text)
	}
}

func writeUsage(w *out, u domain.Usage, set domain.Settings, now time.Time) {
	switch {
	case u.Err != "":
		w.printf("    unreadable: %s (tried %s)\n", u.Err, clock(u.ReadAt))
		return
	case u.ReadAt.IsZero():
		w.println("    usage not read yet")
		return
	}
	width := 0
	for _, l := range u.Limits {
		width = max(width, utf8.RuneCountInString(l.Label()))
	}
	if len(u.Limits) == 0 {
		w.println("    no limit in the response")
	}
	stale := ""
	if !u.Fresh(now, core.MaxAge(set)) {
		stale = "  as of " + clock(u.ReadAt)
	}
	for _, l := range u.Limits {
		w.printf("    %-*s  %s %5s%%  resets %s%s\n", width, l.Label(),
			domain.BarText(l.Percent, barWidth), domain.PercentText(l.Percent), domain.ResetInText(l.ResetsAt, now), stale)
	}
}

func versionsText(st domain.State) string {
	if st.Installed == "" {
		return "Claude Code version not read yet"
	}
	s := "Claude Code " + st.Installed
	if st.Latest == "" {
		return s
	}
	if c, err := domain.CompareVersion(st.Installed, st.Latest); err == nil && c < 0 {
		return s + " · " + st.Latest + " available (`ccswitch update`)"
	}
	return s + " (latest)"
}

func clock(t time.Time) string { return t.In(time.Local).Format("15:04") }
