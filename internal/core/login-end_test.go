package core_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/diegofal/ccswitch/internal/domain"
	"github.com/diegofal/ccswitch/internal/ports"
	"github.com/diegofal/ccswitch/internal/testkit"
)

// loginEnd is how long after t0 every testkit.FakeLogin ends.
const loginEnd = 28 * 24 * time.Hour

// endsAt returns l with its refreshTokenExpiresAt set to when.
func endsAt(t *testing.T, l domain.Login, when time.Time) domain.Login {
	t.Helper()
	var c map[string]json.RawMessage
	if err := json.Unmarshal(l.Credentials, &c); err != nil {
		t.Fatal(err)
	}
	c["refreshTokenExpiresAt"] = json.RawMessage(strconv.FormatInt(when.UnixMilli(), 10))
	b, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	l.Credentials = b
	return l
}

func TestEndedLoginIsNotAskedAndSaysLogInAgain(t *testing.T) {
	r := newRig(t, "a@x", "b@x")
	r.clock.T = t0.Add(loginEnd + time.Minute)

	st := r.mustNoError(r.sw.Poll(ctx, true))

	if len(r.usage.Calls) != 0 {
		t.Errorf("an ended login must not be asked: calls %v", r.usage.Calls)
	}
	for _, e := range []string{"a@x", "b@x"} {
		a := stateAccount(t, st, e)
		if a.Usage.Err != "login ended — log in again" {
			t.Errorf("%s usage = %+v", e, a.Usage)
		}
		if !a.LoginEndsAt.Equal(t0.Add(loginEnd)) {
			t.Errorf("%s LoginEndsAt = %v", e, a.LoginEndsAt)
		}
	}
}

func TestAnInactiveAccountWithoutARefreshTokenSaysLogInAgain(t *testing.T) {
	r := newRig(t, "a@x", "b@x")
	r.clock.T = t0.Add(13 * time.Hour) // b's access token has expired
	var c map[string]json.RawMessage
	if err := json.Unmarshal(r.vault.Accounts[1].Login.Credentials, &c); err != nil {
		t.Fatal(err)
	}
	delete(c, "refreshToken")
	r.vault.Accounts[1].Login.Credentials, _ = json.Marshal(c)

	st := r.mustNoError(r.sw.Poll(ctx, true))

	if u := stateAccount(t, st, "b@x").Usage; u.Err != "login ended — log in again" {
		t.Errorf("b usage = %+v", u)
	}
}

func TestLoginEndingWarnsThreeDaysAndOneDayAhead(t *testing.T) {
	r := newRig(t, "a@x", "b@x")
	r.clock.T = t0.Add(loginEnd - 3*24*time.Hour - time.Hour)
	r.mustNoError(r.sw.Poll(ctx, true))
	if n := r.sent("login ends"); n != 0 {
		t.Fatalf("warned before 3 days left: %v", r.notify.Sent)
	}

	r.clock.Advance(2 * time.Hour)
	r.mustNoError(r.sw.Poll(ctx, true))
	r.clock.Advance(time.Hour)
	r.mustNoError(r.sw.Poll(ctx, true))
	if n := r.sent("login ends in 2d 23h"); n != 2 {
		t.Errorf("want one 3-day warning per account: %v", r.notify.Sent)
	}

	r.clock.T = t0.Add(loginEnd - 12*time.Hour)
	r.mustNoError(r.sw.Poll(ctx, true))
	r.clock.Advance(time.Hour)
	r.mustNoError(r.sw.Poll(ctx, true))
	if n := r.sent("login ends in 12h"); n != 2 {
		t.Errorf("want one 1-day warning per account: %v", r.notify.Sent)
	}
	if n := r.sent("login ends"); n != 4 {
		t.Errorf("want 4 warnings in all: %v", r.notify.Sent)
	}
}

func TestAutoSwitchLeavesAnActiveAccountWhoseLoginEnded(t *testing.T) {
	r := newRig(t, "a@x", "b@x", "c@x")
	r.settings(func(s *domain.Settings) { s.Auto = true; s.AlertThresholds = nil })
	now := t0.Add(loginEnd + time.Minute)
	r.clock.T = now
	b := &r.vault.Accounts[1]
	b.Login = endsAt(t, b.Login, t0.Add(60*24*time.Hour))
	*b = withTokens(t, *b, domain.Tokens{Access: access("b@x"), Refresh: refresh("b@x"), ExpiresAt: now.Add(time.Hour)})

	st := r.mustNoError(r.sw.Poll(ctx, true))

	if st.Active != "b@x" {
		t.Fatalf("active %q, want b@x (c's login ended too); log %v", st.Active, r.log.Lines)
	}
	if r.sent("Switched to b@x · a@x's login has ended") != 1 {
		t.Errorf("sent %v", r.notify.Sent)
	}
}

func TestAutoSwitchSaysOnceWhenNoAccountIsLeftToTake(t *testing.T) {
	r := newRig(t, "a@x", "b@x")
	r.settings(func(s *domain.Settings) { s.Auto = true; s.AlertThresholds = nil })
	r.clock.T = t0.Add(loginEnd + time.Minute)

	r.mustNoError(r.sw.Poll(ctx, true))
	r.clock.Advance(2 * time.Minute)
	st := r.mustNoError(r.sw.Poll(ctx, false))

	if st.Active != "a@x" || len(r.login.Writes) != 0 {
		t.Errorf("active %q, writes %d", st.Active, len(r.login.Writes))
	}
	if n := r.sent("Active account's login has ended, no account to switch to: 1 stale or unreadable."); n != 1 {
		t.Errorf("sent %v", r.notify.Sent)
	}
}

func TestLogInAgainReplacesAnInactiveLogin(t *testing.T) {
	r := newRig(t, "a@x", "b@x")
	again := endsAt(t, testkit.FakeLogin("b@x"), t0.Add(60*24*time.Hour))
	var held bool
	r.loginLeaves(again, &held)

	st := r.mustNoError(r.sw.LogInAgain(ctx, "B@x"))

	if !slices.Contains(r.claude.Calls, "login "+r.scratchDirs[0]+" b@x") {
		t.Errorf("the login page must come with b's email: %v", r.claude.Calls)
	}
	if got := r.vaultAccount("b@x").LoginEndsAt(); !got.Equal(t0.Add(60 * 24 * time.Hour)) {
		t.Errorf("b ends %v", got)
	}
	if len(r.login.Writes) != 0 || st.Active != "a@x" {
		t.Errorf("an inactive account's new login must not touch Claude Code: writes %d", len(r.login.Writes))
	}
}

func TestLogInAgainOfTheActiveAccountReachesClaudeCode(t *testing.T) {
	r := newRig(t, "a@x", "b@x")
	again := endsAt(t, testkit.FakeLogin("a@x"), t0.Add(60*24*time.Hour))
	var held bool
	r.loginLeaves(again, &held)

	r.mustNoError(r.sw.LogInAgain(ctx, "a@x"))
	if len(r.login.Writes) != 1 || !bytes.Equal(r.login.Login.Credentials, again.Credentials) {
		t.Fatalf("the new login must be written to Claude Code: writes %d", len(r.login.Writes))
	}

	// The next poll must keep the new login, not capture the old one back.
	r.clock.Advance(2 * time.Minute)
	r.mustNoError(r.sw.Poll(ctx, true))
	if got := r.vaultAccount("a@x").LoginEndsAt(); !got.Equal(t0.Add(60 * 24 * time.Hour)) {
		t.Errorf("a ends %v after a poll: the old login came back", got)
	}
}

func TestLogInAgainRefusals(t *testing.T) {
	t.Run("another account logged in", func(t *testing.T) {
		r := newRig(t, "a@x", "b@x")
		var held bool
		r.loginLeaves(testkit.FakeLogin("c@x"), &held)
		before := len(r.vault.Accounts)

		st, err := r.sw.LogInAgain(ctx, "b@x")

		r.mustFail(st, err, "logged in as c@x, not b@x: nothing saved")
		if len(r.vault.Accounts) != before {
			t.Errorf("vault = %d accounts", len(r.vault.Accounts))
		}
	})
	t.Run("no such account", func(t *testing.T) {
		r := newRig(t, "a@x")
		var held bool
		r.loginLeaves(testkit.FakeLogin("z@x"), &held)
		st, err := r.sw.LogInAgain(ctx, "z@x")
		r.mustFail(st, err, "no account z@x")
	})
	t.Run("login fails", func(t *testing.T) {
		r := newRig(t, "a@x", "b@x")
		r.claude.LoginErr = errors.New("browser closed")
		st, err := r.sw.LogInAgain(ctx, "b@x")
		r.mustFail(st, err, "claude auth login")
	})
	t.Run("new login unreadable", func(t *testing.T) {
		r := newRig(t, "a@x", "b@x")
		var held bool
		bad := testkit.FakeLogin("b@x")
		bad.Profile = json.RawMessage(`{}`)
		r.loginLeaves(bad, &held)
		st, err := r.sw.LogInAgain(ctx, "b@x")
		if err == nil || !strings.Contains(err.Error(), "the new login") {
			t.Errorf("err = %v", err)
		}
		_ = st
	})
}

func TestNoWayBackToAnEndedLogin(t *testing.T) {
	r := newRig(t, "a@x", "b@x")
	r.settings(func(s *domain.Settings) { s.Auto = true; s.AlertThresholds = nil })
	now := t0.Add(loginEnd + time.Minute)
	r.clock.T = now
	b := &r.vault.Accounts[1]
	b.Login = endsAt(t, b.Login, t0.Add(60*24*time.Hour))
	*b = withTokens(t, *b, domain.Tokens{Access: access("b@x"), Refresh: refresh("b@x"), ExpiresAt: now.Add(time.Hour)})

	st := r.mustNoError(r.sw.Poll(ctx, true))
	if st.Active != "b@x" {
		t.Fatalf("active %q, want b@x", st.Active)
	}
	if st.Undo != nil {
		t.Errorf("an auto-switch off an ended login must offer no undo back to it: %+v", st.Undo)
	}
	st, err := r.sw.Switch(ctx, "a@x")
	r.mustFail(st, err, "the login of a@x ended")
	if len(r.login.Writes) != 1 {
		t.Errorf("the ended login must not be written to Claude Code: writes %d", len(r.login.Writes))
	}
}

func TestLogInAgainOfAnUnknownAccountOpensNoBrowser(t *testing.T) {
	r := newRig(t, "a@x")
	var held bool
	r.loginLeaves(testkit.FakeLogin("z@x"), &held)
	st, err := r.sw.LogInAgain(ctx, "z@x")
	r.mustFail(st, err, "no account z@x")
	if slices.ContainsFunc(r.claude.Calls, func(c string) bool { return strings.HasPrefix(c, "login ") }) {
		t.Errorf("the browser must not open for an account not in the vault: %v", r.claude.Calls)
	}
}

func TestARefusedLoginIsMarkedEnded(t *testing.T) {
	r := newRig(t, "a@x", "b@x")
	r.usage.Errs[access("b@x")] = ports.ErrUnauthorized
	r.usage.Errs[refresh("b@x")] = ports.ErrUnauthorized

	st := r.mustNoError(r.sw.Poll(ctx, true))

	if u := stateAccount(t, st, "b@x").Usage; !u.LoginEnded() {
		t.Errorf("a refused refresh must read as an ended login: %+v", u)
	}
}

// Claude Code leaves claudeAiOauth without tokens when the active login's
// refresh is refused (seen 2026-12-07): that is an ended login too.
func TestAnActiveLoginWithoutTokensReadsAsEnded(t *testing.T) {
	r := newRig(t, "a@x", "b@x")
	var c map[string]json.RawMessage
	if err := json.Unmarshal(r.login.Login.Credentials, &c); err != nil {
		t.Fatal(err)
	}
	delete(c, "accessToken")
	delete(c, "refreshToken")
	r.login.Login.Credentials, _ = json.Marshal(c)

	st := r.mustNoError(r.sw.Poll(ctx, true))

	if u := stateAccount(t, st, "a@x").Usage; !u.LoginEnded() {
		t.Errorf("a usage = %+v, want an ended login", u)
	}
}
