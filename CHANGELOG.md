# Changelog

<!--
  Installed by /zero (stage 2: memory) on 2026-12-01. Yours to edit; Zero updates never touch it.
-->

What changed in ccswitch, and **why**. The why is the part that has value in six months; the what is
recoverable from git.

## The rule that makes this worth keeping

**The changelog is the record. A pull request body is not.**

A PR body is written before review and nothing requires it to still be true at merge. Review changes
designs regularly, and the fix lands in the same PR with the body untouched. So when you write
history from a merged change, for a work log entry or a release, read the changelog entry and the
merged code. Use the PR body for narrative only.

The corollary for authors: **when review changes your design, update the changelog entry in the same
pull request.** That is the moment the record either becomes true or becomes a trap.

## How this relates to PLAN.md and to the release notes

[PLAN.md](PLAN.md) stays the home of the facts (§2) and the decisions (§3): an entry here says what
changed for the person using ccswitch and why, and points at the fact or decision rather than
restating it. The notes on a GitHub release are generated from commit subjects by `release.yml`;
they say what, never why.

History up to `v0.1.0` is in `git log` and PLAN.md §8; this file starts after it. The entries under
Unreleased that predate 2026-12-01 were written on that day from the commits' own messages.

## Format

Newest first. An entry belongs in the same pull request as the change it describes. Grouped by
release: "Unreleased" until a `v*` tag carries it, then moved under that tag and its date.

Mark anything that changes behaviour for someone already using ccswitch (a command, a menu row, a
file in the data folder, what a switch writes) as **Breaking**, and say what they have to do.

Each entry takes this shape:

- **What.** The change, in a sentence a reader outside this repository would understand.
- **Why.** The problem it solves, or the decision it implements. If a review changed the approach,
  the final approach is what is recorded.
- **Decisions.** Anything deliberately chosen against an alternative, with the reason.
- **Breaking.** What someone already using it must change, or "none".
- **Links.** The pull request or commit, and the PLAN.md fact or decision.

---

## Unreleased

### The version row follows the channel `claude update` installs from

**What.** The newest Claude Code version is read where `claude update` gets it: for a native install,
`downloads.claude.ai/claude-code-releases/<channel>`; for an npm install, the npm tag of that channel.
The channel is Claude Code's `autoUpdatesChannel` (`latest` unless set to `stable`), read on every check.

**Why.** ccswitch read npm's `latest` tag, which used to match the native installer. On 2026-12-10 it did
not: npm said 2.1.337, `claude update` had 2.1.341, and 2.1.339 was installed, so the tray said "up to
date" and offered no **Update now** (PLAN F6).

**Decisions.** Install method from `.claude.json` `installMethod`: only `"native"` reads downloads.claude.ai,
anything else (or no file) keeps reading npm, as before. An unknown channel or a settings file that is not
JSON is an error shown in the tray, not a guess. Managed settings, `downloadsMirrorUrl` and
`requiredMaximumVersion` are not read.

**Breaking.** None. A user on `stable` now sees the stable version instead of `latest`.

**Links.** Branch `release-channel`; PLAN F6, D10; `internal/adapters/releases` (was `npmreg`).

### Zero's review reads Go test files as tests

**What.** `.claude/rules/review-tiers.json` tells Zero's review that `*_test.go` files and `testdata/`
are tests; the other values are Zero's defaults written out.

**Why.** Zero's fix-round check knows JavaScript spellings only, so both fix rounds of the login-end
change were red with "no test" although each brought Go tests, and the merge needed a waiver.

**Decisions.** The defaults are written out rather than left implicit, so the file is the whole rule.

**Breaking.** None.

**Links.** The login-end change's review rounds (work log 2026-12-08).

### A login's end is said three days ahead, with "Log in again" one click away

**What.** Each account shows when its login ends once 3 days or less are left ("login ends in 2d 3h ·
Wed 02:52"), with a **Log in again…** row in the tray and `ccswitch login <email>` in the CLI; a
"Login ending" notification goes out at 3 days and at 1 day. Log in again opens the browser with the
email filled in and refuses a login of another account. Once a login has ended the account says "login
ended — log in again", is not asked any more, is never an auto-switch target, and when it is the
active one the auto-switch moves off it at any percent, offering no undo back to it; `ccswitch use`
refuses it. A token refresh refused with `400 invalid_grant` now reads as an ended login instead of an
HTTP error, and gets the same "Log in again…" even when the server refuses before the stored date.

**Why.** Two accounts broke on 2026-12-07 and 2026-12-08 although ccswitch refreshed them every 8 hours:
a login ends at `refreshTokenExpiresAt`, ~29 days after the browser login, and refreshing does not move
it (PLAN F2, corrected). The design assumed the opposite (D2 refreshed ahead of the date), so nothing
warned, and the only cure is a new login. Adding the active account again was also silently undone:
the new login went to the vault only and the next capture put the old live one back.

**Decisions.** Warn at 3 days and 1 day, not every poll; send only the tightest warning that is due.
The new login of the active account is written to Claude Code (only the three keys of hard rule 3); it
is a login the user just made, not a refresh, so hard rule 4 holds. Refreshing ahead of the end was
removed rather than kept "in case": it never extended anything. `scripts/vaultfacts.go` prints the
vault's dates without tokens, for the next time.

**Breaking.** None. `ccswitch add` is unchanged; `ccswitch login <email>` is new.

**Links.** PLAN F2, D2, D17; runbook 2026-12-08.

### The pages say where cgo is needed, that the repository is public, and that a zip prints its tag

**What.** Three statements in the documents were corrected against what was checked on 2026-12-02.
The tray needs cgo on Linux and macOS and is pure Go on Windows only; the CLI is pure Go on all
three (CLAUDE.md, PLAN F7). The repository is public, not private (PLAN §8, with a runbook entry).
The `ccswitch` in a release zip prints its tag for `ccswitch version`: run for the first time, on
the published `v0.1.0` Windows zip (runbook). The debt register gained an entry for PLAN V4 and one
for branch protection on `main`, and every entry now ends with what is wanted from Diego. The
`deploy-release` skill's commands run in order. One Go comment changed; no behaviour did.

**Why.** The install of 2026-12-01 wrote these down as contradictions or as "never recorded as run"
and left them. A page that contradicts the build config teaches whoever reads it to trust neither.

**Decisions.** `ci.yml` was the one that was right about cgo, so the documents changed and the
build did not. The repository's visibility and its settings were read, not changed: branch
protection is written in the debt register as the settings Diego would apply. PLAN §2 and §8 keep
their dated wording with the correction beside it rather than being rewritten.

**Breaking.** None.

**Links.** `docs/runbook.md` (the two entries dated 2026-12-02 and 2026-11-09 "The repository is
public"), `docs/debt-register.md`, PLAN F7 and §6.

### A merge no longer asks for a person's sign-off

**What.** A pull request merges on the recorded code review on its head (or a recorded skip), with
no sign-off and no separate yes to the merge. `.claude/rules/approvers.json` carries
`required: false` and `protected: false`; the working agreements (section 3), the operating model
and the onboarding page say the same. Nothing in `cmd/`, `internal/` or `scripts/` changed.

**Why.** Diego, the only developer and the named approver, decided it in session on 2026-12-02:
signing off his own pull requests and then saying "merge" added a wait and no second pair of eyes.

**Decisions.** The code review before a merge stays. Autopilot still stops for a release, an
irreversible destructive action, a stakeholder decision and a review still failing at its round
budget. The deny list and the worker ceiling are unchanged: a headless board worker still does not
merge. The approver's name stays in the file, as who would sign if the sign-off is turned back on.

**Breaking.** None for someone using ccswitch. For whoever works here: a passing review is followed
by the merge without a question.

**Links.** `docs/working-agreements.md` section 3, "Review before merge".

### Working agreements, records, gates, procedures and the operating model (Zero, all five stages)

**What.** The rules this repository works to now live in `docs/working-agreements.md`, reached from
`CLAUDE.md`, with four records beside them: a daily work log (`docs/work-log/`), this changelog, a
runbook (`docs/runbook.md`) and a debt register (`docs/debt-register.md`). `.claude/` holds the
config, a deny list, three skills (`deploy-release`, `verify-release`, `seed-test-data`), who signs
a merge off and what an unattended worker may do. Nothing in `cmd/`, `internal/` or `scripts/`
changed.

**Why.** More than one session works on this repository at a time (six lanes built it on
2026-11-09, and agent worktrees have been merged into `main` since), and what each needed to know
was in `CLAUDE.md` and in the conversation only.

**Decisions.** The four rules that need a tracker were declined: there is none
(`install.declinedRules`). The pull request, review and sign-off rules were adopted although every
change so far went straight to `main`: the repository is on GitHub, so they can apply. The rollback
rehearsal gate is off: there is no staging to rehearse on. `CLAUDE.md` kept everything it held; its
"red first" line now points at the agreements.

**Breaking.** For whoever works here: a change is now a branch in its own worktree and a pull
request, and `git switch` / `git checkout -b` are refused in a session.

**Links.** `.claude/zero.config.json`.

### Codex: its limits, its limit resets, and "Reset limit now"

**What.** The one Codex login on the computer gets a block of its own in the tray and in
`ccswitch status`: its limits, alerts like an account's, and the limit resets it can still spend.
"Reset limit now" in the tray and `ccswitch codex reset [--force]` spend one.

**Why.** Codex's limits were not visible beside Claude's, and a reset could only be spent from
inside Codex.

**Decisions.** Codex is shown, not switched: `auth.json` is read per request and never written, and
its token is never refreshed (PLAN D15). A reset is spent only by an explicit act on a fresh read,
and one just spent is noted until a read shows it, because the read right after still answers with
the numbers from before (PLAN D16). Claude Code's own limit resets are neither shown nor used: the
server answers ccswitch "ineligible: surface" (PLAN F9).

**Breaking.** None.

**Links.** `7fd3f9d`; PLAN F8, F9, D15, D16.

### Tray on macOS: colour as an emoji in the row title

**What.** On macOS each marked row of the tray menu starts with its level's emoji. Windows keeps the
bitmaps.

**Why.** macOS draws no menu item bitmap in the tray menu (checked with a bare Wails tray), so the
account dots and limit rings never showed and the menu had no colour at all.

**Decisions.** None recorded beyond the above.

**Breaking.** None.

**Links.** `d05ae6a`.

### Every limit is shown, not only the active one

**What.** The tray, `ccswitch status` and the status line show every `limits[]` row: "weekly all
models" next to "weekly Fable".

**Why.** The usage endpoint marks only the tightest row `is_active`. With one model's row at 92 %,
the all-models row (75 %) came back inactive and was hidden, so there was no number for a model that
has no row of its own and counts against all models.

**Decisions.** Alerts and the auto-switch still read the active rows only (PLAN D6).

**Breaking.** None.

**Links.** `d4e0d0d`; PLAN D6.
