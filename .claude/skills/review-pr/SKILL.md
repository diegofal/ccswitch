---
name: review-pr
description: "Code-review a pull request before it merges, after asking. Describes what would be reviewed (repository, number, files grouped as source / docs / log / config, size), asks who should review it as a multi-select of the reviewers installed on this machine, with each row carrying the reviewers' record behind it and a skip beside them, then runs the review and records the verdict on the head SHA as the `code-review` commit status the ruleset and the merge hook require. The round cap is enforced; past it the developer either authorises another round with a reason or stops, and both are recorded. Use when asked to \"review this PR\", \"run the code review\", \"get PR N ready to merge\", when `gh pr merge` was refused by the code-review gate, or before any merge to the base branch."
---

# Review a pull request before it merges

Nothing merges to `vcs.defaultBase` without one of two things on the request's **head SHA**: a review
that reported no findings, or a skip the developer chose after seeing what would have been reviewed,
recorded with its reason. Both are the `code-review` commit status. `review-gate.cjs` refuses
`gh pr merge` without it and points here, and a branch-protection ruleset requiring the same status
is what makes the rule hold from the web interface and a bare terminal too. The rule itself is in the
working agreements, under `docs.agreementsPath`.

**The ask is the rule, not a courtesy.** A review costs a run and a skip costs nothing, and which one
a request deserves is a judgement about that request: a documentation repository's request is
sometimes two log entries and sometimes a business page a stakeholder acts on. So there is no
repository that is exempt and none that is always reviewed. The developer decides, per request, with
the description in front of them. Never skip on your own reading, and never run the review without
asking which model.

**Under autopilot the workspace has already answered.** When this prompt carries a
`Zero autopilot: ON` line (`lib/autopilot.cjs`, from the UserPromptSubmit hook), run step 1, show the
description, then run the review with the `--panel` the line names, without the reviewer question,
unless the person named a reviewer in this conversation. The recommendation's `skip` is still taken
only where the recommendation says `skip`; a skip you chose yourself is never on autopilot. Past the
round cap, autopilot stops and asks, as the line says.

## 1. Describe

```bash
node "D:/tmp/zero-local/packages/procedures/scripts/review-pr.cjs" <pr> -R <owner>/<repo> --describe
```

Show the output as it is: the head SHA, every file with its kind, the counts, whether the head already
carries a status, and the recommendation. A generated copy of a file the diff already carries
(`packages/procedures/`, built from `plugins/zero` by `maintenance/procedures/sync.cjs`) is not a row: the
line `N generated file(s) left out of the read and the size` says so, the reviewers' diff and head files
leave it out, the tier and the second-seat line size the source once, and a finding a reviewer still
places on the copy is posted on its source. Only a copy whose source is in the same diff leaves: the
package's own files, and a copy edited on its own, are read like any other file. The PR still carries
the resync.

**Round 1 refuses a change whose source is past the medium boundary** (600 lines unless
`.claude/rules/review-tiers.json` says otherwise), the copies left out, and prints where the source sits:
the ledger finds 0.18 bugs a round on source over 600 lines against 0.09 under 200, so a round that size
reads more than a round on each part would. Split it and review the parts; when it is one change, pass
`--whole "<why this is one change>"`, which is recorded on the status the way a skip's reason is. Later
rounds, a `--skip-dated`, a carry and a switched-off machine are not asked. The recommendation is `skip` only when every file is a dated
record (a work-log entry, a runbook archive, a weekly update, a report, the reviewers' own ledger);
anything else, including config, a changelog, the live runbook and a lone README, is `review`.

**If it says `dated records only: yes`, record the skip without asking, and say that you did.**

```bash
node "D:/tmp/zero-local/packages/procedures/scripts/review-pr.cjs" <pr> -R <owner>/<repo> --skip-dated
```

There is no judgement in that ask. The reason is the rule with the file count in it, the script writes
it with the forge login, and asking a person to word a sentence they have written five times is a
form, not a decision. It refuses itself if any file is not a record, and on `dated records only: no`
it is not the flag to reach for: that request gets a review, or a `--skip` with a reason somebody
actually wrote. A worker records this one itself: a pull request whose every file is a dated record is
the one skip `review-and-merge.md` allows, so a worker's `--skip-dated`, or `--skip` on such a request,
needs nobody. Any other skip from a worker is refused unless a person approved it on that pull request.

**If the description says code review is OFF on this machine, say so before asking anything.** The
switch is `"reviews": false` in `.claude/cockpit.local.json`, and it is machine-local. With it off, a run writes the `code-review` status
as `success` saying that reviews are off and whose machine turned them off, and reads nothing. That
keeps merges working and keeps the decision visible on the request, but it is not a review, and
offering the reviewer menu as though it were is the one way this could mislead. Ask whether to turn it
back on rather than proceeding into a menu that will not be honoured.

A request whose head **is** the base branch (a base-to-promotion-branch merge in a deploy flow) is
outside this rule: its content was reviewed request by request on the way in. The gate allows it and
the promotion ruleset does not require the status. A request retargeted at any other branch is still
this rule's.

If the head already reads `success`, say so and stop; the request is mergeable on this point. A
`failure` means a previous review found things on this same head; the fixes have not been pushed yet,
so the next step is fixing, not re-reviewing.

**If the description says `same patch as <sha>, which reads success`, there is nothing to ask.** The
head is a rebase of a diff a reviewer already read, byte for byte by `git patch-id`, and a plain run
carries that verdict onto it with no model and no menu. `same source, tests and config as <sha>` is the
same, with only plain Markdown prose moved since (the status says so), and it carries only when a completeness
status is on the new head (read and posted there first) or completeness does not apply; otherwise it
carries nothing and exits 1, and a normal review with `--fresh` is the way. The merge gate makes the same
docs carry by itself, but reads no completeness: where one applies and the head has none, it refuses and
names this run. Any change to code, tests, config, a skill, an agent or command file, or a
CLAUDE.md or AGENTS.md is a fresh review:

```bash
node "D:/tmp/zero-local/packages/procedures/scripts/review-pr.cjs" <pr> -R <owner>/<repo>
```

Run it and report the carried status. Offer the menu only if the developer says they want the same
bytes read again, and then pass `--fresh` with their pick. The merge gate makes the same carry on its
own at merge time, so a head left in this state is not blocked either way.

**On a re-review the description names the fix round**, meaning the commits since the head the last
round read. When that round changed source and no test, say so before the ask: a clean review of it
still posts `failure`, and a developer choosing a panel should know that while they can still go and
write the test instead of paying for a review that cannot pass. Step 5 is where it is worked.

## 2. Ask

`AskUserQuestion` with **`multiSelect: true`**, one question, the recommended option first and marked
as such, with the reason from the description. **Who reviews is part of the ask, not just whether**,
and the options are one per reviewer the describe step listed as installed on this machine, never a
fixed list and never a preset combination.

**The options are the `pick one or several:` lines the describe step printed, verbatim, one per row.**
It lists a row per *model* rather than per engine, because the model is the part a developer has an
opinion about, and it lists only what probed as installed on this machine. Do not add a reviewer it
did not name and do not drop one it did. The row for a model this machine has not proved is marked
`panel only`; an engine's default model, selected by that engine's own config rather than named here,
is deliberately not on the menu.

**A row may carry a record, and it is part of the ask.** A reviewer whose findings have broken things
here shows its counts (`[3 bad finding(s), 1 miss(es), not pre-ticked]`) from the reviewers' record,
and past three bad findings it is no longer recommended by default. Present that as what it is: a
default the ledger changed, with the number behind it, not a verdict. Demoted is not banned and the
developer can still tick it. **Each row on the menu carries the record's grade** (bugs a round, rounds,
verdict): read it out for any row the developer picks that is not recommended. `reference/REVIEWERS.md`
is what those marks mean.

**The unmetered reviewer alone is the default, and the record is the argument.** `review.defaultPanel`
names it. It spends no plan quota, so a second engine is an offer rather than half of a default: say
it can be added, and **recommend** it when the describe step says the diff carries a large source
count. The note names the seat: a locally served row while that account has quota, else
`review.meteredDefault` at medium.

**When the describe step says the unmetered reviewer is out of quota, say so in the ask, in its own
sentence.** The line carries the time it was refused at and the provider's own words, a run records it
and it lapses on its own after some hours, and the reviewer stays on the menu unticked with
`[out of quota since HH:MMZ]` beside it. What changes is the default: `review.meteredDefault`, which
is metered. That is a developer's decision to spend plan tokens on a review that was free yesterday, so
it is presented as one, not slipped past as a pre-ticked row.

**A machine that cannot run the team's reviewer at all is asked once, not on every review.** The team
reviewer is the purpose's own key when the workspace wrote one, else `review.defaultPanel`. Where it is
not installed, this machine's remembered fallback (`cockpit.local.json` `autopilot.reviewerFallback`)
stands in when one is stored and runs here, and the ask, the note and the status description say so:
"<team reviewer> is not installed on this machine; <fallback> stands in". With none stored, ask once.
The choices are the reviewers that run here and may hold the gate alone, those independent of the
worker's model family first, the worker's own family marked as such, then a panel that adds the
corroborating seat (`review.corroborator`), then asking on every review; a runtime that may not hold
the gate alone is named as not offered. The answer is chosen once per machine and used only while the
team reviewer cannot run here: the day it is installed, it takes over and nobody touches the file.
`node "D:/tmp/zero-local/packages/procedures/scripts/lib/reviewer-fallback.cjs" --root <workspace> --show` prints this
machine's fallback, `--set <key>` stores one, `--clear` removes it.

**A metered reviewer at low effort cannot hold the gate alone on a diff with source in it.** The script
refuses that combination and names the two ways out, which are medium or a second engine. Prose and
config keep low, which is what the level is for.

**A reviewer marked `panel only` is never offered alone.** If the developer ticks only that one, ask
again rather than passing `--solo-unproven` for them: the override exists so a person can take that
risk deliberately, and choosing it on their behalf is exactly what it is there to prevent.

That rule also holds when a panel *becomes* solo. A reviewer can time out mid-run, and a two-member
panel that loses its proven member would otherwise write a green status on the unproven one alone. The
script fails that verdict and says to rerun.

**The list is reviewers, not packages, and that is why it is multi-select.** Offering "A" and "A and B"
as two options is the same choice asked badly: it makes the developer pick from combinations somebody
else drew up, and it cannot express "just the one this time" or a third engine without the list
doubling. Tick one and it runs solo; tick two or more and it runs as a panel. Skip is exclusive: if it
is ticked with anything else, ask again rather than guessing which they meant. Two models of the same
engine are two seats and each is filed under its own model; only the same model twice is refused.

A panel is reviewers with different blind spots reading the same diff. A finding two of them raise is
the one to act on first and the comment says so; a finding only one raises is usually the one the
others were never going to look for. Each extra reviewer costs a run and the whole thing takes as long
as the slowest one, so it earns its keep on source and rarely on a work log.

Effort is pinned by the script rather than left to a reviewer's "the level you typed last", which in a
fresh headless session is nobody's choice: `medium` when the request has source in it, `low` when it is
prose and config. `--effort` overrides it, and the describe output names the level that will run. Do
not pre-select for them, and do not offer a reviewer the describe step did not list.

## 3. Act on the pick

**Check every member's quota before the first run, and name the one that is out before running rather
than after.**

```bash
node "D:/tmp/zero-local/packages/procedures/scripts/ollama-models.cjs" --quota
```

for the locally served rows, the unmetered engine's own quota record for that one, and the day's work
log, which has often said already that a member is out. Then tell the developer which member cannot run
and offer the panel without it; dropping a reviewer they picked is still their call, so ask. A retry of
a three-member panel that exits on a provider's weekly limit is a limit the day's log had usually
already recorded.

One reviewer ticked, or several, is the same flag: `--panel` takes the list they chose.

```bash
node "D:/tmp/zero-local/packages/procedures/scripts/review-pr.cjs" <pr> -R <owner>/<repo> --panel <engine:model>
node "D:/tmp/zero-local/packages/procedures/scripts/review-pr.cjs" <pr> -R <owner>/<repo> --panel <engine:model>,<engine:model>
node "D:/tmp/zero-local/packages/procedures/scripts/review-pr.cjs" <pr> -R <owner>/<repo>                       # the tuned solo path, Claude only
node "D:/tmp/zero-local/packages/procedures/scripts/review-pr.cjs" <pr> -R <owner>/<repo> --skip-dated          # every file is a dated record
node "D:/tmp/zero-local/packages/procedures/scripts/review-pr.cjs" <pr> -R <owner>/<repo> --skip "logs only"
node "D:/tmp/zero-local/packages/procedures/scripts/review-pr.cjs" <pr> -R <owner>/<repo> --fresh --panel <engine>   # read a reviewed patch again
node "D:/tmp/zero-local/packages/procedures/scripts/review-pr.cjs" <pr> -R <owner>/<repo> --whole "<why>" --panel <engine>   # round 1 on source past the medium boundary
```

A panel entry is `engine[:model]`. A reviewer that is not installed is refused rather than dropped,
because a panel that quietly becomes a solo review is a verdict nobody asked for. The one exception is
the workspace default: a panel that is exactly the default reviewer, typed or not, gets this machine's
stand-in when it cannot run here, and the status description says which. A panel typed that is not the
default, with a seat that cannot run, is still refused: two seats asked for are two seats or nothing. A locally served
engine reading as unavailable usually means the server is down or the model was never pulled rather
than anything missing, and the refusal says which.

**Spell a locally served tag exactly as the server does, suffix included.** The registry aliases only a
short list of names, so a tag composed by hand resolves to one that is not pulled, and the refusal then
advises pulling it, which would fetch hundreds of gigabytes of local weights instead of pointing at the
hosted model that was meant. The menu prints the routable spec for every row, so copy it from there
rather than composing one.

**The bare form always runs Claude on `review.defaultModel`, whatever the default line names.** It
is the tuned commenting path, which posts its own inline comments; naming Claude in `--panel` puts it in
report mode, where it posts nothing and the script posts the merged list. So ticking one Claude model
alone should use the bare form, since there is nothing to merge, and ticking anything else, the
unmetered default included, is `--panel <spec>` even for a single row. When the two differ the describe
step prints a line saying what a bare run would review with.

A review runs in a fresh headless session on the chosen model, posts its findings as comments on the
request, and writes the status: `success` (clean), `failure` with the count, or `failure` with "verdict
unreadable" when the review's last line could not be parsed. Unreadable is not clean: read the comments
and decide, then rerun. A skip writes `success` with the reason and the forge login, and needs no model.

**The review is scoped to the diff, and the diff is handed to it as a file.** It runs in a detached
worktree at the head with the patch written to `.review/diff.patch`, because `Read` needs no permission
and `Bash` does: the session's `git` may be allow-listed, but a subagent it spawns has none, and a
finder that cannot see the diff reviews whole files instead. The prompt also says what is out of scope:
lines the diff does not touch, consistency between unchanged files, evidence in a sibling repository
that is not on disk here, and, on a prose request, anything but what the change itself makes false.
Findings from earlier rounds on previous heads go in too, so a re-review does not re-post them.

**The diff is always on disk, and the answer has to prove it was read.** When the repository has no
clone in the workspace, the script fetches the diff of the reviewed head SHA (the compare API against
the base, not the PR, which could move meanwhile) and the changed files at that head through `gh`
itself, into a directory of their own with the same `.review/diff.patch`; a reviewer is never told to
fetch anything, since a panel reviewer has no network. When the copy holds fewer files than the PR
kept (the 150-file cap, a failed fetch, an unreadable file list) the prompt says it is partial. A diff
that cannot be fetched stops the run before any reviewer starts, and nothing is posted; one GitHub
refuses as too large says so and asks for the repository to be cloned into the workspace. The patch's
first and last lines each carry a token drawn for the run and kept out of the prompt, and the answer
echoes both (`"read"` and `"read_end"` in a panel's JSON, read off the same block as its findings;
`read=` and `end=` on the solo verdict line), which proves the file was opened and read to its end.
An answer without both, or with another value, is `failure` "reviewer could not read the diff"
whatever its findings say: it files no clean round in the ledger, counts as a `broken` round rather
than a findings one, and spends none of the author's two-round budget, since the tool failed and the
code did not. Until 0.94.143 a Codex panel answered `{"findings":[]}` after a failed `gh pr diff` and
went green; `node maintenance/zero/blind-clean-rounds.cjs --workspace <root>` in the Zero repository
lists the clean rounds filed that way, to correct by hand.

**A panel works differently, and the difference matters.** Every reviewer runs read-only and posts
nothing: each in its engine's read-only mode, with no network and no forge credentials, and with an
allow-list that has no write verb in it. They each answer with a findings list, the script merges them,
and it posts once. So the count on the status is what actually landed on the request rather than what a
model said about itself, and a finding two reviewers both raised is one comment naming both rather than
two comments nobody can reconcile.

**A panel that loses a member is one of two different facts, and they get different verdicts.**

If nobody who answered may hold the gate alone, the verdict is `failure` whatever they found. That is
the rule above, applied after the runs rather than only before them: a two-member panel whose proven
member timed out is exactly the solo-unproven review the panel resolver refuses, arrived at by another
route.

If a proven reviewer did answer, the verdict is theirs and the status says who stayed silent. This
paragraph used to say `failure` whatever the other found, and the script used to do it. It made a gate
a flaky engine could keep structurally unpassable: the only move left was re-running a review that
could not pass however clean the code was. A smaller review than the one asked for is not a defect in
the change.

**The merge gate asks about it, because green plus a footnote is not a warning.** Nothing reads that
description. When an engine answers "at capacity" on every run for a night, every panel quietly becomes
a solo review, and every merge goes through on one model having been asked for two. `review-gate.cjs`
matches the phrase and asks before that merge instead of allowing it in silence. It is one keypress and
it is not a refusal: the trade may well be the right one, but it is the developer's to make rather than
one made for them by a model being busy.

`--dry-run` runs the reviewers and prints the merged findings without posting anything, which is how to
try an engine on a real request without marking it. `--print-prompt` shows what each one will be asked
and runs nothing at all.

The script refuses to post if the head moved while the review ran. A verdict belongs to the SHA it was
made on.

## 4. Report the findings and ask, BEFORE fixing anything

**A `failure` verdict ends your turn. Report and wait.** List every finding in the reply itself, one
line each: the file, what it claims, and your own read of whether it is right. Say which you think are
real, which are preferences, and which the reviewer could not verify (it runs in a worktree with no
sibling repositories, so a cross-repository document it calls stale may already be updated in the other
repository's request). Then ask what to do, and stop.

Do not fix first and report after. The developer decides which findings are worth the change, and a fix
already applied is a decision taken from them: they are then reviewing your patch instead of choosing
whether to want it. This is the same rule as everywhere else, and the review loop is where it is
easiest to lose, because each round feels like tidying rather than like a decision.

**Say how many rounds this request has had, and whether the count is converging.** Four rounds on a
forty-line change is information the developer needs in order to say "land it" or "keep going", and only
you have it. A rising count usually means the review is going deeper rather than that the code is
getting worse; say which you think it is. Two shapes on a round's status say how it read, and the series
is misread without them: `; list cut short` means the reviewer stopped before the end of its findings
(with a bug in the part it read the round is red on the bug as usual; with none it is red as `no bugs in
what was read ...`, no verdict either way, and the merge gate refuses it until a round reads to the end),
and `; fix round: N file(s) since <sha>` means the round read the fix since that head rather than the
whole change, so the round after it reads the whole change again.

The options to offer are usually: fix all of them, fix the ones you judge real and skip the rest, or
stop and land what is there. Never pick for them.

## 5. Fix, push, repeat, and stop at the cap

**A head with findings is answered by a push, never by another round on the same head.** The script
refuses a review of a head that already carries a `code-review` status with findings, whatever came
after it, and it will not post a green over findings another run posted on that head while it was
reading. A person who has a real reason that head must be read again passes `--reread "<reason>"`,
which is recorded as an override; a worker is refused it.

**The round also reads the pull request against its ticket.** On a round where a model reads the code,
on a pull request naming a ticket in a workspace with a tracker, the script then runs
`completeness-review.cjs <ticket> --pr <owner/repo#n>` on the same head and tree, and posts its verdict
as a second status, `completeness`, on the head it read: `complete for <ticket>` or `<n> not built for
<ticket>`. A red one is fixed like a bug, by a push to the branch, and counts against the same round
budget (one round per head however many of its two reads were red). `review-gate.cjs` refuses a merge
on a green code review with a red `completeness`, and a `--skip` of the code review does not clear it.
Declining or deferring a finding is a person's, on the ticket's card or as
`completeness-review.cjs <ticket> --pr <owner/repo#n> --answer <n> "declined <why>"|"deferred <follow-up>"`.
That decision answers the same kind of finding on the same criterion on every other record of the ticket as it is
recorded, `by prior-decision`, so another pull request of the ticket does not ask it again.
A criterion the plan's Slices section leaves to a later slice of the same ticket is neither: the worker answers it
itself, `--answer <n> "later <which slice builds it> [plan <path>#<heading>]"`, and only this pull request's record
takes it, so the later slice's read and the handover read still judge the criterion. Never `deferred <this ticket>`:
it is refused. Then the next run of this script on that head then posts `completeness` green, answered by a person, with no
read and no round. At the cap with the completeness read red, push nothing and end with `ZERO-WAITING`:
the person is asked once, defer to a follow-up or one more round. A rebase carries both statuses as they
stand, red included. A head with no `completeness` status (no ticket, no tracker, out of quota) is not
refused: the read after the merge asks the full question for it.

**In a repository whose CI runs the suite on the pull request as a required check, a fix round runs
only the tests for the files it touched.** A `.github/workflows/ci.yml` that carries the line
`# posts-ci-status` is one: its last job posts a `ci` status on every head. Run the touched files'
tests, push, and wait for the check: the full suite is CI's, and running it locally as well only loads
the machine the runners share. Where the marker is there, `review-gate.cjs` reads
`ci` before `code-review` and refuses a merge while it is missing, pending, red, or `skipped: no runner`
(a `skipped: docs only` is a pass). A repository without that line is gated as before, and where no
required check on the pull request runs its suite, that suite is still yours to run. A pull request into a base the workflow's `pull_request` trigger does not
name (a slice into its plan's integration branch, where it names `branches: [main]`) gets no run and is
asked for no `ci`; the plan's one pull request into the base is where it is tested.

**A plan's pull request made of reviewed slices is not read again.** When every commit on it reached
its branch through a pull request merged into that branch on a green `code-review` (or through the
base's own pull request into it), a plain run posts `carried from slices #a #b ...` on its head and no
model runs; the merge gate does the same at the merge. `--fresh` reviews it whole.

**A green review freezes the head.** `head-freeze-gate.cjs` refuses a push to a head whose `code-review`
is `success`, so land everything the change needs before you ask for the review that passes.

**Each finding you act on is a bug report, so the first thing you write is the test that reproduces
it.** The agreements' build rule: watch it fail, with the message you expect, then make it pass. A fix
round is a behavioural change and it gets the same treatment as any other, which is easy to lose here
because a round feels like tidying rather than like a decision. That is exactly why it is written down.

**The order is reproduce, once, then fix.** For each finding marked `severity: bug`, write the test that
reproduces it and watch it fail. One attempt. A finding you cannot reproduce in that one attempt is not
a defect you understand yet, and changing code to satisfy it is a guess that the next round reads as new
code: reply on that finding with `declined:` and what you tried, and leave the code alone. Write every
repro test in one turn and run them in one, because a round's findings are one batch of work and a turn
costs more than the tests do.

**A `declined:` reply is a row, which is the reason to spell it exactly that way.** The word has to be
the first thing in the reply, before any explanation, because the script anchors on the start of the
comment: `I could not reproduce this, declined: ...` is read as an ordinary reply and the finding goes
back into the record as one nobody answered. The next round reads the replies on the last head's
findings and counts a thread carrying one as declined rather than as accepted. It weighs nothing on the
author's sheet, and it is meant not to. Before this, a decline in a file the round happened to change
for some other finding was recorded as an accepted finding, and a decline anywhere else was recorded as
nothing at all.

**Advisories are the developer's call.** List them, apply the ones that are clearly right and cheap, and
reply once on the rest. Declining a cheap advisory because a push voids the status and costs a round is
a real cost and a legitimate answer; the thing that is not legitimate is silence.

**When a round's findings all land inside the last round's fix, split rather than buy a round.** A fix
is new code that has been reviewed once, so a further round on it is a later draft under review, and the
move that shrinks what a round has to read is taking that fix out as its own change. Even where every
fix round reproduced each bug as a failing test first, the round after it keeps finding one to three new
bugs inside those fixes, each a new input the fix had not met.

The script enforces the half a diff can see. A clean review whose fix round changed source and no test
posts `failure` with the files named, and the routes out are to write the test, or to record why there
is none:

```bash
node "D:/tmp/zero-local/packages/procedures/scripts/review-pr.cjs" <pr> -R <owner>/<repo> --untested "<why this fix has no test>"
```

That is for a finding with genuinely nothing to assert on: a comment typo, an import order, a rename. It
goes on the request with your login, it waives the missing test and nothing else, and an autopilot worker
is refused it. Reaching for it on a behavioural fix is the thing this whole check exists to make
deliberate rather than accidental.

It cannot see ordering. Test-first and test-after are the same diff, which the agreements concede in
their own words, so **the claim in the request body is still the only evidence there is**. Make it with
counts, and only if it is true.

A workspace that names `review.fixRoundTests.command` (a line with `{files}`, such as
`node --test {files}`) gets the other half run: on a clean fix round that brought a test, the round's
test files are run at the new head, where they must pass, and then on the code the last round
reviewed, in a worktree thrown away after. A test that fails there is the fix proven, and the
status says `fix proven: red without it, N test file(s) run`. A test that passes there says `test passes without the fix: N file(s)` and refuses nothing: 2 of 26
measured fix rounds had one, too few to refuse on. A run that could not tell says why on stderr and
leaves the verdict as it was; a dry run runs nothing.

Once the developer has said which findings to act on, fix those on the branch and push. The push makes a
new head with no status, so come back to step 1. Do not post a skip to get past findings; that is what
the reason field would say, in writing, on the request.

**The next round charges this one to the author, and you do nothing to make that happen.** When the
script reviews the new head it reads the findings on the head before, counts the ones whose file the fix
touched and whose thread carries no `declined:` reply as accepted, weighs a bug at 3 and an advisory at
1, and appends an `authored` row to the reviewers' record naming the author and the reviewers. It says
so on stdout as `ledger: N of M finding(s) ... accepted`. A finding argued down costs nothing there, and
is meant not to; it lands on the row as a declined finding so the record shows it was answered, and what
it costs is written later, in `/finish-ticket` step 3, if it ships as a defect.

**The same run commits it, and you do nothing for that either.** Every pass a person runs ends by pushing
the rows the shared root holds onto a rows branch (`ledger-rows.cjs`), whether or not it wrote a row
itself, and opens the pull request for it, saying both on a `ledger:` line. It then merges that request
itself when it is provably a dated-record append (the ledger alone, added rows only, its own rows branch,
mergeable), recording the `--skip-dated` status on the head first, and puts the root level; a later pass
that finds an earlier rows request open merges it the same way before its own push. A request that is
anything else stays open with the reason, a later pass refuses while it is unmerged, and its rows wait in
the root for the first pass after the merge. A worker's pass does the same when the workspace's `.claude/rules/worker-ceiling.json` lists
`ledger-push`, and otherwise leaves its row in the root and says so, for the next person's pass to
commit. A worker stops at the push: a worker is refused `gh pr create` for the rows branch, so its
`ledger:` line goes to stderr saying the branch is pushed, has no pull request, and blocks every later
pass until somebody opens one. **When you read that line, open it.** It is the one thing in this flow
nothing else will do, and six branches left that way held 1,283 rows on one laptop for ten days
(2026-09-23). One that does not merge itself merges through the ordinary review and sign-off gates like any other. Do not
commit the rows by hand, and do not `git checkout` the file. Do not file an accepted finding by hand: the script refuses `--kind authored` without `--declined`
because a hand copy is the same event twice.

**The round cap is the budget, and the script enforces it.** At the cap it refuses to run and prints the
two routes out. Nothing you can set from the environment lifts it: an environment variable that did was
removed, because it became the thing every agent on the machine typed the moment it hit the cap, and the
rounds it bought were authorised by nobody and recorded nowhere.

So at the cap, **ask the developer, and whatever they say gets written down**. An assistant never
passes `--another-round` or `--skip` itself, on the code review's rounds, the plan review's or a
hand-run pass's: past the budget it reports the series (the rounds, the findings, what each fix
changed) and asks the person, in one message, which of the two they want.
The flags are what the person's answer is written down with:

```bash
node "D:/tmp/zero-local/packages/procedures/scripts/review-pr.cjs" <pr> -R <owner>/<repo> --another-round "<why this one is worth it>"
node "D:/tmp/zero-local/packages/procedures/scripts/review-pr.cjs" <pr> -R <owner>/<repo> --skip "<why no model needs to read this>"
```

Both need a reason, both put it and the forge login in the status description, and an autopilot worker is
refused `--skip` on anything but dated records. A `--skip` reason that names a person's decision
("declined by Diego", "Diego's choice") is refused unless it cites where the answer is recorded: the ask
id (`ask-...`) or a link to the ticket or pull request comment. A worker gets `--another-round` once per pull request when `worker-ceiling.json` names
it, and once more, the advisory round, only when the last round found no bug, every finding on it carries
an advisory `severity:` (`risk`, `nit` and the rest of the ledger's list), and the push since touched a file
a finding named. A bug, a finding with no severity, or anything GitHub would not answer keeps the ask, and
so does every round after those two. Neither opens at the absolute ceiling, five rounds or the budget if higher,
where the board stops buying rounds too; a person's own `--another-round` is not bound by it. Each charged round
leaves a `zero:review-round` comment, so a rebase does not lower the count either compares. Present it as a real question with what you know: how many rounds, what the last round
found, and whether it is converging. A round that turned up only nits is a different answer from a round
that turned up a bug the round before missed.

**The third route is the one that actually helps, and it is the one nobody takes.** Splitting the request
is the only move that shrinks what a round has to read; everything else buys another pass over a diff
that grew with the last fix. If the change has a data layer and a rendering layer, or a behaviour and its
documentation, say so and offer it.

The number is not the judgement. Whether the findings have stopped decaying is something a person has to
decide, and the cap does not decide it: it decides when a person has to.

Once the head is green, the next step is a person's sign-off where the workspace asks for one (Zero's
`sign-off` skill prepares it), then the merge.

## When a finding turns out to have been wrong

Not now, usually. It surfaces days later, halfway through a different ticket, when the thing that broke
traces back to a fix somebody made because a reviewer asked for it. That is the moment to file it,
because nothing will ask later:

```bash
node "D:/tmp/zero-local/packages/procedures/scripts/review-ledger.cjs" --charge --kind bad-finding -R <owner>/<repo> --pr <n> \
     --reviewer <engine> --what "<what the finding asked for, and what it broke>" --ticket <ticket>
node "D:/tmp/zero-local/packages/procedures/scripts/review-ledger.cjs" --charge --kind miss -R <owner>/<repo> --pr <n> \
     --reviewer <engine> --reviewer <engine> --what "<what shipped through a green review>"
```

Both kinds count and they mean opposite things: a reviewer with no bad findings and every miss is not a
good reviewer, it is a quiet one. A bad finding also records who accepted it, because step 4 says the
developer decides which findings to act on, and a record naming only the model describes half of what
happened.

```bash
node "D:/tmp/zero-local/packages/procedures/scripts/review-ledger.cjs"
node "D:/tmp/zero-local/packages/procedures/scripts/review-ledger.cjs" --people
```

prints the sheet, and by who agreed with the findings; the review section of the board's Stats tab is the same data.
`reference/REVIEWERS.md` is what the marks mean. The file is committed, so it goes up with the ticket
that found the problem.

To hand the sheet to somebody who is not at this terminal, `--pdf` writes the page exactly as it prints,
colours and all, and `--csv` writes each table as its own spreadsheet plus the ledger flat. Both land in
`.claude/exports/` and neither is committed: they are a rendering of the record, not a second copy of it.

A `bad-finding` also corrects the author's row: the sheet joins the two on the request, takes one finding
off what the author accepted there, and shows it as `wrong`. Nothing to reverse by hand. The third
charge, a finding argued down that then shipped, is the author's and not the reviewer's:

```bash
node "D:/tmp/zero-local/packages/procedures/scripts/review-ledger.cjs" --charge --kind authored --declined -R <owner>/<repo> --pr <n> \
     --reviewer <engine> --what "<the finding, and what it shipped as>" --ticket <ticket>
```

## What this skill never does

- Merge. Merging is its own approval, per request, in the conversation.
- Skip without the developer's pick, or pick the model for them.
- Write anything to the tracker.
