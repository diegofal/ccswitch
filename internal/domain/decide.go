package domain

import (
	"fmt"
	"strings"
	"time"
)

// Candidate is an account as the auto-switch sees it.
type Candidate struct {
	Email  string
	InPool bool
	Usage  Usage
	// LoginEnded: the login has ended (PLAN F2). An active account whose
	// login ended has left Claude Code logged out, so it is switched away
	// from whatever its usage says; a target whose login ended is never
	// picked.
	LoginEnded bool
}

// Decision is the auto-switch's answer; Reason is a short English sentence
// in every case, shown when nothing happens too.
type Decision struct {
	Switch bool
	To     string
	Reason string
}

// Decide is the auto-switch rule (PLAN D8). When the active account's
// binding limit is at or over threshold, switch to the in-pool account with
// fresh usage and the lowest binding percent under threshold (tie: the one
// whose binding limit resets first). The target is under the threshold by
// construction, so the rule cannot flap. An active account whose usage is
// unreadable or stale never triggers a switch: there is no fact to act on,
// unless its login has ended: then the best target is taken at any percent.
func Decide(active Candidate, others []Candidate, threshold float64, now time.Time, maxAge time.Duration) Decision {
	head, stay := activeHead(active, threshold, now, maxAge)
	if stay != "" {
		return Decision{Reason: stay}
	}
	s := scanTargets(active.Email, others, threshold, now, maxAge)
	switch {
	case s.best != nil:
		return Decision{Switch: true, To: s.best.Email, Reason: fmt.Sprintf("%s, switching to %s at %s %%.", head, s.best.Email, pct(s.bestLimit.Percent))}
	case s.seen == 0:
		return Decision{Reason: head + ", no other account."}
	}
	return Decision{Reason: fmt.Sprintf("%s, no account to switch to: %s.", head, s.why())}
}

// activeHead is why the active account should be left, or, when it should
// not, the reason it stays.
func activeHead(active Candidate, threshold float64, now time.Time, maxAge time.Duration) (head, stay string) {
	switch {
	case active.LoginEnded:
		return "Active account's login has ended", ""
	case active.Usage.Err != "":
		return "", "Active account usage is unreadable."
	case !active.Usage.Fresh(now, maxAge):
		return "", "Active account usage is stale."
	}
	cur, ok := active.Usage.Binding()
	if !ok {
		return "", "Active account has no active limit."
	}
	if cur.Percent < threshold {
		return "", fmt.Sprintf("Active account at %s %%, under threshold %s %%.", pct(cur.Percent), pct(threshold))
	}
	return fmt.Sprintf("Active account at %s %%", pct(cur.Percent)), ""
}

// targets is the outcome of looking at every other account: the best one,
// and why the rest were passed over.
type targets struct {
	best                               *Candidate
	bestLimit                          Limit
	seen, over, stale, outOfPool, none int
}

func scanTargets(activeEmail string, others []Candidate, threshold float64, now time.Time, maxAge time.Duration) targets {
	var s targets
	for i := range others {
		c := &others[i]
		if c.Email == activeEmail {
			continue
		}
		s.seen++
		if !c.InPool {
			s.outOfPool++
			continue
		}
		if c.LoginEnded || !c.Usage.Fresh(now, maxAge) {
			s.stale++
			continue
		}
		b, ok := c.Usage.Binding()
		switch {
		case !ok:
			s.none++
		case b.Percent >= threshold:
			s.over++
		case s.best == nil || b.Percent < s.bestLimit.Percent || (b.Percent == s.bestLimit.Percent && b.ResetsAt.Before(s.bestLimit.ResetsAt)):
			s.best, s.bestLimit = c, b
		}
	}
	return s
}

func (s targets) why() string {
	var why []string
	for _, n := range []struct {
		count int
		what  string
	}{{s.over, "over threshold"}, {s.stale, "stale or unreadable"}, {s.outOfPool, "out of pool"}, {s.none, "with no active limit"}} {
		if n.count > 0 {
			why = append(why, fmt.Sprintf("%d %s", n.count, n.what))
		}
	}
	return strings.Join(why, ", ")
}
