package core_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/diegofal/ccswitch/internal/core"
	"github.com/diegofal/ccswitch/internal/domain"
	"github.com/diegofal/ccswitch/internal/ports"
	"github.com/diegofal/ccswitch/internal/testkit"
)

var resetExpires = time.Date(2026, 12, 12, 22, 0, 0, 0, time.UTC)

func codexAt(pct float64, resets int) domain.CodexState {
	c := domain.CodexState{Email: "dev@example.org", Plan: "prolite", Resets: resets, Usage: domain.Usage{
		ReadAt: t0, Limits: []domain.Limit{{Kind: "codex_primary_window", Group: "weekly", Percent: pct, Severity: "normal", ResetsAt: weeklyResets, Active: true}},
	}}
	if resets > 0 {
		c.ResetExpires = resetExpires
	}
	return c
}

// withCodex rebuilds the rig's Switcher with a Codex login in that state.
func (r *rig) withCodex(st domain.CodexState) *testkit.FakeCodex {
	c := &testkit.FakeCodex{State: st, ResetCode: domain.CodexResetDone}
	r.deps.Codex = c
	r.sw = core.New(r.deps)
	return c
}

func TestPollReadsCodex(t *testing.T) {
	r := newRig(t, "a@x")
	r.withCodex(codexAt(40, 2))
	st := r.mustNoError(r.sw.Poll(ctx, false))
	c := st.Codex
	if c == nil || c.Email != "dev@example.org" || c.Resets != 2 || !c.ResetExpires.Equal(resetExpires) || !c.Usage.ReadAt.Equal(t0) {
		t.Fatalf("codex = %+v", c)
	}
	if l, _ := c.Usage.Binding(); l.Percent != 40 {
		t.Errorf("binding = %+v", l)
	}
	if len(r.notify.Sent) != 0 {
		t.Errorf("notifications at 40 %%: %v", r.notify.Sent)
	}
}

func TestPollWithoutCodex(t *testing.T) {
	r := newRig(t, "a@x")
	if st := r.mustNoError(r.sw.Poll(ctx, true)); st.Codex != nil {
		t.Errorf("no Codex port, yet codex = %+v", st.Codex)
	}
	c := r.withCodex(codexAt(40, 0))
	r.mustNoError(r.sw.Poll(ctx, true))
	c.Err = fmt.Errorf("auth.json: %w", ports.ErrNoCodex)
	st := r.mustNoError(r.sw.Poll(ctx, true))
	if st.Codex != nil || len(r.notify.Sent) != 0 {
		t.Errorf("after codex logout: codex = %+v, sent %v", st.Codex, r.notify.Sent)
	}
}

func TestPollReadsCodexOnlyWhenDue(t *testing.T) {
	r := newRig(t, "a@x")
	c := r.withCodex(codexAt(40, 0))
	r.mustNoError(r.sw.Poll(ctx, false))
	r.clock.Advance(time.Minute)
	r.mustNoError(r.sw.Poll(ctx, false))
	if len(c.Calls) != 1 {
		t.Errorf("read again after 1 min: %v", c.Calls)
	}
	r.mustNoError(r.sw.Poll(ctx, true))
	r.clock.Advance(domain.DefaultSettings().PollActive)
	r.mustNoError(r.sw.Poll(ctx, false))
	if len(c.Calls) != 3 {
		t.Errorf("calls = %v, want one per full poll and one when due", c.Calls)
	}
}

func TestCodexAlertsSayTheResetsOnce(t *testing.T) {
	r := newRig(t, "a@x")
	r.withCodex(codexAt(100, 2))
	r.mustNoError(r.sw.Poll(ctx, true))
	r.mustNoError(r.sw.Poll(ctx, true))
	want := "Limit reached: Codex dev@example.org: weekly limit reached (resets Wed 09:00) · 2 limit resets available · first expires 12 Dec"
	if r.sent(want) != 1 {
		t.Errorf("sent = %q, want once %q", r.notify.Sent, want)
	}
	if r.sent("Usage warning: Codex dev@example.org: weekly limit at 100 %") != 2 {
		t.Errorf("want the 80 and 95 %% warnings once each: %q", r.notify.Sent)
	}
}

func TestCodexAndTheSameEmailAccountAlertApart(t *testing.T) {
	r := newRig(t, "dev@example.org")
	r.usage.Usages[access("dev@example.org")] = usage(100)
	r.withCodex(codexAt(100, 0))
	r.mustNoError(r.sw.Poll(ctx, true))
	if r.sent("Limit reached: dev@example.org: weekly all models limit reached") != 1 || r.sent("Limit reached: Codex dev@example.org: weekly limit reached (resets Wed 09:00)") != 1 {
		t.Errorf("sent = %q", r.notify.Sent)
	}
}

func TestCodexUnreadableKeepsNoNumber(t *testing.T) {
	r := newRig(t, "a@x")
	c := r.withCodex(codexAt(40, 2))
	r.mustNoError(r.sw.Poll(ctx, true))
	c.Err = fmt.Errorf("codex usage: HTTP 401: %w", ports.ErrUnauthorized)
	st := r.mustNoError(r.sw.Poll(ctx, true))
	got := st.Codex
	if got == nil || got.Email != "dev@example.org" || got.Plan != "prolite" {
		t.Fatalf("codex = %+v, want the login kept", got)
	}
	if got.Usage.Err != "login expired — run codex to renew it" || len(got.Usage.Limits) != 0 || got.Resets != 0 || !got.ResetExpires.IsZero() {
		t.Errorf("unreadable codex = %+v", got)
	}
	r.mustNoError(r.sw.Poll(ctx, true))
	if r.sent("Usage unreadable: Codex dev@example.org: usage could not be read (login expired — run codex to renew it)") != 1 {
		t.Errorf("sent = %q, want the failure said once", r.notify.Sent)
	}
	c.Err = errors.New("codex usage: HTTP 500: boom")
	if st := r.mustNoError(r.sw.Poll(ctx, true)); st.Codex.Usage.Err != "codex usage: HTTP 500: boom" {
		t.Errorf("err = %q", st.Codex.Usage.Err)
	}
}

func TestResetCodexSpendsOneAndReadsBack(t *testing.T) {
	r := newRig(t, "a@x")
	c := r.withCodex(codexAt(100, 2))
	after := codexAt(0, 1)
	c.AfterReset = &after
	st := r.mustNoError(r.sw.ResetCodex(ctx, false))
	if got := strings.Join(c.Calls, " "); got != "usage reset usage" {
		t.Errorf("calls = %s", got)
	}
	if l, _ := st.Codex.Usage.Binding(); l.Percent != 0 || st.Codex.Resets != 1 {
		t.Errorf("codex after reset = %+v", st.Codex)
	}
	if r.sent("Codex limit reset: Codex dev@example.org: limit reset used · 1 left") != 1 {
		t.Errorf("sent = %q", r.notify.Sent)
	}
	if r.store.unlockedSaves != 0 {
		t.Error("state saved without the lock")
	}
}

func TestResetCodexRefusesUnderTheThresholdUnlessForced(t *testing.T) {
	r := newRig(t, "a@x")
	c := r.withCodex(codexAt(60, 2))
	st, err := r.sw.ResetCodex(ctx, false)
	r.mustFail(st, err, "Codex dev@example.org: weekly limit at 60 %, under 95 %: no limit reset spent")
	if got := strings.Join(c.Calls, " "); got != "usage" {
		t.Errorf("calls = %s: a reset was spent", got)
	}
	r.mustNoError(r.sw.ResetCodex(ctx, true))
	if got := strings.Join(c.Calls, " "); got != "usage usage reset usage" {
		t.Errorf("forced: calls = %s", got)
	}
}

func TestResetCodexRefusals(t *testing.T) {
	cases := []struct {
		name   string
		set    func(*rig) *testkit.FakeCodex
		want   string
		resets int // reset calls expected
	}{
		{"no codex port", func(*rig) *testkit.FakeCodex { return nil }, "no Codex login on this computer", 0},
		{"no codex login", func(r *rig) *testkit.FakeCodex {
			c := r.withCodex(codexAt(100, 2))
			c.Err = ports.ErrNoCodex
			return c
		}, "no Codex login on this computer", 0},
		{"unreadable", func(r *rig) *testkit.FakeCodex {
			c := r.withCodex(codexAt(100, 2))
			c.Err = errors.New("codex usage: HTTP 500")
			return c
		}, "usage unreadable, no limit reset spent: codex usage: HTTP 500", 0},
		{"none left", func(r *rig) *testkit.FakeCodex { return r.withCodex(codexAt(100, 0)) }, "no limit reset available", 0},
		{"request fails", func(r *rig) *testkit.FakeCodex {
			c := r.withCodex(codexAt(100, 2))
			c.ResetErr = fmt.Errorf("codex limit reset: HTTP 403: %w", ports.ErrUnauthorized)
			return c
		}, "login expired — run codex to renew it", 1},
		{"nothing to reset", func(r *rig) *testkit.FakeCodex {
			c := r.withCodex(codexAt(100, 2))
			c.ResetCode = domain.CodexResetNothing
			return c
		}, "nothing to reset; no limit reset spent", 1},
		{"no credit", func(r *rig) *testkit.FakeCodex {
			c := r.withCodex(codexAt(100, 2))
			c.ResetCode = domain.CodexResetNoCredit
			return c
		}, "Codex says no limit reset is available", 1},
		{"already used", func(r *rig) *testkit.FakeCodex {
			c := r.withCodex(codexAt(100, 2))
			c.ResetCode = domain.CodexResetUsed
			return c
		}, "already used", 1},
		{"unknown answer", func(r *rig) *testkit.FakeCodex {
			c := r.withCodex(codexAt(100, 2))
			c.ResetCode = "queued"
			return c
		}, `limit reset answered "queued"; check the limits`, 1},
	}
	for _, tc := range cases {
		r := newRig(t, "a@x")
		c := tc.set(r)
		st, err := r.sw.ResetCodex(ctx, false)
		r.mustFail(st, err, tc.want)
		if r.sent("Codex limit reset") != 0 {
			t.Errorf("%s: said a reset was used: %q", tc.name, r.notify.Sent)
		}
		if c == nil {
			continue
		}
		n := 0
		for _, call := range c.Calls {
			if call == "reset" {
				n++
			}
		}
		if n != tc.resets {
			t.Errorf("%s: %d reset calls, want %d", tc.name, n, tc.resets)
		}
	}
}

func TestResetCodexWhenTheReadBackFails(t *testing.T) {
	r := newRig(t, "a@x")
	c := r.withCodex(codexAt(100, 1))
	c.AfterReset = &domain.CodexState{}
	c.ResetCode = domain.CodexResetDone
	r.deps.Codex = failAfterReset{c}
	r.sw = core.New(r.deps)
	st := r.mustNoError(r.sw.ResetCodex(ctx, false))
	if st.Codex.Usage.Err == "" || st.Codex.Resets != 0 {
		t.Errorf("codex = %+v, want unreadable", st.Codex)
	}
	if r.sent("Codex limit reset: Codex dev@example.org: limit reset used · limits not read back yet") != 1 {
		t.Errorf("sent = %q", r.notify.Sent)
	}
}

// failAfterReset makes every read after a reset fail.
type failAfterReset struct{ *testkit.FakeCodex }

func (f failAfterReset) Reset(c context.Context) (string, error) {
	code, err := f.FakeCodex.Reset(c)
	f.Err = errors.New("codex usage: HTTP 502")
	return code, err
}
