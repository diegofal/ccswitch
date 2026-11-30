package domain

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"
)

// CodexLogin is what a read of the Codex CLI's auth.json gives. It is used
// for one request and never stored: Codex owns the file and its tokens.
type CodexLogin struct {
	AccessToken, AccountID string
}

// ParseCodexLogin reads auth.json. ok is false when the file holds no
// ChatGPT login (an API key login has no plan limits to show).
func ParseCodexLogin(body []byte) (l CodexLogin, ok bool, err error) {
	var doc struct {
		Tokens *struct {
			AccessToken string `json:"access_token"`
			AccountID   string `json:"account_id"`
		} `json:"tokens"`
	}
	if err := json.Unmarshal(body, &doc); err != nil {
		return CodexLogin{}, false, fmt.Errorf("codex login: %w", err)
	}
	if doc.Tokens == nil || doc.Tokens.AccessToken == "" {
		return CodexLogin{}, false, nil
	}
	return CodexLogin{AccessToken: doc.Tokens.AccessToken, AccountID: doc.Tokens.AccountID}, true, nil
}

// CodexState is what the front ends show for the Codex login: its limits
// and the limit resets it can still spend.
type CodexState struct {
	Email, Plan  string
	Usage        Usage
	Resets       int       // limit resets available
	ResetExpires time.Time // when the first of them expires; zero when none does
	// A limit reset was spent at SpentAt, when the binding limit stood at
	// SpentPercent in the window ending at SpentWindow. Codex takes a while
	// to show a reset: a read with that window and no lower percent still
	// carries the numbers from before it. Zero when no reset waits to show.
	SpentAt, SpentWindow time.Time
	SpentPercent         float64
}

// ResetShowing reports whether a spent limit reset is still not visible in
// the limits: the read failed, or the binding limit is in the window the
// reset was spent on and no lower than it was then.
func (c CodexState) ResetShowing() bool {
	if c.SpentWindow.IsZero() {
		return false
	}
	b, ok := c.Usage.Binding()
	return c.Usage.Err != "" || (ok && b.ResetsAt.Equal(c.SpentWindow) && b.Percent >= c.SpentPercent)
}

// CodexSpentText says a spent reset is not visible yet: "limit reset used
// 12:18 · Codex still shows the numbers from before"; "" otherwise.
func CodexSpentText(c CodexState) string {
	if !c.ResetShowing() {
		return ""
	}
	return "limit reset used " + c.SpentAt.In(time.Local).Format("15:04") + " · Codex still shows the numbers from before"
}

// Name is how alerts and messages call the login: the same email may also
// be a Claude account.
func (c CodexState) Name() string {
	if c.Email == "" {
		return "Codex"
	}
	return "Codex " + c.Email
}

// The answers of the endpoint that spends a limit reset.
const (
	CodexResetDone     = "reset"
	CodexResetNothing  = "nothing_to_reset"
	CodexResetNoCredit = "no_credit"
	CodexResetUsed     = "already_redeemed"
)

type codexWindow struct {
	UsedPercent *float64 `json:"used_percent"`
	Seconds     *int64   `json:"limit_window_seconds"`
	ResetAt     *int64   `json:"reset_at"`
}

type codexRateLimit struct {
	Primary   *codexWindow `json:"primary_window"`
	Secondary *codexWindow `json:"secondary_window"`
}

// ParseCodexUsage reads Codex's usage endpoint: the plan's windows, the
// windows of any additional limit (named after it), and how many limit
// resets are available. The endpoint is undocumented, so a body without a
// complete window is an error, never a login at 0 %.
func ParseCodexUsage(body []byte, readAt time.Time) (CodexState, error) {
	var doc struct {
		Email      string          `json:"email"`
		Plan       string          `json:"plan_type"`
		RateLimit  *codexRateLimit `json:"rate_limit"`
		Additional []struct {
			Name      string          `json:"limit_name"`
			RateLimit *codexRateLimit `json:"rate_limit"`
		} `json:"additional_rate_limits"`
		Resets *struct {
			Available *int `json:"available_count"`
		} `json:"rate_limit_reset_credits"`
	}
	if err := json.Unmarshal(body, &doc); err != nil {
		return CodexState{}, fmt.Errorf("codex usage: %w", err)
	}
	if doc.RateLimit == nil {
		return CodexState{}, errors.New("codex usage: no rate_limit in the response")
	}
	c := CodexState{Email: doc.Email, Plan: doc.Plan, Usage: Usage{ReadAt: readAt}}
	add := func(rl *codexRateLimit, kind, scope string) error {
		for _, w := range []struct {
			name string
			win  *codexWindow
		}{{"primary_window", rl.Primary}, {"secondary_window", rl.Secondary}} {
			if w.win == nil {
				continue
			}
			l, err := w.win.limit(kind+"_"+w.name, scope)
			if err != nil {
				return fmt.Errorf("codex usage: %s %s: %w", kind, w.name, err)
			}
			c.Usage.Limits = append(c.Usage.Limits, l)
		}
		return nil
	}
	if err := add(doc.RateLimit, "codex", ""); err != nil {
		return CodexState{}, err
	}
	for _, a := range doc.Additional {
		if a.RateLimit == nil {
			continue
		}
		if err := add(a.RateLimit, "codex_"+a.Name, a.Name); err != nil {
			return CodexState{}, err
		}
	}
	if len(c.Usage.Limits) == 0 {
		return CodexState{}, errors.New("codex usage: no limit window in the response")
	}
	if doc.Resets != nil && doc.Resets.Available != nil {
		c.Resets = *doc.Resets.Available
	}
	return c, nil
}

// limit turns a window into a Limit. Every Codex window binds, so each is
// active. A window without reset_at is a limit without a window open.
func (w codexWindow) limit(kind, scope string) (Limit, error) {
	switch {
	case w.UsedPercent == nil:
		return Limit{}, errors.New("no used_percent")
	case w.Seconds == nil:
		return Limit{}, errors.New("no limit_window_seconds")
	}
	l := Limit{Kind: kind, Group: windowName(*w.Seconds), Scope: scope, Percent: *w.UsedPercent, Severity: "normal", Active: true}
	if w.ResetAt != nil && *w.ResetAt > 0 {
		l.ResetsAt = time.Unix(*w.ResetAt, 0).UTC()
	}
	return l, nil
}

// windowName names a window by its length: "weekly", "5-hour", "3-day".
func windowName(seconds int64) string {
	const hour, day = 3600, 24 * 3600
	switch {
	case seconds == 7*day:
		return "weekly"
	case seconds >= day && seconds%day == 0:
		return strconv.FormatInt(seconds/day, 10) + "-day"
	case seconds >= hour && seconds%hour == 0:
		return strconv.FormatInt(seconds/hour, 10) + "-hour"
	}
	return strconv.FormatInt(seconds/60, 10) + "-minute"
}

// CodexResetExpiry reads the list of limit resets and returns when the
// first available one expires; zero when none of them expires.
func CodexResetExpiry(body []byte) (time.Time, error) {
	var doc struct {
		Credits *[]struct {
			Status    string  `json:"status"`
			ExpiresAt *string `json:"expires_at"`
		} `json:"credits"`
	}
	if err := json.Unmarshal(body, &doc); err != nil {
		return time.Time{}, fmt.Errorf("codex limit resets: %w", err)
	}
	if doc.Credits == nil {
		return time.Time{}, errors.New("codex limit resets: no credits in the response")
	}
	var first time.Time
	for i, c := range *doc.Credits {
		if c.Status != "available" || c.ExpiresAt == nil {
			continue
		}
		t, err := time.Parse(time.RFC3339Nano, *c.ExpiresAt)
		if err != nil {
			return time.Time{}, fmt.Errorf("codex limit resets: credits[%d]: expires_at: %w", i, err)
		}
		if first.IsZero() || t.Before(first) {
			first = t
		}
	}
	return first, nil
}

// CodexResetsText is the limit resets as every front end writes them: "2
// limit resets available · first expires 12 Dec"; "" when there is none.
func CodexResetsText(c CodexState, now time.Time) string {
	if c.Resets <= 0 {
		return ""
	}
	s := strconv.Itoa(c.Resets) + " limit resets available"
	expires := "first expires "
	if c.Resets == 1 {
		s, expires = "1 limit reset available", "expires "
	}
	if !c.ResetExpires.IsZero() {
		s += " · " + expires + ResetText(c.ResetExpires, now)
	}
	return s
}

// CodexCanReset reports whether spending a limit reset is called for: one
// is available, a limit is at or over threshold on a readable read, and no
// reset already spent is still waiting to show in those numbers.
func CodexCanReset(c CodexState, threshold float64) bool {
	b, ok := c.Usage.Binding()
	return c.Resets > 0 && c.Usage.Err == "" && ok && b.Percent >= threshold && !c.ResetShowing()
}
