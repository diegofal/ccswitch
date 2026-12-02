# Working agreements

<!--
  The canonical rules for ccswitch. Installed by /zero on 2026-12-01 into the home of record
  (this repository); CLAUDE.md links here rather than restating any of it.

  This file is YOURS from the moment it lands. Edit it, argue with it, add to it. Zero
  updates never touch it.

  One home. Do not copy a rule into a repo, and do not summarize one: link. Copies drift, and a
  team running three versions of the same rule has no rule.

  Keep the zero:rule markers around each rule. They are invisible when rendered, and they are how a
  later /zero tells which rules this document already carries, so a rule the plugin adds afterwards
  can be proposed without rewriting a word of what is here. Edit the text between them freely.

  Rules declined at install, with the reason, are in .claude/zero.config.json under
  install.declinedRules: the four that need a tracker, because this repository has none.

  Read this before trusting section 3: until this install, every change here was committed to main
  and pushed, with no pull request (git history, and GitHub lists none). The pull request and review
  rules were adopted because the repository is on GitHub and they can apply; they are new practice
  here, not a description of the past. A person's sign-off before a merge was adopted with them on
  2026-12-01 and turned off by Diego on 2026-12-02 (section 3 says what a merge needs now).
-->

How work happens on ccswitch. These apply to everyone, and they apply identically whether a
person or an agent is doing the work. That symmetry matters: a rule that only binds the agent is a
rule the team does not actually believe.

[CLAUDE.md](../CLAUDE.md) links here and adds only what is true of this repository: its commands,
its hard rules about the real login, its pitfalls. If it disagrees with this file on how work
happens, this file wins and the other one is the bug.

---

## 1. The loop: understand, plan, build, verify

Every change runs these four steps, in this order. They get more expensive as you go, so the cheap
ones at the front are the ones worth doing properly: **an hour of the wrong understanding is a day
of the wrong code.**

<!-- zero:rule loop.understand since=0.1.0 section=1 -->
### Understand it before you touch git

Read the request *and* what it builds on: [PLAN.md](../PLAN.md) (section 2, the facts the design
rests on; section 3, the decisions; section 6, what is still unverified) and
[TRY-IT.md](../TRY-IT.md) for anything that touches the real login. There is no tracker, so the
request is the conversation. A plan's text is often older than the conversation around it, so when
they disagree the newer one usually wins.

Then **say the work back in plain language** before starting it: what actually gets built, what
belongs to someone else, what is still undecided. It costs two minutes against a day of building the
wrong thing.

Two answers end the loop here rather than continuing it, and both are cheap to miss:

- **The request is a question, not a work order.** Answer it and stop.
- **It has been overtaken.** A later commit resolved it differently, or the scope moved. Say so plainly
  and work from what is current rather than building the stale half.
<!-- /zero:rule -->

<!-- zero:rule loop.plan since=0.1.0 section=1 -->
### Plan before the first edit, and get an explicit go-ahead

A plan names:

- **The files that change, and the ones that do not.** Name the code you actually read to know that.
  "The engine already handles this, `parser.ts:114`" is a plan; "extend the engine" is a guess.
- **The tests that will prove it**, and at which layer.
- **What is deliberately out of scope**, and what owns it instead.
- **Every open decision, with a recommendation.** Split them: ask about the ones that change what
  gets built; decide the rest yourself and say what you decided, rather than making someone
  adjudicate a naming choice.

Reading code and writing the plan need no approval. **Writing code does**, and "start this" is not
that approval.
<!-- /zero:rule -->

<!-- zero:rule loop.build since=0.1.0 section=1 -->
### Build it, with the failing test first

The test is written and watched fail **before the implementation exists**, and you check it failed
for the reason you expected. A test that passes before the code exists is testing nothing, and you
will not find that out later. A test written afterwards proves the code does what it does, which is
a statement about nothing.

Then the smallest thing that passes, then clean up while it is green, which is the only moment
cleanup is cheap and safe.

**Never weaken a test to make it pass.** Loosening an assertion, adding a skip, widening a
tolerance: each converts a real failure into a silent one. If a test is genuinely wrong, fix it as
its own deliberate change and say what you changed and why.
<!-- /zero:rule -->

<!-- zero:rule loop.verify since=0.1.0 section=1 -->
### Verify, then close

A merge is not verification. Neither is a green pipeline, which ran against a different tree than
the merge produced.

Judge the result against **the plan that was agreed**, not against the diff. Recover the plan first:
read the diff first and you end up judging whether the code is good, which is a different and much
easier question than whether it is what was asked for.

Each acceptance criterion gets one of three verdicts, and the third is the one people collapse into
the first:

- **Proven.** You can name what proves it: a test you ran, output you observed, a row you checked.
- **Not delivered.**
- **Unproven.** Built, plausibly right, nothing demonstrates it.

Check scope in both directions. Less than agreed is a dropped criterion. **More than agreed** is an
unrequested refactor or a "while I was in here" fix, which was never reviewed against a plan and
widens the blast radius of a change somebody sized as small.
<!-- /zero:rule -->

---

## 2. The local gate: run what CI runs, before the pull request exists

<!-- zero:rule gate.local since=0.1.0 section=2 -->
The same checks CI requires, run here first. Not a lighter version of them.

The point is not saving CI minutes. A red run on an open pull request has already cost someone
else's attention. Catching it locally costs nobody anything.

```bash
task ci
```

`task ci` is the gate, and it is literally what CI runs (`.github/workflows/ci.yml` calls it on
Ubuntu, Windows and macOS): the format check, vet, golangci-lint, the tests with the coverage
gates, the architecture test and the build. The Go 1.26 toolchain has to be first on `PATH`
before it; the line for this PC is in [CLAUDE.md](../CLAUDE.md).

Three things worth knowing:

- **Read the workflow files rather than assuming.** Look for which checks are *required* as opposed
  to merely present, and whether they are **path-filtered**: a required check that skips on your
  paths reports success without having run, which looks identical to passing.
- **Read-only checks only.** A gate that rewrites files, a formatter in write mode, turns a check
  into an edit, and then the thing you tested is not the thing you have.
- **Match CI's environment where it matters.** CI runs the gate on three operating systems and this
  PC is one of them. A change to an OS-specific file (the macOS Keychain adapters, the Linux tray
  dependencies, the Windows DPAPI vault) is proven here only for Windows: say so, and read the other
  two legs of the CI run before calling it green.
- **Nothing on `main` is a required check today.** The `ci` workflow runs on every push to `main`
  and every pull request, and the branch has no protection or ruleset (read from GitHub on
  2026-12-01), so GitHub will merge a red pull request. The gate holds because it is run, not
  because anything refuses.

If something genuinely cannot run locally, say which check that is and that it remains unproven. Do
not report the gate as passed.
<!-- /zero:rule -->

---

## 3. Branch, change, pull request: one of each

<!-- zero:rule branch.one-each since=0.1.0 section=3 -->
One change, one branch, one pull request, cut from an up-to-date `origin/main`.
Naming: `<slug>`, a short kebab-case name for the change (there is no ticket id to carry).

`origin/main`, never a local copy. Local branches drift behind fast when several sessions
are landing work, and branching off a stale one produces missing files and conflicts that look like real
problems and waste an afternoon.

This repository uses **rebase** merges: `main` is kept linear (the work-package merge commits of
2026-11-09 are the exception, from before the first push). GitHub does not delete a merged branch
here by itself. Branches are deleted and any worktree removed in
the same session the pull request merges. Before removing anything, confirm nothing is lost: no
uncommitted changes, no unpushed commits (`git log @{u}..`), no stash you care about.
<!-- /zero:rule -->

<!-- zero:rule pr.review-before-merge since=0.94.184 section=3 -->
**Review before merge.** Nothing merges to `main` until its pull request's head commit
carries a recorded code review, or a skip with its reason. That is all a merge needs here: no
person's sign-off and no separate yes to the merge. Diego, the only developer and the approver named
in `.claude/rules/approvers.json`, decided this in session on 2026-12-02, for protected paths too;
the file keeps his name as who would sign if the sign-off is turned back on. A session on autopilot
goes from a passing review to the merge. It still stops for a release, an irreversible destructive
action, a stakeholder decision, and a review still failing at its round budget.
<!-- /zero:rule -->

<!-- zero:rule review.rounds-are-a-persons since=0.94.200 section=3 -->
**A review round past the budget is a person's to buy.** The review stops at its round budget and
names two ways on: one more round, or a recorded skip. An assistant never passes `--another-round` or
`--skip` itself, on the code review's rounds, the plan review's or a hand-run pass's: past the budget
it reports the series (the rounds, the findings, what each fix changed) and asks the person, in one
message, which of the two they want. Splitting the change is the third answer, and often the better
one.
<!-- /zero:rule -->

<!-- zero:rule branch.one-worktree since=0.4.0 section=3 -->
**One change, one worktree, never a `git checkout -b` or `git switch` in a shared checkout.** A
change is whatever you are about to commit.

A branch is cut with `git worktree add`, in its own directory, under `vcs.worktrees.root` in
`.claude/zero.config.json` (relative to the repository, its parent by default), in a folder named
to match the branch: `../ccswitch-<slug>`. Type the path itself:

```bash
git worktree add <the path> -b <branch> origin/main
```

Never inside the repository, `.claude/worktrees` included: the unattended policy refuses that
target, and a nested worktree is what `/zero check` reports as broken.

A second session sharing that `HEAD` loses its working tree the moment the first one switches
branches, and it loses it silently: the files simply become another change's, and its next commit
lands on a branch it never chose. This is about how many sessions share a working tree, not how big
the team is: one person running several agents in one clone is several sessions. The worktree is
what makes that safe, so it is the rule rather than a convenience.

Where changes reach `main` without a pull request, a finished branch is fast-forwarded in,
never merged by switching a checkout to `main`. Where `main` is checked out (the
main clone, usually), fast-forward it there: `git -C <that checkout> merge --ff-only <branch>`. Only a
fast-forward, so that checkout's branch does not change under anyone. Where it is checked out nowhere,
`git fetch . <branch>:main` does the same without a checkout; git refuses that form on a
branch that is checked out, which is the ordinary case, so it is the second form and not the first.
If `main` moved meanwhile, rebase the branch in its worktree and fast-forward again.

Cleanup is per change and across **every** repository it touched, in the session it merges, not the
one that notices later. Confirm the branch is in `main` first, then delete it with `-D`:
`git branch -d` measures against whatever the current checkout is on, which in a shared clone is
someone else's branch, and refuses a branch that is merged.

```bash
git merge-base --is-ancestor <branch> main && git worktree remove <the path> && git branch -D <branch>
```
<!-- /zero:rule -->

---

## 4. Verify before you assert, and ask before you act

<!-- zero:rule assert.verified since=0.1.0 section=4 -->
**Report only what you have checked.** Not what should work, not what the code appears to do.

- "The tests pass" means you ran them and watched them pass, in this working tree, now.
- "It is deployed" means you asserted the running version equals the intended commit. A green
  pipeline and a health endpoint returning 200 both survive a deploy that changed nothing.
- **A failed test is reported as a failure.** Never as "should work once X".

When you cannot verify something, say so explicitly and say what would be needed. An honest "I could
not check this" is worth more than a confident guess, because the guess is indistinguishable from
knowledge until it is expensive.
<!-- /zero:rule -->

<!-- zero:rule ask.reversibility since=0.1.0 section=4 -->
The line for asking is not difficulty, it is **reversibility and reach**:

- **A question is not a work order.** "Could we...?" gets an answer, not an unrequested change.
- **A merge asks for a recorded review, not for a yes.** The rule is in section 3 (review before
  merge). Green CI is never that review.
- **Every write to a shared surface gates separately.** The GitHub repository (a push to `main`, a
  tag, a release, a setting), a chat channel, and the real login on this machine, which every open
  Claude Code session shares. Approval for one write is not approval for the next, and a broad
  "close this out" authorizes the work and the draft, not the posting. One standing grant is an
  operation the config declares on the environment a merge deploys itself
  (`environments[].operations[]`, opened by `dev-operations` in the worker ceiling): idempotent,
  sending nothing outward, and named with the runbook that says so. The other is Terraform on the
  environments the config declares with `kind: "terraform"` (opened by `terraform-operations`):
  init, plan and apply in the declared shapes, plan before apply, its summary attached, never
  production. Nothing else on an environment a person promotes is pre-approved.
- **A denial is the guard working.** When something is blocked, hand it to a person. Never retry it,
  never route around it, never look for the variant the pattern misses. A blocked command reworded
  until it runs has turned every guardrail here into decoration.
<!-- /zero:rule -->

<!-- zero:rule ask.credentials-per-command since=0.94.117 section=4 -->
**Name the account on the command, not on the machine.** Where one machine holds more than one forge
account, the active one is a single machine-wide setting that every session shares, and another
session can switch it between your dry run and your write. Then a sign-off, a push or a merge runs as
whichever account was active last, or fails as the one that cannot see the repository. So a command
that writes to a forge carries its account itself, `GH_TOKEN=$(gh auth token --user <account>) gh ...`
or the same prefix on `git push`, rather than relying on `gh auth switch`. Switching is for a
person at a terminal, not for a session that shares the machine.
<!-- /zero:rule -->

---

## 5. Keep the record current, in the same change

<!-- zero:rule records.same-change since=0.1.0 section=5 -->
Documentation is part of the work. **A stale doc is a bug**, filed against whoever made it stale.

If a change makes any of these untrue, update it in the same pull request: a new or renamed
environment variable (`CCSWITCH_*`), a changed command or menu row (README), a different release or
CI flow, a setup step, a fact or a decision in PLAN.md, a hard rule or a pitfall in CLAUDE.md.

| Record | Holds | When |
| --- | --- | --- |
| `docs/work-log/<date>.md` | What happened, by day | A meaningful piece of work finishes |
| `docs/runbook.md` | Every release tag, every manual change to the GitHub repository, every run against the real login, and its outcome | The moment it runs |
| `CHANGELOG.md` | What changed and **why** | In the same PR as the change |
| `docs/debt-register.md` | What was knowingly deferred, and its trigger | When you decide to defer it |
<!-- /zero:rule -->

<!-- zero:rule records.changelog-is-record since=0.1.0 section=5 -->
**The changelog is the record; a PR body is not.** A PR body is written before review and nothing
requires it to still be true at merge. Review changes designs, and the fix lands in the same PR with
the body untouched. So when you write history from a merged change, read the changelog entry and the
merged code, and use the body for narrative only. The corollary for authors: when review changes
your design, update the changelog entry in the same PR.
<!-- /zero:rule -->

<!-- zero:rule records.debt-trigger since=0.1.0 section=5 -->
Debt without a **trigger** is not tracked debt, it is a wish. Name the condition that makes it
urgent.
<!-- /zero:rule -->

---

## 6. Data boundaries and secrets

<!-- zero:rule data.production since=0.1.0 section=6 -->
**Production data is not readable.** Not "do not paste it", do not look at it. The boundary is
access, not discretion, because a rule that depends on remembering to be careful fails on the day
somebody is busy.

ccswitch has no server and no customer database. Its production data is on the machine it runs on:
the live Claude Code login, the vault of the other accounts' tokens, and Codex's login. The file
names and the overrides that keep tests and test copies away from them are
[CLAUDE.md](../CLAUDE.md)'s hard rules, which are the home for the specifics.

Needs are met from synthetic data: the fakes in `internal/testkit`, the recorded responses with no
secret in them, the demo tray on made-up accounts, and temp folders behind the `CCSWITCH_*`
overrides (the `seed-test-data` skill). If a question genuinely needs the real login, it goes to
the account owner, who runs it and watches.

Note that a copy of the real `~/.claude` **is** the real login wearing a different name: it holds
the same tokens. A run on one happens only with the account owner watching, and the copy is deleted
afterwards.
<!-- /zero:rule -->

<!-- zero:rule data.secrets since=0.1.0 section=6 -->
**Secrets never land in the repository, a log, a fixture or a command line.** This product's
job is to hold tokens on the user's own machine, so the template's "tokens live in CI" does not fit
it: here the tokens live in the vault and in Claude Code's own files, and nowhere a session writes.
Development needs none of them: every port has a fake. CI holds no secret beyond the workflow's own
`github.token`, which the release job uses to publish. If you find yourself wanting a real token to
call an endpoint directly, the fake or the recorded response is missing and the answer is to build
it.
<!-- /zero:rule -->

---

## 7. Deploying and promoting

<!-- zero:rule deploy.sequence since=0.1.0 section=7 -->
One rung: **release**. A `v*` tag pushed to GitHub runs `.github/workflows/release.yml`, which runs
the whole CI matrix again and attaches one zip per OS to the GitHub release of that tag. Nothing
deploys on a merge, there is no server and no staging; the people who use a release download the
zip. It is fired by hand, through the `deploy-release` skill, and `verify-release` says what a
published release actually holds.

Whatever the ladder, the sequence does not change:

1. **Preflight.** Pull the base branch, run the full suite, stop if anything fails.
2. **Parity with the rung below.** There is no rung below a release, so parity here is the commit
   itself: the tag goes on a commit of `main` whose `ci` run on GitHub is green on all three
   operating systems, never on a commit CI has not seen.
3. **One explicit confirm, immediately before the irreversible step.** One, and adjacent to it: a
   confirm given before a long preflight was given about a different state of the world.
4. **Fire, then assert the version**, not the badge.
5. **Record it in the runbook.** Part of the deploy, not a follow-up.
<!-- /zero:rule -->

<!-- zero:rule deploy.red-default-branch since=0.3.0 section=7 -->
**A red default branch is not a failed release.** When CI fails on `main`, nothing was released and
the latest release is still the previous tag. No tag goes on a red commit: `release.yml` runs the
CI matrix first and publishes only if it passes, so a tag there produces a failed run and no zips.
Rerunning it is not the fix: `main` gets fixed or reverted first, and the tag goes on the fixed
commit.
<!-- /zero:rule -->

---

## 8. Every process claim traces to something committed here

<!-- zero:rule provenance since=0.1.0 section=8 -->
A rule, a workflow step or a named practice belongs in these documents **only if this team actually
does it**. If you cannot point at the commit, the doc or the practice it came from, it does not
ship, however good it sounds.

Borrowed process is the easiest thing in the world to absorb by accident: a methodology someone
read about, a vocabulary from another team's tooling, a step suggested because it appears in a
model's training data. It arrives sounding authoritative, gets written down, and from then on is
indistinguishable from something you decided.

The cost lands twice. A loop with a step nobody performs trains people to skip steps, and once
skipping is normal they skip the ones that mattered. And a process described to a customer that the
team does not follow is the most expensive kind of thing to be caught not doing.

The same test applies to anything extracted **out** of here into a framework, a deck or a template:
if a slide says you do it, a committed file here has to show it.
<!-- /zero:rule -->
