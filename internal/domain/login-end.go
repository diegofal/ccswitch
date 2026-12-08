package domain

import (
	"errors"
	"fmt"
	"time"
)

// ErrLoginEnded is the read of an account whose login has ended, or whose
// refresh token is refused or missing: only a new browser login brings it
// back (PLAN F2, D17).
var ErrLoginEnded = errors.New("login ended — log in again")

// LoginEnded reports whether the read failed because the login has ended
// (ErrLoginEnded), whatever date the login carries: the server may refuse
// a refresh token before it.
func (u Usage) LoginEnded() bool { return u.Err == ErrLoginEnded.Error() }

// A login ends a fixed time after the browser login (PLAN F2): refreshing it
// renews the access token, never that date. The only cure is to log in again,
// so the user is told ahead, twice.
var loginWarnings = []struct {
	before time.Duration
	tag    string
}{{3 * 24 * time.Hour, "3d"}, {24 * time.Hour, "1d"}}

// LoginWarnAhead is how long before its end a login is shown as ending, with
// "Log in again" beside it.
const LoginWarnAhead = 3 * 24 * time.Hour

// LoginEnded reports whether a login that ends at ends has ended at now. A
// zero ends (the login does not say) never ends.
func LoginEnded(ends, now time.Time) bool { return !ends.IsZero() && !now.Before(ends) }

// LoginEnding reports whether the login is shown as ending or ended: within
// LoginWarnAhead of ends, or past it.
func LoginEnding(ends, now time.Time) bool {
	return !ends.IsZero() && !now.Before(ends.Add(-LoginWarnAhead))
}

// LoginEndText is the line under an account whose login is ending:
// "login ends in 2d 12h · Wed 02:52", or "login ended Mon 09:55" after.
func LoginEndText(ends, now time.Time) string {
	if LoginEnded(ends, now) {
		return "login ended " + ResetText(ends, now) + " — log in again"
	}
	return "login ends " + ResetInText(ends, now)
}

// LoginEndAlerts are the "login ending" notifications for an account whose
// login ends at ends that are not in fired: one when 3 days are left, one
// when 1 day is. Each key carries ends as the reset time, so State.Prune
// forgets it once the login has ended and a new login gets new keys. None
// once the login has ended: the red account says it.
func LoginEndAlerts(email string, ends, now time.Time, fired map[string]bool) []Alert {
	if ends.IsZero() || LoginEnded(ends, now) {
		return nil
	}
	// Only the tightest warning due is sent: the 1-day one stands in for a
	// 3-day one never sent (ccswitch was not running then).
	tag := ""
	for _, w := range loginWarnings {
		if !now.Before(ends.Add(-w.before)) {
			tag = w.tag
		}
	}
	key := email + "|login-ends|" + ends.UTC().Round(time.Minute).Format(time.RFC3339) + "|" + tag
	if tag == "" || fired[key] {
		return nil
	}
	return []Alert{{Key: key, Email: email, Kind: "login", Threshold: -1,
		Message: fmt.Sprintf("%s: login ends %s. Log in again before then (tray: Log in again…, or ccswitch login %s), or the account stops working.",
			email, ResetInText(ends, now), email)}}
}
