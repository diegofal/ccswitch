package cli_test

import (
	"strings"
	"testing"
	"time"

	"github.com/diegofal/ccswitch/internal/domain"
)

func codexAt(pct float64, resets int) domain.CodexState {
	c := domain.CodexState{Email: "dev@example.org", Plan: "prolite", Resets: resets, Usage: domain.Usage{
		ReadAt: t0, Limits: []domain.Limit{{Kind: "codex_primary_window", Group: "weekly", Percent: pct, Severity: "normal", ResetsAt: weeklyResets, Active: true}},
	}}
	if resets > 0 {
		c.ResetExpires = time.Date(2026, 12, 12, 22, 0, 0, 0, time.UTC)
	}
	return c
}

func (r *rig) giveCodex(st domain.CodexState) {
	r.codex.State, r.codex.Err = st, nil
}

func TestStatusShowsCodexAfterTheAccounts(t *testing.T) {
	r := newRig(t, "a@x.com")
	r.giveCodex(codexAt(100, 2))
	code, out, errOut := r.run("check")
	want := `* a@x.com · Max 20x
    weekly all models  ▓░░░░░░░░░    10%  resets in 2d 0h · Wed 09:00
  Codex · dev@example.org · prolite
    weekly  ▓▓▓▓▓▓▓▓▓▓   100%  resets in 2d 0h · Wed 09:00
    2 limit resets available · first expires 12 Dec · ` + "`ccswitch codex reset`" + ` uses one

Auto-switch off (would switch at 95 %)
Claude Code 2.1.300 · 2.1.319 available (` + "`ccswitch update`" + `)
`
	if code != 0 || errOut != "" {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
	if out != want {
		t.Errorf("status:\n%s\nwant:\n%s", out, want)
	}
}

func TestStatusCodexUnreadableAndWithoutResets(t *testing.T) {
	r := newRig(t, "a@x.com")
	r.store.State = domain.State{Codex: &domain.CodexState{Usage: domain.Usage{ReadAt: t0, Err: "login expired — run codex to renew it"}}, UpdatedAt: t0}
	if _, out, _ := r.run("status"); !strings.Contains(out, "  Codex\n    unreadable: login expired — run codex to renew it (tried 09:00)\n\n") {
		t.Errorf("status:\n%s", out)
	}
	c := codexAt(40, 0)
	r.store.State = domain.State{Codex: &c, UpdatedAt: t0}
	if _, out, _ := r.run("status"); strings.Contains(out, "limit reset") {
		t.Errorf("no reset to offer, yet:\n%s", out)
	}
}

func TestCodexReset(t *testing.T) {
	r := newRig(t, "a@x.com")
	r.giveCodex(codexAt(100, 2))
	after := codexAt(0, 1)
	r.codex.AfterReset = &after
	code, out, errOut := r.run("codex", "reset")
	if code != 0 || errOut != "" {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
	if !strings.Contains(out, "    weekly  ░░░░░░░░░░     0%  resets in 2d 0h · Wed 09:00\n    1 limit reset available · expires 12 Dec · ") {
		t.Errorf("status after the reset:\n%s", out)
	}
	if got := strings.Join(r.codex.Calls, " "); got != "usage reset usage" {
		t.Errorf("calls = %s", got)
	}
}

func TestCodexResetUnderTheThresholdNeedsForce(t *testing.T) {
	r := newRig(t, "a@x.com")
	r.giveCodex(codexAt(60, 2))
	code, _, errOut := r.run("codex", "reset")
	if code != 1 || !strings.Contains(errOut, "weekly limit at 60 %, under 95 %: no limit reset spent") {
		t.Errorf("code %d, stderr %q", code, errOut)
	}
	if code, _, errOut := r.run("codex", "reset", "--force"); code != 0 {
		t.Errorf("forced: code %d, stderr %q", code, errOut)
	}
	if got := strings.Join(r.codex.Calls, " "); got != "usage usage reset usage" {
		t.Errorf("calls = %s", got)
	}
}

func TestCodexUsageErrors(t *testing.T) {
	for _, args := range [][]string{{"codex"}, {"codex", "status"}, {"codex", "reset", "now"}, {"codex", "reset", "--force", "x"}, {"codex", "--force"}} {
		r := newRig(t, "a@x.com")
		code, out, errOut := r.run(args...)
		if code != 2 || out != "" || !strings.Contains(errOut, "codex takes reset or reset --force") {
			t.Errorf("%v: code %d, stdout %q, stderr %q", args, code, out, errOut)
		}
		if r.lock.Acquired != 0 || len(r.codex.Calls) != 0 {
			t.Errorf("%v: a usage error must run nothing", args)
		}
	}
}

func TestStatusSaysAResetIsNotShowingYet(t *testing.T) {
	r := newRig(t, "a@x.com")
	c := codexAt(100, 1)
	c.SpentAt, c.SpentWindow, c.SpentPercent = t0, weeklyResets, 100
	r.store.State = domain.State{Codex: &c, UpdatedAt: t0}
	_, out, _ := r.run("status")
	if !strings.Contains(out, "100%  resets in 2d 0h · Wed 09:00\n    limit reset used 09:00 · Codex still shows the numbers from before\n    1 limit reset available") {
		t.Errorf("status:\n%s", out)
	}
}
