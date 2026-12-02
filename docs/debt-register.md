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

The entries below were written on 2026-12-01 and 2026-12-02 from PLAN.md, README.md, TRY-IT.md, the
git history and GitHub's settings. Where none of those says something, the field says so rather than
guessing. Each one ends with **What Diego would do** (or set): none of them can be paid from a
session, and that part is the exact thing wanted.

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

One thing the history adds: commit `d05ae6a` (2026-11-29) says macOS draws no menu item bitmap,
"checked with a bare Wails tray". So a bare Wails tray has been looked at on a Mac; on which machine
is not recorded, and ccswitch itself is still recorded as never run on one.

**The trigger.** A Mac is available, or somebody reports having run the macOS zip.

**Estimated cost to pay.** Not estimated anywhere in the repository.

**What Diego would do.** Say whether the Mac behind `d05ae6a` can run the `-macos` zip. If it can:
unzip a release there, run `ccswitch check`, then `ccswitch add` and `ccswitch use` with a second
account, start `ccswitch-app`, and note for each item in "What was deferred" what happened. That is
a run on a real login, so it goes in the [runbook](runbook.md) and its answers into PLAN V5.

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

**What Diego would do.** Run [TRY-IT.md](../TRY-IT.md) step 4 and say which account's percentage
moved. If the open session followed the switch, the README's "to be sure" sentence and PLAN V3 are
closed with that fact; if it kept its old account, the switch notification has to say so.

### Whether an inactive account's token refresh works is not recorded (PLAN V4)

| | |
| --- | --- |
| **Added** | 2026-11-09 in PLAN.md §6; written here 2026-12-02 |
| **Where** | `internal/core/poll.go` (`refresh`), `internal/adapters/usageapi` (`Refresh`, the endpoint in PLAN F4) |
| **Decided by** | Not recorded. PLAN.md §8 and TRY-IT.md list V4 as left after the 2026-11-09 run; `v0.1.0` was tagged the same day. |

**What was deferred.** Seeing the refresh endpoint answer for a real inactive account and return a
new refresh token. It is tested against `httptest` only; PLAN F4 says the call was known from Claude
Code's own flow and not exercised.

**Why it was the right call then.** An inactive account's access token is first due for a refresh
about 12 hours after it is added (TRY-IT.md), so it could not be seen on the day of the first run.

**What it costs while it stands.** If the refresh did not work, an inactive account would read
"unreadable" once its access token expired and be lost for good after 28 days (PLAN F2), and
auto-switch would have no target. The README says Windows is used daily, so the answer may already
be in the log on that machine, which no session reads.

**The trigger.** An inactive account reads "unreadable: login expired" without having been logged
out elsewhere; or the answer below.

**Estimated cost to pay.** Two commands, by the account owner.

**What Diego would do.** Count the two lines `refresh` writes to the log. The log holds no token but
it holds addresses, so only the counts are wanted:

```bash
grep -c "refreshed the tokens of" "$APPDATA/ccswitch/ccswitch.log"
grep -c "refresh of .* refused" "$APPDATA/ccswitch/ccswitch.log"
```

The first line is written only after the new tokens were saved to the vault
(`internal/core/poll.go`). A first count above zero, with those accounts still readable afterwards,
is the fact V4 asks for; the two numbers go into PLAN.md §6.

### `main` has no branch protection

| | |
| --- | --- |
| **Added** | 2026-12-02. The fact was read from GitHub on 2026-12-01 and again on 2026-12-02: `gh api repos/diegofal/ccswitch/branches/main/protection` answers 404 and `gh api repos/diegofal/ccswitch/rulesets` answers `[]`. |
| **Where** | The GitHub repository's settings; [working agreements](working-agreements.md) sections 2 and 3 |
| **Decided by** | Nobody yet. Until 2026-12-01 every change went straight to `main`, so there was no pull request to hold. It is here as a decision waiting for Diego, not one he took. |

**What was deferred.** Having GitHub itself refuse what the working agreements refuse: a merge with
a red `ci`, a merge commit on `main` (the agreements say rebase, `main` linear), a force-push to
`main`, deleting it.

**Why it was the right call then.** Not a call anybody made: see "Decided by".

**What it costs while it stands.** The rules hold only because a session follows them. The first two
pull requests show the gap. #1 and #2 (2026-12-02) both landed as merge commits. And #1 merged at
09:42:17Z while the `ci` run on its head (`2daf6f1`, run 46851609991) was still going; that run
ended `failure` at 09:45:08Z with its macOS leg `cancelled` (Ubuntu and Windows passed), and the run
on the merge commit `cdcd7b9` then passed on all three. The repository is public, so a pull request
can also come from a fork.

**The trigger.** The next merge that lands red or as a merge commit; or the first pull request from
somebody else.

**Estimated cost to pay.** Two commands, then one pull request to see the checks listed as required.

**What Diego would set.** Classic branch protection on `main`:

| Setting | Value | Why |
| --- | --- | --- |
| Require a pull request before merging | on, 0 approvals | He is the only developer, and GitHub does not let an author approve their own pull request |
| Require status checks to pass | `ci (ubuntu-latest)`, `ci (windows-latest)`, `ci (macos-latest)` | The three check names `ci.yml` reports (read from the check runs on `934abf0`) |
| Require branches to be up to date | off | On would make two open pull requests run `ci` again in turn; his to turn on |
| Require linear history | on | The agreements' rebase rule; GitHub then refuses a merge commit |
| Do not allow bypassing the above (`enforce_admins`) | on | He is the owner: without it the protection binds nobody |
| Allow force pushes, allow deletions | off | The deny list stops a session; this stops everyone |

As commands. They were not run from a session: a repository setting is his, and it goes in the
[runbook](runbook.md) when it runs. The body's shape is from GitHub's REST reference ("Update branch
protection") and was not tried here.

```bash
GH_TOKEN=$(gh auth token --user diegofal) gh api -X PUT repos/diegofal/ccswitch/branches/main/protection --input - <<'JSON'
{
  "required_status_checks": {
    "strict": false,
    "contexts": ["ci (ubuntu-latest)", "ci (windows-latest)", "ci (macos-latest)"]
  },
  "enforce_admins": true,
  "required_pull_request_reviews": { "required_approving_review_count": 0 },
  "restrictions": null,
  "required_linear_history": true,
  "allow_force_pushes": false,
  "allow_deletions": false
}
JSON
GH_TOKEN=$(gh auth token --user diegofal) gh repo edit diegofal/ccswitch --enable-merge-commit=false --enable-squash-merge=false
```

The second command leaves rebase as the only merge button, which is what `vcs.mergeStyle` in
`.claude/zero.config.json` already says.

Two decisions inside it are his. Whether `code-review`, the commit status Zero's review posts on a
pull request's head (seen on `825909b`), becomes a fourth required check: GitHub would then refuse
an unreviewed merge, but what a recorded skip posts has to be read first. And whether every pull
request, a work-log one included, should wait for the three-OS `ci` run: `ci.yml` has no path
filter, so with the checks required it does.

---

## Paid

<!--
  Kept rather than deleted. A record of debt actually being paid is the thing that makes the team
  believe entries here are real and not a graveyard.
-->

_Nothing paid yet._
