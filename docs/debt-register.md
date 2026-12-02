# Technical debt register

<!--
  Installed by /zero (stage 2: memory) on 2026-12-01. Yours to edit; Zero updates never touch it.
-->

What was knowingly deferred on ccswitch, why, and what would make it urgent.

This is not a list of everything imperfect. It is a list of **decisions to defer**, made
deliberately, by someone, at a known time. If nobody decided it, it is not debt, it is just code
that could be better.

[PLAN.md](../PLAN.md) §6 stays the home of the verifications themselves (V1 to V6: what the fact
is and how to check it). An entry here is the decision to ship without one of them: what it costs
meanwhile and what would make it urgent. It links to the V number rather than restating it.

## Why this file exists

Debt that lives in people's heads is indistinguishable from debt nobody knows about. Written down,
it can be traded against new work honestly.

The field that does the real work is **the trigger**. Debt without a trigger accumulates forever,
because there is never a day when paying it is obviously more important than shipping. A trigger
turns it into a decision with a date attached.

## How entries move

Added when the decision to defer is made, in the same pull request as the shortcut. Moved to Paid
when paid, with the commit that paid it. Reviewed when its trigger fires, which is the only
scheduled event this file has.

Each entry takes this shape: a table with **Added**, **Where** and **Decided by**, then **What was
deferred**, **Why it was the right call then**, **What it costs while it stands**, **The trigger**
and **Estimated cost to pay**.

The two entries below were written on 2026-12-01 from PLAN.md, README.md and TRY-IT.md. Where one
of those pages does not say something, the field says so rather than guessing.

---

## Open

### macOS ships without ever having been run on a Mac (PLAN V5)

| | |
| --- | --- |
| **Added** | 2026-11-09 in PLAN.md §6; written here 2026-12-01 |
| **Where** | `internal/adapters/login` and `internal/adapters/vault` (the Keychain halves), `internal/adapters/keychainitem`, the tray on darwin, the `-macos` release zip |
| **Decided by** | PLAN.md §6: "Ships untested until a Mac is available". Who took that decision is not recorded there. |

**What was deferred.** Running ccswitch on a real Mac. The Keychain code is tested against a fake
`security` only. Not yet checked: the Keychain item names Claude Code uses, whether ccswitch's
writes stay readable by Claude Code, the menu bar icon, notifications from an unsigned app, and
Gatekeeper on a downloaded zip (README, "Known limits").

**Why it was the right call then.** No Mac was available (PLAN V5); the tray is still built for
darwin in CI so the code keeps compiling.

**What it costs while it stands.** The macOS zip of every release is published unproven, and the
README has to say so. A wrong Keychain item name there would mean a switch that does nothing or a
login Claude Code cannot read.

**The trigger.** A Mac is available, or somebody reports having run the macOS zip.

**Estimated cost to pay.** Not estimated anywhere in the repository.

### Whether an open Claude Code session follows a switch is unknown (PLAN V3)

| | |
| --- | --- |
| **Added** | 2026-11-09 in PLAN.md §6; written here 2026-12-01 |
| **Where** | The switch notification text and README "What a switch does"; [TRY-IT.md](../TRY-IT.md) step 4 is the check |
| **Decided by** | Not recorded. TRY-IT.md lists step 4 as left after the 2026-11-09 run; `v0.1.0` was tagged the same day. |

**What was deferred.** The test of which account serves a message sent in a session that was
already open when the switch happened.

**Why it was the right call then.** Not recorded. What the pages do show: the README tells the
user to start a new session or `claude --continue` to be sure, which is safe under either outcome.

**What it costs while it stands.** The README and the notification cannot say what an open session
does, and with auto-switch on, a session that keeps its old account keeps spending the limit the
switch was meant to leave.

**The trigger.** The next run of TRY-IT.md step 4 on the real login; or a report that usage moved on
the wrong account after a switch.

**Estimated cost to pay.** The check is one switch and one message with the account owner watching
(TRY-IT.md step 4). What it costs after that depends on the answer.

---

## Paid

<!--
  Kept rather than deleted. A record of debt actually being paid is the thing that makes the team
  believe entries here are real and not a graveyard.
-->

_Nothing paid yet._
