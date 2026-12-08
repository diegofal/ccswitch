package domain_test

import (
	"testing"
	"time"

	"github.com/diegofal/ccswitch/internal/domain"
)

func TestLoginEndedAndEnding(t *testing.T) {
	ends := t0.Add(10 * 24 * time.Hour)
	cases := []struct {
		name          string
		ends, now     time.Time
		ended, ending bool
	}{
		{"unknown end", time.Time{}, t0, false, false},
		{"far off", ends, ends.Add(-3*24*time.Hour - time.Minute), false, false},
		{"3 days left", ends, ends.Add(-3 * 24 * time.Hour), false, true},
		{"a minute left", ends, ends.Add(-time.Minute), false, true},
		{"at the end", ends, ends, true, true},
		{"after", ends, ends.Add(time.Hour), true, true},
	}
	for _, c := range cases {
		if got := domain.LoginEnded(c.ends, c.now); got != c.ended {
			t.Errorf("%s: LoginEnded = %v", c.name, got)
		}
		if got := domain.LoginEnding(c.ends, c.now); got != c.ending {
			t.Errorf("%s: LoginEnding = %v", c.name, got)
		}
	}
}

func TestLoginEndText(t *testing.T) {
	ends := t0.Add(50 * time.Hour)
	if got := domain.LoginEndText(ends, t0); got != "login ends in 2d 2h · "+domain.ResetText(ends, t0) {
		t.Errorf("ending: %q", got)
	}
	after := ends.Add(time.Hour)
	if got := domain.LoginEndText(ends, after); got != "login ended "+domain.ResetText(ends, after)+" — log in again" {
		t.Errorf("ended: %q", got)
	}
}

func TestLoginEndAlerts(t *testing.T) {
	ends := t0.Add(10 * 24 * time.Hour)
	at := func(left time.Duration, fired map[string]bool) []domain.Alert {
		return domain.LoginEndAlerts("a@x", ends, ends.Add(-left), fired)
	}
	if got := domain.LoginEndAlerts("a@x", time.Time{}, t0, nil); got != nil {
		t.Errorf("unknown end: %v", got)
	}
	if got := at(4*24*time.Hour, nil); got != nil {
		t.Errorf("4 days left: %v", got)
	}
	three := at(2*24*time.Hour, nil)
	if len(three) != 1 || three[0].Kind != "login" || three[0].Email != "a@x" {
		t.Fatalf("2 days left: %v", three)
	}
	want := "a@x: login ends in 2d 0h · " + domain.ResetText(ends, ends.Add(-48*time.Hour)) +
		". Log in again before then (tray: Log in again…, or ccswitch login a@x), or the account stops working."
	if three[0].Message != want {
		t.Errorf("message %q, want %q", three[0].Message, want)
	}
	fired := map[string]bool{three[0].Key: true}
	if got := at(47*time.Hour, fired); got != nil {
		t.Errorf("3-day warning repeated: %v", got)
	}
	one := at(12*time.Hour, fired)
	if len(one) != 1 || one[0].Key == three[0].Key {
		t.Fatalf("12 hours left: %v", one)
	}
	fired[one[0].Key] = true
	if got := at(time.Hour, fired); got != nil {
		t.Errorf("1-day warning repeated: %v", got)
	}
	if got := at(12*time.Hour, nil); len(got) != 1 || got[0].Key != one[0].Key {
		t.Errorf("never warned before, 12 hours left: want only the 1-day warning, got %v", got)
	}
	if got := at(0, nil); got != nil {
		t.Errorf("ended: %v", got)
	}
	st := domain.State{Fired: fired}
	st.Prune(ends)
	if len(st.Fired) != 0 {
		t.Errorf("keys kept after the login ended: %v", st.Fired)
	}
}

func TestDecideLeavesAnEndedLogin(t *testing.T) {
	later := t0.Add(48 * time.Hour)
	active := cand("a@x", 10, later)
	active.LoginEnded = true
	b, c := cand("b@x", 60, later), cand("c@x", 20, later)
	c.LoginEnded = true

	d := domain.Decide(active, []domain.Candidate{active, b, c}, 95, t0, maxAge)
	if !d.Switch || d.To != "b@x" || d.Reason != "Active account's login has ended, switching to b@x at 60 %." {
		t.Errorf("decision = %+v", d)
	}
	d = domain.Decide(active, []domain.Candidate{active, c}, 95, t0, maxAge)
	if d.Switch || d.Reason != "Active account's login has ended, no account to switch to: 1 stale or unreadable." {
		t.Errorf("only ended targets: %+v", d)
	}
	d = domain.Decide(active, []domain.Candidate{active}, 95, t0, maxAge)
	if d.Switch || d.Reason != "Active account's login has ended, no other account." {
		t.Errorf("alone: %+v", d)
	}
}

func TestAccountLoginEndsAt(t *testing.T) {
	a := domain.Account{Login: domain.Login{Credentials: []byte(`{"refreshTokenExpiresAt":1767225600000}`)}}
	if got := a.LoginEndsAt(); !got.Equal(time.UnixMilli(1767225600000)) {
		t.Errorf("LoginEndsAt = %v", got)
	}
	for _, creds := range []string{`{}`, `{"refreshTokenExpiresAt":"soon"}`, `[]`} {
		a.Login.Credentials = []byte(creds)
		if got := a.LoginEndsAt(); !got.IsZero() {
			t.Errorf("%s: LoginEndsAt = %v, want zero", creds, got)
		}
	}
}

func TestUsageLoginEnded(t *testing.T) {
	if !domain.Unreadable(domain.ErrLoginEnded, t0).LoginEnded() {
		t.Error("ErrLoginEnded must read as an ended login")
	}
	if domain.Unreadable(nil, t0).LoginEnded() || (domain.Usage{}).LoginEnded() {
		t.Error("another failure, or a good read, is not an ended login")
	}
}
