package core

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/diegofal/ccswitch/internal/domain"
	"github.com/diegofal/ccswitch/internal/ports"
)

var errNoCodex = errors.New("no Codex login on this computer")

// pollCodex is the Codex part of a poll: read the Codex login's limits when
// due (every PollActive; full = now) and post its alerts, the same ones an
// account gets. No Codex login means no Codex in the state.
func (sw *Switcher) pollCodex(s *session, full bool) {
	if sw.d.Codex == nil {
		return
	}
	var prev domain.Usage
	if c := s.st.Codex; c != nil {
		prev = c.Usage
		// A spent reset not showing yet is read on every poll.
		if !full && !c.ResetShowing() && !prev.ReadAt.IsZero() && s.now.Sub(prev.ReadAt) < s.set.PollActive {
			return
		}
	}
	sw.readCodex(s)
	c := s.st.Codex
	if c == nil {
		return
	}
	for _, al := range domain.Alerts(c.Name(), prev, c.Usage, s.set.AlertThresholds, s.st.Fired) {
		msg := al.Message
		if al.Threshold == 100 && c.Resets > 0 {
			msg += " · " + domain.CodexResetsText(*c, s.now)
		}
		sw.notifyOnce(s, al.Key, alertTitle(al), msg)
	}
	if al, ok := domain.UnreadableAlert(c.Name(), prev, c.Usage); ok {
		sw.d.Log.Printf("%s", al.Message)
		sw.notify(s, "Usage unreadable", al.Message)
	}
}

// readCodex reads the Codex login into the state. A failed read keeps who
// the login is and drops every number: none is shown as current. A spent
// reset stays noted until a read shows another window (or that window has
// ended by itself).
func (sw *Switcher) readCodex(s *session) {
	c, err := sw.d.Codex.Usage(s.ctx)
	if errors.Is(err, ports.ErrNoCodex) {
		s.st.Codex = nil
		return
	}
	if err != nil {
		c.Usage = domain.Unreadable(codexErr(err), s.now)
	} else {
		c.Usage.ReadAt = s.now
	}
	if prev := s.st.Codex; prev != nil {
		if err != nil {
			c.Email, c.Plan = prev.Email, prev.Plan
		}
		c.SpentAt, c.SpentWindow, c.SpentPercent = prev.SpentAt, prev.SpentWindow, prev.SpentPercent
	}
	if !c.ResetShowing() || !s.now.Before(c.SpentWindow) {
		c.SpentAt, c.SpentWindow, c.SpentPercent = time.Time{}, time.Time{}, 0
	}
	s.st.Codex = &c
}

// codexErr says what to do about a refused token: ccswitch never refreshes
// Codex's login, Codex does when it runs.
func codexErr(err error) error {
	if errors.Is(err, ports.ErrUnauthorized) {
		return errors.New("login expired — run codex to renew it")
	}
	return err
}

// codexResetAnswer is the error for every answer but "reset".
func codexResetAnswer(name, code string) error {
	switch code {
	case domain.CodexResetDone:
		return nil
	case domain.CodexResetNothing:
		return fmt.Errorf("%s: Codex says there is nothing to reset; no limit reset spent", name)
	case domain.CodexResetNoCredit:
		return fmt.Errorf("%s: Codex says no limit reset is available", name)
	case domain.CodexResetUsed:
		return fmt.Errorf("%s: Codex says that limit reset was already used", name)
	}
	return fmt.Errorf("%s: limit reset answered %q; check the limits", name, code)
}

// ResetCodex spends one of the Codex login's limit resets. It reads the
// limits first and, unless force, refuses while no limit is at or over the
// auto-switch threshold, or while a reset already spent has not shown in
// the limits yet: a reset is scarce and cannot be taken back.
func (sw *Switcher) ResetCodex(ctx context.Context, force bool) (domain.State, error) {
	return sw.run(ctx, func(s *session) error {
		if sw.d.Codex == nil {
			return errNoCodex
		}
		sw.readCodex(s)
		c := s.st.Codex
		switch {
		case c == nil:
			return errNoCodex
		case c.Usage.Err != "":
			return fmt.Errorf("%s: usage unreadable, no limit reset spent: %s", c.Name(), c.Usage.Err)
		case c.Resets <= 0:
			return fmt.Errorf("%s: no limit reset available", c.Name())
		case !force && c.ResetShowing():
			return fmt.Errorf("%s: %s; no second limit reset spent", c.Name(), domain.CodexSpentText(*c))
		case !force && !domain.CodexCanReset(*c, s.set.ThresholdPercent):
			b, _ := c.Usage.Binding()
			return fmt.Errorf("%s: %s limit at %s %%, under %s %%: no limit reset spent (`ccswitch codex reset --force` spends one anyway)",
				c.Name(), b.Label(), domain.PercentText(b.Percent), domain.PercentText(s.set.ThresholdPercent))
		}
		name := c.Name()
		window, _ := c.Usage.Binding()
		code, err := sw.d.Codex.Reset(s.ctx)
		if err != nil {
			return fmt.Errorf("%s: %w", name, codexErr(err))
		}
		if err := codexResetAnswer(name, code); err != nil {
			return err
		}
		sw.d.Log.Printf("%s: limit reset spent", name)
		// Codex answers the read that follows with the numbers from before
		// (seen 2026-11-30): note the window the reset was spent on, so they
		// are not taken for a limit still reached.
		s.st.Codex.SpentAt, s.st.Codex.SpentWindow, s.st.Codex.SpentPercent = s.now, window.ResetsAt, window.Percent
		sw.readCodex(s)
		left := "limits not read back yet"
		if c := s.st.Codex; c != nil && c.Usage.Err == "" {
			left = strconv.Itoa(c.Resets) + " left"
		}
		sw.notify(s, "Codex limit reset", name+": limit reset used · "+left)
		return nil
	})
}
