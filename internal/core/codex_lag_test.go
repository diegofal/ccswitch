package core_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/diegofal/ccswitch/internal/domain"
)

// Seen 2026-11-30: the read right after a reset still answers 100 % in the
// old window; the reset shows a little later, in a new window.
func TestResetCodexWhileCodexStillShowsTheOldNumbers(t *testing.T) {
	r := newRig(t, "a@x")
	c := r.withCodex(codexAt(100, 2))
	lagging := codexAt(100, 1)
	c.AfterReset = &lagging

	st := r.mustNoError(r.sw.ResetCodex(ctx, false))
	got := st.Codex
	if !got.ResetShowing() || !got.SpentAt.Equal(t0) || !got.SpentWindow.Equal(weeklyResets) || got.SpentPercent != 100 {
		t.Fatalf("codex after the reset = %+v, want the spent reset noted", got)
	}
	if domain.CodexCanReset(*got, 95) {
		t.Error("a second reset is offered on the numbers from before the first")
	}
	if want := "limit reset used 09:00 · Codex still shows the numbers from before"; domain.CodexSpentText(*got) != want {
		t.Errorf("text = %q, want %q", domain.CodexSpentText(*got), want)
	}

	st, err := r.sw.ResetCodex(ctx, false)
	r.mustFail(st, err, "Codex still shows the numbers from before; no second limit reset spent")
	if n := strings.Count(strings.Join(c.Calls, " "), "reset"); n != 1 {
		t.Errorf("%d resets spent, want 1: %v", n, c.Calls)
	}

	// Not due by the interval, yet read: a reset is waiting to show.
	r.clock.Advance(10 * time.Second)
	before := len(c.Calls)
	st = r.mustNoError(r.sw.Poll(ctx, false))
	if len(c.Calls) != before+1 || !st.Codex.ResetShowing() {
		t.Errorf("calls %v, codex %+v: want a read and the reset still noted", c.Calls[before:], st.Codex)
	}

	fresh := codexAt(0, 1)
	fresh.Usage.Limits[0].ResetsAt = t0.Add(7 * 24 * time.Hour)
	c.State = fresh
	r.clock.Advance(10 * time.Second)
	st = r.mustNoError(r.sw.Poll(ctx, false))
	if st.Codex.ResetShowing() || !st.Codex.SpentAt.IsZero() || !st.Codex.SpentWindow.IsZero() || st.Codex.SpentPercent != 0 {
		t.Errorf("codex once the reset shows = %+v, want nothing noted", st.Codex)
	}
	if l, _ := st.Codex.Usage.Binding(); l.Percent != 0 {
		t.Errorf("binding = %+v", l)
	}
}

func TestSpentResetIsForgottenWhenItsWindowEnds(t *testing.T) {
	r := newRig(t, "a@x")
	c := r.withCodex(codexAt(100, 2))
	lagging := codexAt(100, 1)
	c.AfterReset = &lagging
	r.mustNoError(r.sw.ResetCodex(ctx, false))
	r.clock.Advance(49 * time.Hour) // past weeklyResets
	if st := r.mustNoError(r.sw.Poll(ctx, true)); st.Codex.ResetShowing() || !st.Codex.SpentAt.IsZero() {
		t.Errorf("codex = %+v: the window the reset was spent on has ended", st.Codex)
	}
}

func TestSpentResetSurvivesAFailedRead(t *testing.T) {
	r := newRig(t, "a@x")
	c := r.withCodex(codexAt(100, 2))
	lagging := codexAt(100, 1)
	c.AfterReset = &lagging
	r.mustNoError(r.sw.ResetCodex(ctx, false))
	c.Err = errors.New("codex usage: HTTP 502")
	st := r.mustNoError(r.sw.Poll(ctx, true))
	if !st.Codex.ResetShowing() || !st.Codex.SpentWindow.Equal(weeklyResets) {
		t.Errorf("codex = %+v, want the spent reset still noted", st.Codex)
	}
	c.Err = nil
	if st := r.mustNoError(r.sw.Poll(ctx, true)); !st.Codex.ResetShowing() || domain.CodexCanReset(*st.Codex, 95) {
		t.Errorf("codex = %+v: the old numbers are back, no second reset", st.Codex)
	}
	// Forcing spends one anyway.
	r.mustNoError(r.sw.ResetCodex(ctx, true))
	if n := strings.Count(strings.Join(c.Calls, " "), "reset"); n != 2 {
		t.Errorf("%d resets spent, want 2 with force", n)
	}
}
