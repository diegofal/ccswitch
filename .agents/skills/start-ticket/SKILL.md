---
name: start-ticket
description: "Start work on a ticket: read it, explain it back, move it to the active status, create the per-ticket worktree from the base branch, decide up front whether the ticket id goes in the PR title, agree a plan before writing any code, and record the effort estimate on the ticket. `--plan` stops at the plan and takes nothing (no move, assignee, estimate or comment) until the go-ahead to build, except what `--estimate` (the plan's estimate) and `--acceptance` (the criteria) ask it to post once the plan review passes; a plain start takes over a plan already made. Use when asked to \"start ABC-123\", \"pick up this ticket\", \"work on ABC-123\", \"make a worktree for this\", \"estimate this ticket\", or when beginning any change that will become a pull request."
---

# Start a ticket

The daily loop. Six steps, and the one that is expensive to undo is the understanding at the front.
Do not skip to the worktree because the ticket looks obvious: a ticket that looks obvious is exactly
the one whose text has been overtaken by its own comments.

The rules behind this are canonical in the working agreements, under `docs.agreementsPath` in the
home of record (`docs.homeOfRecord`): the loop these steps carry out is the understand-plan-build-verify
rule, and the branching rules are the one-of-each rule. This skill is how to carry those out, not a
second copy of them. If they ever disagree, that document wins and this one is the bug.

The read-back in step 2 and the PR-title decision in step 4 are the two steps that get dropped, and
dropping them is how a session goes from "start ABC-123" to writing code without ever saying back
what the ticket was or what it intended to build.

**Autopilot.** `/start-ticket ABC-123 --autopilot=off` (or `--no-autopilot`) turns autopilot off
for this ticket, in this session and every later one that works it; `--autopilot` turns it on in a
workspace that has it off. With no flag the workspace's `autopilot.enabled` decides. The hook records
the flag before this skill runs, so there is nothing to write here. When the prompt carries a
`Zero autopilot: ON` line, every question below that has a recommended answer is answered with it:
say in one line what was chosen and carry on. The read-back in step 2 and the plan are still written
out, because they are what the person reads afterwards; only the wait for a yes goes.

## Plan only: `--plan`

`/start-ticket ABC-123 --plan` runs steps 1, 2, 4 and 5 and stops at the plan. The ticket is not
taken: no status move, no assignee, no estimate and no comment, whoever asked and from wherever (a
person at a terminal, or a board worker planning ahead), unless one of the two flags below asks for
the estimate or the criteria. Taking the ticket is the go-ahead to build, and steps 3 and 6 wait for
it.

- **Step 2** drafts the acceptance criteria into the plan and sends nothing: the criteria, and any
  question for the outcome owner, go out at the go-ahead (the criteria earlier with `--acceptance`,
  below). An open question goes in the plan's open decisions meanwhile.
- **Step 4** makes the worktree as written, on the branch `plan-branch.cjs name` prints, which never
  carries the ticket id; under `--plan` no commit subject carries it either: the id lives in the
  plan's file name and the worktree's folder. `claim` runs as soon as the worktree exists, before the
  plan is written: it commits a stub plan and pushes the branch, so anyone starting the ticket
  elsewhere finds it (below).

  ```bash
  node "D:/tmp/zero-local/packages/procedures/scripts/plan-branch.cjs" claim <ticket> -C <worktree>
  ```

  `claimed <branch>`: carry on. `local only: <why>`: carry on, and say the plan is not on the forge.
  `taken <branch>` (exit 3): the forge already holds that branch, somebody else's plan or another
  title that came to the same name. Exit 2: the branch would carry the ticket id. Exit 1: git failed
  in a way that says nothing about the claim (not on a branch, the stub not committed, a shallow
  clone, a push refused for another reason). On any of the last three, stop and tell the person what
  it printed, and never force the push.
- **Step 5** writes and reviews the plan as written, commits it over the stub with a subject that
  names no ticket, and pushes it without force only where `claim` printed `claimed`: a plan kept
  local stays local. The report says the ticket was left where it was.

**With `--estimate` or `--acceptance`.** `/start-ticket ABC-123 --plan --estimate --acceptance` (either
flag alone, too) makes these two writes, and only these, after the plan review passes (step 5) and
step 5 has pushed the plan where it pushes it: no status move, no assignee and no other comment, the
ticket still not taken. `--estimate` runs step 6's write, `tracker-write.cjs <ticket> --estimate <points>`
with the size off the plan's effort table, by step 6's estimate rule: a fresh read right before it,
never over an estimate already there, and the flag never lifts step 6's gate on a ticket that is not
yours. `--acceptance` posts step 2's criteria as step 2 says,
`acceptance.cjs <ticket> --post criteria.md`; a question for the outcome owner still waits for the
go-ahead. Each goes through the outbound policy as it does on any start. The estimate is Off (recorded
in the repository, the tracker not told) or Allowed: a field write is never held, so only the criteria
can be held: Approve holds them on the board for a person to approve. The run carries on either way.
Without either flag `--plan` writes nothing.

Then end with one ask, build, revise or stop, with the plan beside it; a board worker raises it as its
terms say, `options: build,revise,stop`. Autopilot never answers it: pressing build is the start, and
an answer nobody gave would take the ticket with nobody having started it. `revise` rewrites the plan
and asks again; `stop` leaves the ticket as it was and the branch where it is. A run whose dispatcher's
terms end it at the plan raises no ask (a board worker the Automate rule started, whose terms ask for
`--outcome succeeded` and no `ZERO-ASK`): it ends there, the plan pushed as step 5 says, and its report
line carries step 6's estimate outcome. Only a board worker's terms say so: a `--plan` typed at a
terminal ends with the ask, autopilot or not. The ticket stays where it was, and a later plain start takes the plan over (A plan already made), the press on the card that says Build.

**At the go-ahead to build.** The answer can come hours after the plan, so step 1's read runs again
first. Somebody else's ticket now: stop, and write nothing. Criteria or a description changed since
the plan in a way that changes what gets built: show the difference and ask for the go-ahead again,
before any write. Unchanged, or changed in wording only: carry on. Then the ticket is taken before any
code, in this order: step 3 moves it (`tracker-write.cjs <ticket> --state` with
`--assignee me`). A ticket already started is not moved
(step 3's exception); the rest is still written: step 2's criteria and questions go out as step 2
says and the plan's state line is written, then step 6 writes the estimate from the plan's effort
table (`tracker-write.cjs <ticket> --estimate`). The estimate goes by step 6's estimate rule, so one
`--estimate` already posted is left as it is; criteria `--acceptance` already posted are posted again
only if they changed. What `--estimate` or `--acceptance` already wrote is not written again. From
there it is an ordinary start: the plan is on the branch already, and the build carries on there.

## A plan already made

A plain `/start-ticket ABC-123` first looks for a plan already made for the ticket, on disk in the
workspace or pushed from another of your checkouts (your own `{author}/` branches only):

```bash
node "D:/tmp/zero-local/packages/procedures/scripts/plan-branch.cjs" find <ticket> --fetch -C <repo>
```

`none`: carry on from step 1. Exit 1 (not a ticket id here, or a usage slip): stop and tell the
person what it printed, rather than planning a ticket that may have a plan. A fetch that failed is a
line on stderr: say so, since a pushed plan may have been missed. Anything else is where that plan
is (`{repo, dir, ref, file, from}`).

A found plan that is still the stub, or not finished, is somebody's planning in progress, not a plan.
`git -C <dir> log -1 --format=%s%n%cI <ref> -- <file>`, run in the repository find read it from (the
`dir` field of find's JSON, not the session's directory), tells it: the file last changed in `claim`'s own commit,
`A stub plan holds this branch while the plan is written`, or its text lacks any of the
`planning.requiredSections` headings. Do not take it over, and do not plan a second one: stop before
any tracker write, worktree or plan write, and tell the person which branch holds it (`ref`) and when
it was claimed (the date the same line printed). Taking it over is their decision, said explicitly;
an unattended worker ends its turn with `ZERO-WAITING:` on it rather than deciding.

Only a finished plan is taken over without asking, instead of planned again. Steps 1 to 3 run as
written. Step 4 checks the plan's branch out into the ticket's worktree rather than cutting a new one
(a remote `ref` such as `origin/<author>/<slug>`: `git worktree add <the path> -b <author>/<slug>
--track <ref>`, the path the step's `plan-branch.cjs where` printed), or works in the worktree it is already in (`dir`), then merges
today's base into it, `git merge origin/<base>` (the branch is pushed, so it is never rewritten), and
runs step 5's check of what the base did to the files the plan names. Step 5 reads the plan back
against the ticket as it reads now rather than writing another: what changed goes into the plan, and
in front of the go-ahead. Step 6 writes the estimate from its effort table by its estimate rule: an
estimate already on the ticket, one `--plan --estimate` posted or a person's, is left, and the report
line says when the plan now sizes it differently.

## 1. Read the ticket before touching git

```bash
node "D:/tmp/zero-local/packages/procedures/scripts/tracker-write.cjs" <ticket> --show
```

Title, state, assignee, estimate, labels, the description and every comment in full, in one block:
the decisions `decision-gate.cjs` exists to catch live in comment bodies, so a read that stubbed
them would not be a read. Read it this way rather than with the tracker's MCP `get_issue`, which
echoes the whole issue into the context and is then re-read on every later turn of the session; the
MCP stays for attachments and images.

Read the project or epic the ticket belongs to as well: a ticket's text is often older than its
parent's, and when they disagree the parent usually wins.

**If the ticket is a bug, ask now which pull request shipped it, and whether that request's
`code-review` status was green.** A defect that shipped through a green review is a `miss`, and it
is the one measure of what a skipped or lowered review would have cost: the reviewers' record says
what reviews found, never what they let through, so a sheet with no misses on it is not a clean
record, it is an unfiled one. Name the pull request in the plan, and charge it in
`/finish-ticket` step 3 with the defect in front of you:

```bash
node "D:/tmp/zero-local/packages/procedures/scripts/review-ledger.cjs" --charge --kind miss -R <owner>/<repo> --pr <n> \
     --reviewer <who reviewed that head> --what "<the defect, in one sentence>" --ticket <ticket>
```

## 2. Explain it back before you plan anything

The ticket was written by someone who already had the context. Saying it back in plain language is
what proves you picked up the same work they wrote down, and it costs a couple of minutes against a
day of building the wrong thing.

Use `/explain` rather than paraphrasing the description, and hand it the ticket text step 1
already read rather than fetching the same ticket again. It does the rest of the gathering: the
linked tickets, the parent, the pages under `docs.homeOfRecord`, the glossary. Keep the output short
for a small ticket; the sections that always earn their place are what gets built, what is explicitly
somebody else's ticket, and what is still undecided.

Two things this catches, both expensive later:

- **The ticket is a question, not a work order.** Answer it and stop. A stakeholder resolving an
  open item on a ticket is direction for the team, not authorization to go and build it.
- **The ticket has been overtaken.** A linked ticket resolved differently, or the parent moved the
  scope. Say so plainly and work from what is current, rather than building the stale half.

**Then the acceptance criteria: what the person the ticket is for can do once it ships.** Each
criterion says who does what, from where, for which cases, and sees what, and the output they end
up holding (`screen`, `file`, `email`, `report` or `none`). A ticket with a `zero:acceptance`
comment already has them. Criteria in the description are copied into the draft as written, not
rewritten, and posted with `--post`, so the record always exists. A ticket with none gets them
drafted now and posted:

```bash
node "D:/tmp/zero-local/packages/procedures/scripts/acceptance.cjs" <ticket> --draft > criteria.md   # a skeleton, with the ticket text under it
node "D:/tmp/zero-local/packages/procedures/scripts/acceptance.cjs" <ticket> --post criteria.md      # one comment, edited in place on a re-post
node "D:/tmp/zero-local/packages/procedures/scripts/acceptance.cjs" <ticket> --status                # confirmed, or unconfirmed with the link
```

Fill the skeleton from what the ticket and its comments say, never from the code you are about to
write: "for which cases" is where a one-line ticket hides its scope (every invoice, or only new
ones?). The criteria are confirmed when the outcome owner (`tracker.outcomeOwner`) writes any
comment on the ticket after they were posted; nobody runs a command for it. **Confirmation never
holds up the build.** Build against unconfirmed criteria as written; they come back as the first ask
at handover.

**A question only the business can answer is a `question`, not part of the criteria.** The record
carries no Asks section (`--post` refuses one): write the question to a file, naming the outcome
owner and asking something, and post it on its own:

```bash
node "D:/tmp/zero-local/packages/procedures/scripts/tracker-write.cjs" <ticket> --comment-file question.md --kind question
```

**Every comment this skill writes declares its kind**, and the scripts check it before anything is
sent: `acceptance.cjs --post` is `acceptance`, a question is `question`, an answer to the outcome
owner's comment is `reply` (`--kind reply`). A comment with no kind is `other`, which no script
posts, and nor is a progress note (`progress`): those stay on the board. Each of the three has a
voice, the length to aim at, which the board's review panel measures: by default the
acceptance criteria are Standard, about 150 words, and a question or a reply is Brief, about 60. One
over 1.5 times its target is held for a person's approval even where its kind is Allowed, never cut,
and said `held for approval` with the reason `over length: <n> words against a target of <t>`. The
workspace may set another (the team's `outbound.voices.<kind>` in the Zero config, this machine's in
`.claude/cockpit.local.json`), and a worker's terms name the one in force. Where
the workspace's rules hold a kind for approval (a question usually is), the script prints `held for approval: <outboxId>,
on the board` and exits 0: the message is on the board for a person to approve, and you carry on
with the work. Do not post it another way. Where the kind is Off, it prints `kept on the board, not
posted (<kind> is Off here)` and exits 0: that is done, nothing waits on it, and nobody is asked to
post it or to change Settings › Communication.

**The acceptance criteria are a record, and the record is the file.** Whatever the mode,
`acceptance.cjs --post` writes them as a file in the team's records repository (`records.repo` and
`records.dir` in `zero.config.json`, `<TICKET>/<stamp>-<author>-acceptance.md` on the author's day
branch), and every gate reads them there, from GitHub, so every machine sees the same. Posting them on
the ticket is the notice to the outcome owner, which Off, Approve and Allowed decide; the record exists
either way. A project with no `records.dir` keeps them as a ticket comment, and the kept line says that
under Off no gate reads them.

## 3. Move the ticket to the active status

**Always, and without asking, on a plain start; under `--plan`, at the go-ahead to build.** Do it
here, once step 2 has confirmed this is work rather than a question, and before any git command;
under `--plan` the plan comes first and this move is what starts the ticket, whoever asked. The board is what the rest of the team and the stakeholders
read to know what is being worked on right now, so a ticket silently under way is a board lying
about capacity.

```bash
node "D:/tmp/zero-local/packages/procedures/scripts/tracker-write.cjs" <ticket> --state "In Progress" --assignee me
```

The status is `tracker.activeStatus`; use whatever that names. One line comes back with the ticket
as it now reads. Where the workspace has `status` Off, a line says `not moved (status is Off here)`;
with `assignee` Off, `not written (assignee is Off here)`; the other field is still written, and the
script exits 0. The ticket stays where Off left it on the tracker, and nothing waits on it. Carry on:
the plan file is what says the ticket started. This is the script rather than the tracker's MCP `save_issue` because the MCP
echoes the whole issue into the context on every write, and the context is re-read on every turn.

**Do not wait for the pull request to do it.** A forge-to-tracker integration links reliably and
moves unpredictably, which is the worst of both: it cannot be counted on to start a ticket, and it
still has to be checked afterwards for having moved one it should not have
(`/finish-ticket` step 2). A ticket can carry its identifier in the branch *and* the title,
have both its pull requests attached, and sit in the backlog state through the whole build.

That asymmetry is the whole rule. Moving your own ticket forward, at the moment you start it, is
neither ambiguous nor reversible by accident, so it is one of the very few tracker writes that needs
no operator yes. Everything else on a shared surface still does.

**Three cases where you do not move it:**

- Step 2 concluded the ticket is a **question**, not a work order. Answer it and leave the state.
- It is already **started**: `tracker.activeStatus`, `tracker.handoverStatus`,
  `tracker.approvalStatus` or any of `tracker.terminalStatuses`. Moving it backwards is the failure
  this rule exists to prevent, not a tidy-up.
- The ticket is **somebody else's** and you are only reading it.

## 4. Create the worktree, off the base branch, having decided the PR title first

One ticket, one worktree, one branch, one pull request. Never `git checkout` a new branch in a
shared checkout: a second session sharing that `HEAD` loses its working tree.

**The base is `origin/<vcs.defaultBase>`, for every ticket.** If a ticket or a comment still tells
you to target an integration branch, check whether that branch still exists before believing it;
where it has been retired, say so and use the default base.

**The branch never carries the ticket id.** A branch is pushed long before its pull request exists,
and a tracker that scans branches moves the ticket on that push, so its name is the one
`plan-branch.cjs name` prints (below), which refuses one that would carry the id. What is left to
decide is **whether the id goes in the pull request title, before you type the command.** **Merging
changes nothing. Opening MIGHT move the ticket, and you cannot predict which.** A status is
somebody's decision every time, which is what makes it worth gating a release on. Opening is the
unpredictable half: a **bare ticket identifier anywhere the tracker scans** links the pull request
and may move the ticket the moment it opens, in the title, a commit subject or the body. Step 3 has
already made the move you want, so this decision is only about avoiding one you do not. Under
`--plan` step 3 has not, so nothing pushed carries the id (above).

- **Verification possible before merge** (the unit and integration tests are the whole acceptance
  criteria): ticket id in the title, as normal. Step 3 has already set the active status, so an
  open-time move is a no-op.
- **Verification needs the deploy**, or the acceptance criteria imply behaviour in a live
  environment: keep the id **out of the title** and link the ticket's URL (`tracker.url`) in the
  body. That reduces the odds of an unwanted move, since the title is the likeliest place for it, but
  it is **not** a guarantee: a title carrying the identifier with no URL has knocked a ticket out of
  its approved state on its own. `/finish-ticket` covers moving it deliberately after verifying.

  **Put the URL in the body, not just the identifier.** It is what links the pull request for a
  reader, and it is also the only thing that attributes this ticket's review cost: the reviewers'
  record reads the branch, then the title, then a tracker issue URL in the body, and a pull request
  that follows this rule has nothing in the first two. A bare identifier in prose is deliberately not
  enough, since a body that merely cites another ticket would otherwise charge that one.

**After opening any pull request that names a ticket you are not implementing, re-read that ticket
and put its state back.** The flip happens on open, so by the time the request is up it has already
happened. There is no spelling of a ticket reference that avoids this, and it does not fire every
time, so the fix is to check rather than to write it cleverly or to assume it did nothing.

Then, with the title decided:

```bash
node "D:/tmp/zero-local/packages/procedures/scripts/plan-branch.cjs" name <ticket> --title "<the ticket's title>"
node "D:/tmp/zero-local/packages/procedures/scripts/plan-branch.cjs" where <ticket> -C <repo>
git -C <repo> fetch origin
git -C <repo> worktree add <the path where printed> -b <branch> origin/<base>
cd <the path where printed>
```

The branch is the name `plan-branch.cjs name` prints, from `vcs.branchNaming` and the title's slug,
the same on every machine. Exit 2 means that setting would put the ticket id in the branch, and exit
1 that it has no `{slug}` or the title leaves none: stop and tell the person, rather than inventing a
name.
The worktree path is the one `plan-branch.cjs where` prints, `vcs.worktrees.path` rendered for the
ticket, the same function the board's own worktree maker asks. Type it as printed: the unattended
policy refuses a `git worktree add` whose target is a `$(...)`. Exit 2 means the template puts the
worktree outside `vcs.worktrees.root`, and its message names the path it should be: stop and tell
the person, rather than adding it anywhere else. **The worktree's directory carries the id** the branch
does not, in its dashed form as the ticket writes it, lowercased: `<repo>-tck-123`. The tracker does
not read directory names, but the cockpit's plan finder looks for the plan in a worktree whose branch
or folder names the ticket, and with neither an autopilot worker's finished work fails as having no
plan (a ticket on 2026-09-29).
`origin/<base>`, never a local copy: a local base drifts behind fast when
several sessions merge, and branching off a stale one produces missing files and conflicts that look
like real problems.

**The worktree goes under `vcs.worktrees.root`, never inside the repository.** The root is relative
to each repository and defaults to `..`, its parent, so with the default `vcs.worktrees.path`
`plan-branch.cjs where` prints a folder beside the repository. The unattended policy refuses `git worktree add` with any other target,
saying "worktrees go under <root>", and a worker can stand and write in a worktree under the root.
Not in `.claude/worktrees` or any other folder inside the checkout, unless the root itself was set
there (`"wt"`, an explicit choice): a tree nested there was what workers copied from a note saying only the repository was writable (found 2026-11-01, five day-log
trees nested in one repository), and `/zero check` reports one as broken.

**Where `vcs.worktrees.setupCommand` is set, run it in the new worktree before anything that
builds.** A fresh worktree does not inherit the parent checkout's installed dependencies, and a
shared or linked dependency directory is worse than none: some build tools follow the link, and
removing the worktree then empties the main checkout. Anything further that a particular repository
needs on a new worktree belongs in that repository's own `CLAUDE.md`, not restated here.

## 5. Plan the work, and get a go-ahead before you write code

Reading code and writing a plan need no approval. Writing code does. The gap between "start
ABC-123" and "build what you think ABC-123 says" is where a session quietly turns into a day of the
wrong work, and the plan is the cheapest place to catch it.

Report the decisions above first: the ticket and the state you moved it to (under `--plan`, the
state it was left in), the worktree path, the
branch, and whether the ticket id goes in the pull request title. Then the plan itself:

- **What the ticket is, said back, as the user's job.** Who does what, from where, and what they
  see at the end, in the words of step 2's criteria: "the finance lead downloads the statement for
  any billed invoice from the invoice page" is said back; "the system produces the statement" is the
  mechanism, and a plan that says only that can be reviewed only for whether the mechanism works.
  Every verification step below proves one of the criteria, and each criterion has a step.
- **What changes, file by file**, and what stays untouched. Name the code you actually read to know
  that, per the verify-before-you-assert rule. "The engine already handles this, `claim.ts:114`" is
  a plan; "extend the engine" is a guess.
- **The tests that will prove it**, and at which layer. The test-first rule means these get written
  and watched red before the implementation exists, so they are part of the plan, not a follow-up.
  For a function that admits or normalises a shape, the fixtures are two: a copy of live output and
  the sparsest input the rule admits, so the code that consumes it meets the loosened contract in
  the test rather than on screen.
- **How it gets verified once it exists**, as numbered steps. The tests above are the proof that
  runs while the code is being written; this is the proof that runs after, and it is planned now
  rather than at handover because a step invented at handover is invented from the diff by a session
  that was not there. Each step names where (the environment, or "local"), with what data makes the
  change visible, the command spelled out, and the observation that counts as a pass. Then which step
  would fail with the change reverted, and which one is its control. For a change to a screen that is
  the tagged end-to-end scenario and its captures, driven through the repository's own harness
  (`project.repos[].e2e`) rather than looked at through a browser tool. Say what cannot be verified
  here in a sentence about the environment, never about effort. At least one step carries
  `outcome: environment` or `outcome: real-data` and shows the person the ticket is for doing their
  job on real data, or, when this session cannot run it, names the person who runs it and with which
  data; a step written "impossible" is not one. Say who runs each outcome step with `runs: worker`
  (the worker and the autopilot's checker run it on dev or staging), `runs: person` (you, the
  person at the board, run it) or `runs: owner` (the outcome owner, `tracker.outcomeOwner`, runs it
  from the handover's To test, and the board waits on them rather than asking you), or name the
  environment it checks with `after-deploy: <environment>`: the checker reads who runs a step from
  those two markers only, never its prose, and a worker's pull request is refused while an outcome
  step carries neither. Production is never the worker's, whatever the marker says; a production
  step (`after-deploy: production`) with no `runs:` is yours, or the outcome owner's where the
  workspace sets `verification.production` to `owner`. An outcome step marked `runs: worker` names
  its own command, in a fence under it or a code span in its sentence, or names the step whose
  command proves it with the marker `covered-by: step 6` beside its others
  (`(outcome: environment, runs: worker, covered-by: step 6)`): it then takes step 6's result on
  the board, passed, failed or still waiting with it. It is only for "this scenario is run by that
  command": a covered step takes a result that proves the same thing at the same place, so the
  marker is refused on a `real-data` outcome step, a production or promoted-rung step, a step marked
  `runs: person` or `runs: owner`, and a step whose `after-deploy:` rung its covering step does not
  check (a dev step is never covered by a local run). What bounds it: the board makes those
  refusals itself whatever the plan says (`coverRefusal`), since a model may write the plan, and the
  plan review names every refused marker before the build. The prose is never read: "run by step 6's
  command" names no step, so such a step is held for a person, and the plan review names it as a
  bug. The marker names a step that runs its own command, one hop: naming a step that is itself
  covered is refused, told which step to name. So is a refused marker, or one naming a step the
  plan does not have, the step itself, a person's step or a step with no command: the board holds
  the step as it would without the marker, saying why, and an invalid marker on a bullet never
  changes the step it sits under. Several
  checks one command runs can also be unmarked bullets under the step whose command runs them. Write each command from the
  repository's root, the way the autopilot's checker runs it, in the ticket's worktree or in the
  main checkout once the worktree is gone: never a `../../` path that only resolves from the
  worktree (a sibling repository is `cd ../<repo> && ...`), which the plan review names as a bug.
  A step whose pass is that a search prints nothing is written with the shell's `!`, so its
  "no match" exit reads as the pass: `! git grep -n "Extra notes" src`.
  **A step that changes a shared dev or staging environment** (its data, a flag, a delay, a
  schedule) is the worker's to run for real once, during the build; one that changes production
  stays yours or the outcome owner's, as above. It is written "not verifiable here" with no
  `runs:` or `outcome:` marker, so the autopilot's checker reads it as a promise and never runs it
  on a completion pass. Its restore is a step of the same plan, written the same way, right after
  the check that needed the change. Only a read-only step that observes the result (an outcome step
  is one) is left for the checker. A step the checker re-ran alone on every claim left staging
  changed each time and failed the next claim on it (2026-10-30). For example:

  ```
  3. Set staging's follow-up delay to 1 hour for the run (not verifiable here: it changes staging;
     the worker runs it once): `npm run bdd:staging -- --grep @acme-1-delay-set`
  4. Read the overdue request's follow-up as sent (outcome: environment, runs: worker):
     `npm run bdd:staging -- --grep @acme-1-sent`
  5. Put staging's delay back to 24 hours (not verifiable here: it changes staging; the worker runs
     it once, after step 4): `npm run bdd:staging -- --grep @acme-1-delay-restore`
  ```

  `/finish-ticket` step 1 runs
  these and reports back on the ones that did not hold, so a step you are unsure of is worth writing
  anyway; leaving them out is what stops that feedback happening.
- **The documentation each step makes stale**, by path, the same way the tests are named by layer.
  The doc comment on what you changed, that repository's own pages, the business or architecture page
  under `docs.homeOfRecord`, and any rule the change retires. Each one is written in the step that
  makes it stale, so "docs" on its own is not a plan item.
- **The effort, as a table**, carrying a comparable and the risk. Name a ticket of similar shape and
  what it actually cost, and say what would make this one bigger. Step 6 writes this number to the
  tracker, so it is not garnish: a plan with no size is a plan the board cannot read.
- **The slices: the pull requests this ships as, decided here, before any code exists.** One line
  each in merge order, with what it holds, its estimated source lines as a `size: <n>` code span, in backticks, once (tests
  excluded, as the review counts them; `size: 0` for docs) and what it stacks on, each under
  `boundaries.medium` in the workspace's `.claude/rules/review-tiers.json`, the review's cap. "One pull request,
  `size: 150`" is a valid answer. The plan review reads that field, never the prose's numbers, and files a
  slice over that boundary as an `oversized` finding. **One slice is one pull request, in the build
  too**: slices are never merged into one there, and `plan-review-gate.cjs` refuses a worker's pull request
  over the cap; shipping slices together is a person's decision, asked for. Past that budget the second
  review round starts finding bugs,
  and slices cut after the code exists come out tangled; `/finish-ticket` step 3 reads these
  back against what shipped.

  **Check what the base branch did to the files a slice moves, right before that slice is built.**
  Run `git log --oneline <last checked>..origin/<base> -- <the files this slice copies, moves or
  shims>` in the source repository just before the copy is made or the subagent is briefed, and read
  any hit: a commit that removes or rewrites a source file is a stop-and-ask, the "ticket overtaken"
  case of step 2 arriving late. A large copy-shaped pull request built against files another session
  deleted the evening before costs a subagent build, its review rounds, a re-scope and a deleted
  branch, and nothing in the flow catches it except this check.

- **What is deliberately out of scope**, and which ticket owns it instead.
- **The decisions already made**, before this plan existed: every stakeholder sentence on the ticket
  and its parent that says what the business does or never does, what a term means, or which of two
  readings is right, each with the page under `docs.decisionsPath` that carries it or the words "not
  yet documented".

  ```bash
  node "D:/tmp/zero-local/packages/procedures/scripts/decision-check.cjs" <ticket> --plan
  ```

  Read its list against the ticket; it lists generously. A sentence not yet documented makes writing
  that page a step of this plan. Building a rule from the opposite of one a stakeholder had already
  settled in a comment is what this check exists to stop.
- **The open decisions, each with a recommendation.** Split them: the ones that change what gets
  built, and the ones that do not. Ask about the first kind. Decide the second kind yourself and say
  what you decided, rather than making the operator adjudicate a naming choice.

### Write the plan down, and ask whether it gets a second reader

Write the plan to its file now, before the go-ahead: `<ticket>.md` under the first of
`planning.planDirs` that the repository you are working in has. Then **ask the operator whether a
fresh reviewer cross-checks it**, as a multi-select of the reviewers this machine can run, the way
`/review-pr` asks, with a skip beside them:

```bash
node "D:/tmp/zero-local/packages/procedures/scripts/plan-review.cjs" <ticket> -C <worktree>
node "D:/tmp/zero-local/packages/procedures/scripts/plan-review.cjs" <ticket> -C <worktree> --reviewer claude:opus
node "D:/tmp/zero-local/packages/procedures/scripts/plan-review.cjs" <ticket> -C <worktree> --skip "<why>"
```

The first line runs `planning.review.reviewer`, the default. Recommend the review for an `M` or
bigger and the skip for the smallest two sizes on `tracker.estimateScale`, where the plan is a
sentence and a round costs more than it catches; the answer is the operator's either way. The
reviewer runs in its own session, reads the plan against the ticket, its comments and the decisions
already made, and opens every `file:line` the plan cites. What it finds is written into the plan's
`## Plan review` section, each with `_unanswered_` where the answer goes. **Answer each one in
place**, accepted with the plan changed or declined with the reason, then put the plan and the
answers in front of the operator together. `planning.review.roundCap` is the budget, as for the
code review; `--another-round "<why>"` buys one more, recorded. Exit 3 is the reviewer out of quota:
ask, never fall back on your own.

**A dispatched autopilot worker does not ask here, and does not skip.** The recommendation above is
a person's; a worker's answer is the review, whatever the size: run the default command, answer each
finding in place, and go on. `plan-review.cjs` refuses a worker's `--skip`, and
`plan-review-gate.cjs` refuses a worker's `gh pr create` until the plan carries a round with every
finding answered, so a skip written into the plan by hand is not a route, it is the failure that gate
was built on. Exit 3 for a worker is not an ask either: run `--reviewer` with
`review.meteredDefault`, which the script accepts from a worker while the unmetered reviewer is out
of quota. A machine where the team's reviewer is not installed at all is not exit 3: `plan-review.cjs`
runs this machine's remembered fallback (`cockpit.local.json` `autopilot.reviewerFallback`, used only
while the team reviewer cannot run here) and says it stands in, or, with none stored, asks once with the
reviewers that run here and may hold the gate, independent of the worker's family first. A worker
raises that ask as a `ZERO-ASK` held for a person (`needs: reviewer-fallback`) and never answers it
itself; `lib/reviewer-fallback.cjs --root <workspace> --show|--set <key>|--clear` reads and sets it by
hand. A worker's go-ahead is the reviewed plan with its findings answered; it does not wait for a
person's sentence.

Then wait. Start building on an explicit go-ahead, not on the momentum of having written a good plan.

Two shapes are worth knowing. For a ticket whose scope is settled and small, the plan is a short
message and the go-ahead is a sentence. For anything with real branching, use plan mode, so the plan
is reviewed as a plan and the approval is unambiguous.

## 6. Put the estimate on the ticket, and the plan on the branch

The plan sized the work in step 5. The tracker is where everyone else reads that size, so write it
there rather than leaving it in a terminal message only this session can see.

**Always, and without asking, on a plain start; under `--plan`, at the go-ahead to build.**
(`--plan --estimate` writes it once the plan review passes instead.) Each write goes by the estimate
rule below. Same narrow exception as step 3, for the same reasons: it is your own
ticket, the number is one you just derived in the open and can re-derive, and the next person to
touch it corrects it for free. Estimating somebody **else's** ticket, or overwriting a number a person
already put there, keeps its gate.

```bash
node "D:/tmp/zero-local/packages/procedures/scripts/tracker-write.cjs" <ticket> --estimate 3
```

**The estimate rule.** One rule for every estimate write: a plain start, the go-ahead, the takeover of
a plan already made, and `--plan --estimate`. Every earlier read is older than the plan, so read the
ticket again right before the write, `tracker-write.cjs <ticket> --show`. Write only when, by that
read, the ticket has no estimate and is not assigned to somebody else (assigned to you, or to nobody
where this run started it and the assignee write is Off). Under `--plan`, which takes nothing, it must be assigned to you. An estimate already on the ticket is never
rewritten automatically: a person decides. The report line ends with which of these it was:

- `estimate N posted`: written on the ticket.
- `estimate N recorded only (estimate is Off here)`: the record is in the repository, the tracker not told.
- `estimate left at N`: the ticket already carries N, with `; the plan sizes it M` when the plan's
  points differ. Nothing is changed.
- `estimate left at the gate (not yours)`: assigned to somebody else by that read, or, under `--plan`, not assigned to you. Ask first; a run nobody
  answers leaves it and says so.

**The scale is `tracker.estimateScale` and nothing else.** `tracker-write.cjs` accepts those values
and refuses the rest, so a number off the scale is a rejected or silently rounded one, not a finer
estimate. Read the line that comes back rather than assuming the write landed: where the tracker
renders points as sizes, the read-back is what tells you which size the number became. Read the size
off the plan's effort table rather than inventing a second opinion a paragraph later.

**Above the second-largest value on the scale, split the ticket rather than writing the bigger
number.** A large estimate is uncertainty about scope wearing a number, and the honest response is to
say so and propose the split before building, not to record the uncertainty and start anyway.

**The estimate is a record too.** The same write puts `zero:estimate <ticket> · <points> · <author> ·
<date>` in the team's records repository whatever the mode. Where `estimate` is Off, the tracker is
not told, the script prints `not written (estimate is Off here)` with where it was recorded, and exits
0: the file is the estimate.

`estimate-gate.cjs` refuses `gh pr create` for a started ticket with no estimate, on the tracker or as
a record file (a ticket whose plan is committed counts as started, since under status Off it never
moves), so this is not a step to come back to later, and the gate holds the rest of the rule. If the plan changes, the number is
stale and the rule leaves it, so it is rewritten only on the person's yes: an estimate is a claim about a specific plan, and a plan that moved with an estimate that did
not is the stale-claim failure with a number instead of a sentence.

### The plan itself goes on the branch, in the same breath

Step 5 wrote the plan under `planning.planDirs`; commit it with its `## Plan review` section, and
rewrite it if the go-ahead changed it. `planning.requiredSections` is the shape it owes: what the
ticket is, said back as the user's job; `## Acceptance criteria`, the criteria from step 2 with a
state line under them that reads `confirmed` or `unconfirmed (posted <link>)`, exactly as
`acceptance.cjs <ticket> --status` prints it; the effort table the estimate above came from; the slices it ships as; the red
tests per layer; how the change gets verified once it exists; the documentation each step makes
stale; what is out of scope; the decisions already made on the ticket with the page that carries
each; and the decisions with whoever made them.

**Why a file rather than the conversation.** Almost all of a ticket's cost is its context being
re-read on every turn, which is why the standing advice is to end the session at a phase boundary.
Plan, build, verify and hand over each start from the ticket, the pull request and the worktree, and
the plan was the one thing in that list that lived nowhere but the transcript. A fresh session can now
resume at `build` without replaying `plan`. It also gives `review-pr.cjs --describe` something to show
a reviewer, and `/finish-ticket` step 3 something to read instead of reconstructing intent from
the diff.

**Do not add a second intent file beside it.** The tracker is the intent, and copying a ticket into
git is the two-sources-of-truth failure this is otherwise one step away from.

`gh pr create` reminds you when a branch carries source changes and no plan for its ticket, when the
plan on the branch is for a different ticket than the branch is, and when the plan is missing any of
`planning.requiredSections`, any of which it reads as no plan. It is a reminder and not a refusal,
deliberately, until the override sheet says the hatches have become routine. It stays quiet for a
branch that changes only prose or only a dated record, and for a branch with no resolvable ticket at
all. For a dispatched worker the acceptance criteria are not a reminder: `plan-review-gate.cjs`
refuses its `gh pr create` while the plan has no `## Acceptance criteria` section or no state line
under it. Either state line opens the pull request; an unconfirmed one is not a reason to wait.

**If the plan changes, rewrite the file, and ask for the estimate as step 6 says.** Same reason: the plan is
a claim about what is being built, `/finish-ticket` step 3 reads it aloud at handover, and a stale
one read aloud is worse than none.

Then build. When the code and its tests are done, the `open-pr` skill takes the branch to a pull request.
