package tray

import (
	"strings"
	"testing"
	"time"

	"github.com/diegofal/ccswitch/internal/domain"
)

func withCodex(c domain.CodexState) domain.State {
	st := twoAccounts()
	st.Accounts = st.Accounts[:1]
	st.Codex = &c
	return st
}

// codexPart is the menu between the accounts and the auto-switch row.
func codexPart(t *testing.T, st domain.State, now time.Time) string {
	t.Helper()
	got := dump(MenuModel(st, domain.DefaultSettings(), now, maxAge, UI{}))
	_, rest, ok := strings.Cut(got, "---\n")
	part, _, ok2 := strings.Cut(rest, "---\n[ ] Auto-switch")
	if !ok || !ok2 {
		t.Fatalf("no Codex part in\n%s", got)
	}
	return part
}

func TestMenuModelCodexReachedOffersTheReset(t *testing.T) {
	c := domain.CodexState{Email: "dev@example.org", Plan: "prolite", Resets: 2,
		ResetExpires: time.Date(2026, 12, 12, 22, 0, 0, 0, time.UTC),
		Usage:        read(t0, limit("weekly", "", 100, saturday))}
	want := `+ (dot alert) Codex · dev@example.org · prolite
+ (ring alert 100)     weekly  ▰▰▰▰▰▰▰▰▰▰  100 %  resets in 5d 6h · Sat 18:00
+     2 limit resets available · first expires 12 Dec
>     Reset limit now (uses 1) [codex-reset]
`
	if got := codexPart(t, withCodex(c), t0); got != want {
		t.Errorf("codex rows =\n%s\nwant\n%s", got, want)
	}
}

func TestMenuModelCodexResetOnlyWhenTheCoreWouldSpendIt(t *testing.T) {
	c := domain.CodexState{Email: "dev@example.org", Resets: 1, Usage: read(t0, limit("weekly", "", 60, saturday))}
	under := codexPart(t, withCodex(c), t0)
	if strings.Contains(under, ActCodex) || !strings.Contains(under, "+     1 limit reset available\n") {
		t.Errorf("at 60 %% the reset is shown as a fact, not offered:\n%s", under)
	}
	c.Usage = read(t0, limit("weekly", "", 100, saturday))
	if stale := codexPart(t, withCodex(c), t0.Add(2*maxAge)); strings.Contains(stale, ActCodex) || !strings.Contains(stale, "(as of 12:00)") {
		t.Errorf("an old read offers no reset:\n%s", stale)
	}
	c.Resets = 0
	if none := codexPart(t, withCodex(c), t0); strings.Contains(none, "limit reset") {
		t.Errorf("no reset left, yet:\n%s", none)
	}
}

func TestMenuModelCodexUnreadable(t *testing.T) {
	c := domain.CodexState{Usage: domain.Usage{ReadAt: t0, Err: "login expired — run codex to renew it"}}
	want := `+ (dot unreadable) Codex
+     unreadable: login expired — run codex to renew it
`
	if got := codexPart(t, withCodex(c), t0); got != want {
		t.Errorf("codex rows =\n%s\nwant\n%s", got, want)
	}
}

func TestMenuModelCodexAfterAResetOffersNoSecondOne(t *testing.T) {
	c := domain.CodexState{Email: "dev@example.org", Resets: 1, Usage: read(t0, limit("weekly", "", 100, saturday)),
		SpentAt: t0, SpentWindow: saturday, SpentPercent: 100}
	got := codexPart(t, withCodex(c), t0)
	if strings.Contains(got, ActCodex) || !strings.Contains(got, "+     limit reset used 12:00 · Codex still shows the numbers from before\n+     1 limit reset available\n") {
		t.Errorf("codex rows =\n%s", got)
	}
}

func TestMenuModelCodexResetRowIsOffWhileResetting(t *testing.T) {
	c := domain.CodexState{Email: "dev@example.org", Resets: 2, Usage: read(t0, limit("weekly", "", 100, saturday))}
	got := dump(MenuModel(withCodex(c), domain.DefaultSettings(), t0, maxAge, UI{Resetting: true}))
	if !strings.Contains(got, ">     Resetting limit… [codex-reset] (off)\n") || strings.Contains(got, "Reset limit now") {
		t.Errorf("menu =\n%s", got)
	}
}
