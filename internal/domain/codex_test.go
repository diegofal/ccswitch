package domain_test

import (
	"strings"
	"testing"
	"time"

	"github.com/diegofal/ccswitch/internal/domain"
	"github.com/diegofal/ccswitch/internal/testkit"
)

func TestParseCodexLogin(t *testing.T) {
	l, ok, err := domain.ParseCodexLogin([]byte(`{"auth_mode":"chatgpt","OPENAI_API_KEY":null,"tokens":{"id_token":"i","access_token":"fake-access","refresh_token":"r","account_id":"acct-1"}}`))
	if err != nil || !ok || l.AccessToken != "fake-access" || l.AccountID != "acct-1" {
		t.Errorf("chatgpt login = %+v, %v, %v", l, ok, err)
	}
	for _, body := range []string{`{"OPENAI_API_KEY":"sk-fake","tokens":null}`, `{"tokens":{"access_token":""}}`, `{}`} {
		if _, ok, err := domain.ParseCodexLogin([]byte(body)); ok || err != nil {
			t.Errorf("%s: ok %v, err %v; want no ChatGPT login and no error", body, ok, err)
		}
	}
	if _, _, err := domain.ParseCodexLogin([]byte(`not json`)); err == nil {
		t.Error("malformed auth.json: want an error")
	}
}

func TestParseCodexUsageFixture(t *testing.T) {
	c, err := domain.ParseCodexUsage(testkit.Fixture(t, "codex-usage-reached.json"), testkit.T0)
	if err != nil {
		t.Fatal(err)
	}
	if c.Email != "dev@example.org" || c.Plan != "prolite" || c.Resets != 2 || c.Name() != "Codex dev@example.org" {
		t.Errorf("login = %+v", c)
	}
	if len(c.Usage.Limits) != 1 {
		t.Fatalf("limits = %+v", c.Usage.Limits)
	}
	l := c.Usage.Limits[0]
	want := domain.Limit{Kind: "codex_primary_window", Group: "weekly", Percent: 100, Severity: "normal",
		ResetsAt: testkit.T0.Add(48 * time.Hour), Active: true}
	if l != want || l.Label() != "weekly" || !c.Usage.Reached() || !c.Usage.ReadAt.Equal(testkit.T0) {
		t.Errorf("limit = %+v (label %q), want %+v", l, l.Label(), want)
	}
}

func TestParseCodexUsageWindows(t *testing.T) {
	body := `{"rate_limit":{
		"primary_window":{"used_percent":12.5,"limit_window_seconds":18000,"reset_at":1794398400},
		"secondary_window":{"used_percent":40,"limit_window_seconds":604800,"reset_at":null}},
	 "additional_rate_limits":[
		{"limit_name":"Astra","metered_feature":"astra","rate_limit":{"primary_window":{"used_percent":7,"limit_window_seconds":259200,"reset_at":1794398400}}},
		{"limit_name":"Idle","metered_feature":"idle","rate_limit":null}],
	 "rate_limit_reset_credits":null}`
	c, err := domain.ParseCodexUsage([]byte(body), testkit.T0)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, l := range c.Usage.Limits {
		got = append(got, l.Kind+"|"+l.Label()+"|"+domain.PercentText(l.Percent))
		if !l.Active {
			t.Errorf("%s is not active: every Codex window binds", l.Kind)
		}
	}
	want := "codex_primary_window|5-hour|12.5 codex_secondary_window|weekly|40 codex_Astra_primary_window|3-day Astra|7"
	if strings.Join(got, " ") != want {
		t.Errorf("limits = %v, want %s", got, want)
	}
	if !c.Usage.Limits[1].ResetsAt.IsZero() {
		t.Error("a window with reset_at null has no reset time")
	}
	if c.Resets != 0 || c.Name() != "Codex" {
		t.Errorf("resets %d, name %q", c.Resets, c.Name())
	}
	if c, err := domain.ParseCodexUsage([]byte(`{"rate_limit":{"primary_window":{"used_percent":1,"limit_window_seconds":90}}}`), testkit.T0); err != nil || c.Usage.Limits[0].Group != "1-minute" {
		t.Errorf("90 s window = %+v, %v", c.Usage.Limits, err)
	}
}

func TestParseCodexUsageRejectsWhatItCannotRead(t *testing.T) {
	for body, want := range map[string]string{
		`nope`:              "codex usage",
		`{"email":"a@b.c"}`: "no rate_limit",
		`{"rate_limit":{}}`: "no limit window",
		`{"rate_limit":{"primary_window":{"limit_window_seconds":60}}}`:                                        "no used_percent",
		`{"rate_limit":{"primary_window":{"used_percent":1}}}`:                                                 "no limit_window_seconds",
		`{"rate_limit":{},"additional_rate_limits":[{"limit_name":"X","rate_limit":{"secondary_window":{}}}]}`: "codex_X secondary_window",
	} {
		if _, err := domain.ParseCodexUsage([]byte(body), testkit.T0); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: err = %v, want it to contain %q", body, err, want)
		}
	}
}

func TestCodexResetExpiry(t *testing.T) {
	got, err := domain.CodexResetExpiry(testkit.Fixture(t, "codex-reset-credits.json"))
	want := time.Date(2026, 12, 12, 22, 24, 43, 443276000, time.UTC)
	if err != nil || !got.Equal(want) {
		t.Errorf("first expiry = %v, %v; want %v (the redeemed one does not count)", got, err, want)
	}
	if got, err := domain.CodexResetExpiry([]byte(`{"credits":[{"status":"available","expires_at":null}]}`)); err != nil || !got.IsZero() {
		t.Errorf("a reset that never expires = %v, %v", got, err)
	}
	for _, body := range []string{`x`, `{}`, `{"credits":[{"status":"available","expires_at":"soon"}]}`} {
		if _, err := domain.CodexResetExpiry([]byte(body)); err == nil {
			t.Errorf("%s: want an error", body)
		}
	}
}

func TestCodexResetsText(t *testing.T) {
	now := testkit.T0
	dec := time.Date(2026, 12, 12, 22, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		st   domain.CodexState
		want string
	}{
		{domain.CodexState{}, ""},
		{domain.CodexState{Resets: 2, ResetExpires: dec}, "2 limit resets available · first expires 12 Dec"},
		{domain.CodexState{Resets: 1, ResetExpires: dec}, "1 limit reset available · expires 12 Dec"},
		{domain.CodexState{Resets: 3}, "3 limit resets available"},
	} {
		if got := domain.CodexResetsText(c.st, now); got != c.want {
			t.Errorf("%+v: %q, want %q", c.st, got, c.want)
		}
	}
}

func TestCodexCanReset(t *testing.T) {
	at := func(pct float64) domain.Usage {
		return domain.Usage{ReadAt: testkit.T0, Limits: []domain.Limit{{Kind: "codex_primary_window", Group: "weekly", Percent: pct, Active: true}}}
	}
	for _, c := range []struct {
		name string
		st   domain.CodexState
		want bool
	}{
		{"reached with a reset", domain.CodexState{Usage: at(100), Resets: 1}, true},
		{"at the threshold", domain.CodexState{Usage: at(95), Resets: 1}, true},
		{"under the threshold", domain.CodexState{Usage: at(94), Resets: 2}, false},
		{"no reset left", domain.CodexState{Usage: at(100)}, false},
		{"unreadable", domain.CodexState{Usage: domain.Usage{ReadAt: testkit.T0, Err: "boom"}, Resets: 1}, false},
	} {
		if got := domain.CodexCanReset(c.st, 95); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}
