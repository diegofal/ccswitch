---
name: finish-ticket
description: "Close out a ticket after its pull request merges: verify the acceptance criteria for real, check the tracker did not move the ticket the wrong way, hand it over with the evidence and what it cost, log the work, delete the branch and worktree in every repository the ticket touched, and release any shared environment it was holding. Use when asked to \"close out ABC-123\", \"finish this ticket\", \"the PR merged, what now\", \"clean up this ticket\", or after merging a pull request. Every shared-surface write stays gated on an explicit yes, with two carve-outs: the environment label and the shared-environment release both go out on their own once the change is verified there."
---

# Finish a ticket

Merging is not finishing. This is the half that gets skipped, and each skipped step leaves a
different kind of mess: an unverified closed ticket, a stale worktree, a day with no record, or a
shared environment the rest of the team thinks is still busy.

The rules are canonical in the working agreements, under `docs.agreementsPath` in the home of record
(`docs.homeOfRecord`). This skill is the running order, not a second copy of them.

Run the steps in order. Do not batch the writes at the end: each one gates separately.

**On a base with a merge queue, `gh pr merge` queues the pull request; it does not merge it.** gh exits 0
with "will be added to the merge queue", and the pull request stays open until the queue merges it or
removes it. Wait for `MERGED` (`gh pr view <n> -R <owner/repo> --json state`) before any step below.
Never pass `--delete-branch` there: gh refuses it, and GitHub deletes the branch once the queue merges.
If the pull request leaves the queue unmerged, read why (the check that failed on its merge group, and
GitHub's reason on its timeline), fix it on the branch, and push; it is not finished.

**Under autopilot the yes is already given.** When the prompt carries a `Zero autopilot: ON` line,
each write below that would wait for an explicit yes (the handover, the usage comment, the log entry,
the cleanup) goes ahead with the recommended content, and the session says in one line what it
wrote. The gates still run and still refuse. What the line lists as still stopping, a production
deploy or a stakeholder decision among them, still waits for the person.

## 1. Verify the acceptance criteria, for real

**Open the plan's verification section and run those steps.** `<ticket>.md` under
`planning.planDirs` was written by `/start-ticket` step 5 before any code existed, and its steps
carry the environment, the data that makes the change visible, the command and what counts as a pass.
Run them in that order rather than deciding here what would be convincing: a session reconstructing
verification from the diff verifies what the code does, which is the one thing that cannot tell you
the code is wrong.

If the plan has no such section, say so and verify from the acceptance criteria, and treat that as the
first finding of the judging below.

Tests plus a real run wherever the criteria imply behaviour: correct amounts, an endpoint answering, a
job writing the rows it should. "It builds and the request merged" is not verification, and neither is
a green pipeline badge.

**If the change alters a screen, it is not verified until the screen has been driven.** Not "the tests
pass", not "the deploy is green", not "the page loaded". The mechanism is the repository's own
end-to-end harness, `project.repos[].e2e.command`, and not a browser tool a person looks through:

```bash
npm run e2e:auth        # where the harness needs a person's sign-in click; re-run when the session lapses
<the repo's e2e.command, with {env} as the environment the label will name>
```

**An unattended worker whose sign-in has lapsed captures it itself where the workspace opened that,
and asks nothing unless the capture fails.** Where `.claude/rules/worker-ceiling.json` lists
`sign-in-capture` in `unreserved`, the capture commands `environments[].signIn[].capture` declares
are a worker's, each run exactly as its prompt names it, `cd <the repository's main checkout> &&
<capture>`, with nothing else on the line. The capture signs in with the saved account by itself and
waits up to five minutes for the person to approve the second factor on their phone, which is a
notification, not a decision. So: start it in the background, write a `ZERO-NOTICE:` line ("approve
the Google sign-in on your phone for dev, started by <ticket>"), which lands on the ticket's feed and
is not a question, wait for the capture to exit, and run the verification at once: the session lasts
about fifteen minutes. Only a capture that exits non-zero is a question, with the options
`retry,skip`. On `skip`, or where the ceiling does not open it, the steps that need that sign-in are a
person's.

**A dev operation the verification needs is the worker's where the workspace pre-approved it, and it
asks nothing.** Where `.claude/rules/worker-ceiling.json` lists `dev-operations` in `unreserved`, the
operations `environments[].operations[]` declares on the environment a merge deploys itself
(`promotion: "auto"`), each idempotent and sending nothing outward by the runbook it names, are run
exactly as the worker's prompt names them, the whole line and nothing else on it, and reported in the
handover with what they printed. Any other operation on a shared environment, and every one on an
environment a person promotes, is still a person's, but for Terraform: where the ceiling also lists
`terraform-operations`, the environments declared with `kind: "terraform"` (never production) are
planned and applied by the worker in the shapes its prompt names, plan first, with the plan's summary
on the pull request.

Driving it means with data that makes the change visible. A control that only renders in a state the
environment is not in has not been verified by loading the page it lives on, and neither has a count,
an empty state, or a banner that never had a non-zero number in it.

**Tag the scenario and capture the screen.** The scenario that proves the ticket carries the ticket as
a tag (`@<ticket>`) and ends in a step that captures the screen at the moment the change is visible,
one capture per thing the handover has to show. Run only those, by filtering the harness on that tag.

The run leaves its report at `project.repos[].e2e.report` in the checkout it ran in, and step 3 reads
it. A change to a screen with no tagged scenario has nothing to hand over, and the block in step 3
will say so. Changes to an API, a job, a test or infrastructure keep the prose record and carry no
screenshots.

**If a control genuinely cannot be driven, stop and ask.** Name the control, say why in a sentence
that is about the environment rather than about effort, and get an explicit yes before handing over.
The reason has to be a fact about the environment: no data anywhere that makes the control appear, a
secret needed to create it, or the only real instance living in production. Then put that same
sentence on the ticket in step 3, so whoever tests it knows which part nobody has seen work. This is
the one place in this skill where "I could not" is an answer, and it costs a question rather than a
silence.

Write down what you ran and what you observed. That text is reused in steps 3 and 4.

### Then judge the steps themselves, and correct the plan

The plan's verification steps are a claim about how this change could be proved, made before the code
existed. Running them is half the job; the other half is saying whether they were the right steps,
because nothing else in this flow ever asks. Take each one and land it in one of four:

- **Held.** It ran and it proved what it said it would. Nothing to do.
- **Wrong.** It ran and proved something else, or it would have passed with the change reverted. This
  is the expensive one: a step like that made the ticket look verified when it was not.
- **Impossible.** It could not be run here, for a reason about the environment. Say the reason in a
  sentence and follow the "if a control genuinely cannot be driven" rule above, which costs an
  explicit yes rather than a note. **An impossible outcome step** (one marked `outcome:`, the step that
  shows the person the ticket is for doing their job) is never a note: either it becomes To test step 1,
  handed to a named person with the data to use, or it stops the handover until someone can run it.
- **Not enough.** It ran and held, and it left a control, a state or a number that the change touches
  unproven. Name what you had to run in addition.

**The record of what actually proved this change is the handover comment**, written in step 3, which
the ticket memory and the AI work record sit beside. That is where the next ticket of this shape gets
planned from: a grade nobody writes down is a first draft that gets copied forward, and the handover
comment is written at this moment anyway. **Correct the plan file itself only while its pull request is
still open**, as a commit on that branch before it merges. **Once it has merged, leave the file as it
is and never open a pull request to correct it**: a docs-only request whose whole content is the grade
costs a branch, a review round and a merge, and says nothing the handover comment does not. Between
2026-10-10 and 2026-10-16 one workspace opened more than ten of them.

**Then report the difference, in the chat, before drafting anything.** Which steps held, which did not,
and what you ran instead. A verification you had to invent because the plan named none is itself the
finding, and so is a step that would have passed with the change reverted. Step 3 carries this onto the
ticket.

**Then grade the plan review against it**, when the plan carries a `## Plan review` section. Write one
line in the handover comment (and in that section too, under the same rule: only while the pull request
is open): `Handover: <n> held, <n> wrong, <n> impossible, <n> not enough; the review flagged <which of
the wrong ones, or none>.` A step graded wrong that the review passed is what that reviewer missed.
This is the only ground truth a plan review ever gets, and a sheet of plan reviewers is read off these
lines once there are enough of them.

If verifying turned up a document that lies, fix it now, in its own pull request. This step is a
backstop and not the mechanism: the documentation a change makes stale is named in the plan and lands
in the step that makes it stale, so anything still stale by the time you are here already escaped once.

### Then the Outcome line, the draft, and the completeness review

**The status comment carries exactly one Outcome line**, and `ticket-handover.cjs` and the handover move
both refuse without it:

- `Outcome: proved on <env> (<record ids>)`: the outcome step ran, here are the records it was seen on.
- `Outcome: <person> runs To test 1`: it could not run here, and that named person runs it.
- `Outcome: n/a, <why>`: the ticket has no user outcome to prove, and why (a docs change, an internal tool).

The line sits on its own anywhere in the comment, before or after the evidence block, and may say more
after its required parts (`Outcome: Dana runs To test 1 with the October statement`).

**A verification step a person skipped on the board is never proved.** The checker reports it
`waived by <person>` (their Skip, or their Finish before the handover). Name it in the status comment as
skipped by them, with their words, never as passed; where it is the outcome step, the Outcome line is
`<person> runs To test n`. The skip waives that step and nothing else: the block of the ticket's tagged scenarios
that did run goes on the ticket as always (step 2). `ticket-handover.cjs` takes the skipped steps from the board's
Skip record, not from the comment, and ticks a missing block only when every plan step that runs the ticket's tag was
skipped there.

**Then draft the status comment to a file, and have it reviewed before anything is posted.** Step 3
says what the comment holds. Run
`node "D:/tmp/zero-local/packages/procedures/scripts/completeness-review.cjs" <ticket> --status-file <draft>`. A fresh reviewer reads the
ticket, its acceptance criteria, the plan, the merged diffs and your draft, and says what is not built for
the person, what they cannot use, what the draft claims that is not so, which To test step its reader
cannot run, and which question for the owner it does not ask. It is the ticket's last read, so it waits for the ticket's open pull requests (the day's work-log one aside): a worker is held with exit 5 until they merge, and a person is warned. Where every merged pull request of the
ticket was read for completeness before it merged (its head carries a green `completeness` status, or it
changed no source file), what is built was judged then, and this read asks about the draft's prose only;
otherwise it asks the full question and the record names the pull requests no read covered. Answer every finding with `--answer <n>`: `fixed <pr>`, `declined <why>` or
`deferred <new ticket>` (the new ticket's description, or the first line of one of its comments, says `Deferred from <ticket> completeness review`).
A `fixed` answer (`#123`, `owner/repo#123` or the pull request's URL) is checked with the forge and
refused unless that pull request merged in this workspace's repositories after the review: a fix lands
after the finding. While the fix is still in review, answer `fixing <pr>` with its open pull request: the
finding stays open and the gate holds, but nobody is asked to decline or defer it, and it is answered
`fixed <pr>` once that pull request merges (`--settle`, which `--status` and a review run first; the board
runs it while the card waits). A pull request closed unmerged drops the pledge. Where the finding is a decision a
stakeholder owns and you already asked them, as a `--kind question` comment on the ticket, answer
`asked <what this question decides about the finding> [comment <id>]` with that comment's id (or its first 8
characters or more) and a sentence saying what the question decides, which the board shows beside the wait: the finding
stays open and the gate holds, nothing is declined or deferred, and `--status` names whom it waits on and until when
(`finishing.review.askedWaitDays` working days, 2 unless set). The script checks the comment itself: on this ticket,
written by your own tracker account, recorded on this machine as sent as a question and to whom (a stakeholder, not a
teammate in `team.authors` unless they are the outcome owner), with a link, and with no reply yet; each refusal says
which and what to do (post the question with `tracker-write.cjs <ticket> --comment-file <question> --kind question`, or
answer from the reply). When they reply, in the question's thread or in a comment of their own on the ticket (one
such comment ends every question to them asked before it; only they end it: anyone else's comment in the thread, a
teammate's, a bot's or another stakeholder's, ends nothing), the
board's `--settle` drops the wait and names the reply by its comment id and author, on the card and in its output: on
Continue, read it and answer the finding from it, `declined <why> [comment <the reply's id>]` where it decides it (the
`--pr` the line names, on a pull request's record; a teammate's comment is refused as the deciding one), or build what
they decided. If the reply does not decide this finding, you may ask once more, with a question posted after the reply:
a finding is asked at most twice, and a third `asked` is refused, so you propose your answer, or answer `none <why>` when you have nothing to propose, and the person is asked. With no reply by the deadline, or the
question deleted, the finding goes back to the person, the reason said. A false claim, an unrunnable To test or an unasked question for the owner is fixed by rewording the draft, answering `fixed draft`, and
re-running the review on the new draft. The review counts for this status comment only: one recorded more than a day ago is
read as missing, and so is one of a different draft (the gate compares the reviewed text with the posted
comment, spacing aside), so post the text you reviewed, or run it
again on the new one. A finding left unanswered is carried into the next review, still open; one a
person declined or deferred is carried too, answered as it was, and the reviewer is told it is decided,
so a re-review does not raise it again. A fixed finding is not carried: if the gap is back, it is a new finding.
A finding raised again on the same criterion is one finding, carrying the new read's words; an open one the new read
did not raise stays open, and `--status` says "not raised by the read of <day>", and of a proposal made before that
read, "proposed before the latest read" (the board prefills neither). Where a handover `false-claim` finding says a
reply or a report was posted that is on the ticket now, posted by you since the read that raised it, answer
`--answer <n> "posted <what you posted, in a sentence> [comment <id>]" --status-file <draft>`, one command (with no
comment id, a comment this machine sent on the ticket since that read stands for it, and the record keeps which). The
script checks the comment (yours, on this ticket, posted after that read, not held or kept), then runs the review once
more on the draft, the one way it reads again over open findings. A false claim that read does not raise again is
closed: not carried, never declined. One it raises again stays open and is the person's on the card, and `posted` is
spent on it: it is given once per finding, a second is refused with no read, and so is a plain re-run. A tracker that
cannot be read holds it (exit 5), and a reviewer that fails writes nothing, so nothing is spent; nor is it spent on a
finding the read does not carry because the read before it ran with nothing merged. It is refused on any other kind (an
unbuilt criterion or a case it cannot do is fixed, or declined by a person; a draft's other findings are yours to
reword), on a pull request's record, and on a finding already answered or pledged. Where another bug finding's gap is a
comment on the ticket now, propose `declined <where it is now>` for the person's card. Do not ask the person to run the review again for you: a re-read is their own
choice, never a step you hand over.
The line it prints once all are answered, `Completeness review: <reviewer>, <n> findings, all answered`, is the
record's, for you: the gate reads the record, so the status comment carries no copy of it (a count pasted there
changed between two reviewer runs, and the one-character fix was posted to the stakeholder twice). A worker's handover is refused until every finding is answered (a person's is reminded).

**A merged pull request's finding with nothing on it is yours to answer once, first.** Once a pull request merged with
a bug finding of its build read open and no proposal on it, the board lays it as yours on Continue ("the agent answers
this finding first, on Continue") before any person is asked. Answer it once, on that pull request's record
(`completeness-review.cjs <ticket> --pr <owner/repo#n> --answer <n> "<answer>"`): `fixing <open pr>` or
`fixed <merged pr>` when you build it in another pull request (never the merged one it was raised on); `declined <why>
[comment|record|plan ...]` or `later <why> [plan ...]|[pr ...]` citing where a person already decided it; `asked <why>
[comment <id>]` naming the question you posted to the outcome owner; an uncited proposal, which is kept and handed to the
person; or `none <why>` (a sentence) when you looked and have nothing to propose, which answers nothing and is shown to
the person beside the finding. Whichever you write ends your pass, and the finding is the person's next, the form
prefilled with your proposal where there is one (a proposal and `none` replace each other: the finding says one). A run
started after the board offered the pass that ends without touching it ends the pass too, and so does no run taking it
within the board's wait: the board records either, and the person is asked. There is no second pass.

The handover read's findings get the same one pass, once that read was handed merged work: a bug finding with nothing
on it is laid as yours on Continue before any person is asked. Answer it on the handover record, with no `--pr`
(`completeness-review.cjs <ticket> --answer <n> "<answer>"`): the same answers, except that `later` is not one (the
handover read is the ticket's last). No false claim is in the pass, so `posted` is not one of its answers: a false
claim you have not argued against is yours to reword already, and `posted` is offered on that block.

**A bug (an unbuilt criterion, a case it cannot do, a false claim) is declined by a person, or by you with a
citation.** You never defer one. Where a person already decided it and you hold where, decline it yourself and cite
that place at the end, in brackets, in one of three forms the script checks:

- a tracker comment someone other than you wrote, on this ticket or on the one named:
  `--answer 1 "declined the stakeholder asked for the PDF only [comment ABC-124#f3d849d4]"` (the comment's id, or
  its first 8 characters or more; `[comment f3d849d4]` for one on this ticket);
- a records file, by its path under the records dir:
  `--answer 2 "declined staging has one test account, recorded [record ABC-123/2026-11-04T05-00-00Z-dana-decisions.md]"`;
- a heading (or a line number) of this ticket's plan file:
  `--answer 3 "declined the plan puts data age out of scope [plan docs/plans/ABC-123.md#Out of scope]"`.

A citation that resolves records the decline as yours, with the citation, and the record's line says how many were
declined by the worker on cited evidence. One that does not resolve is refused as an uncited one is: your answer is
kept as the finding's proposal, the person answers it on the ticket's card, and you end with the `ZERO-WAITING:` line
the refusal names. A comment you wrote yourself never counts. If the tracker or the records repo cannot be read, the
script holds the answer (exit 5): give the same answer again later; it is not a refusal.

Step 3 posts the reviewed draft, with the rest of the handover, once the person has said yes.

## 2. Did opening the pull request move the ticket the wrong way?

**Merging does not close a ticket** where `tracker.autoClosesOnMergeKeyword` is false, which is the
usual case. The move that does happen is on **open**, and it goes backwards as often as forwards. A
bare ticket identifier anywhere the tracker scans links the request and moves the ticket: a ticket can
be knocked out of the handover status twice by work-log requests, and out of its approved status by a
documentation request carrying the id in its title.

So read the ticket's current state and assignee now, and ask whether the request put it there:

```bash
node "D:/tmp/zero-local/packages/procedures/scripts/tracker-write.cjs" <ticket>
```

One line back, which is the point: the tracker's MCP `get_issue` echoes the whole issue into the
context and every later turn re-reads it, and this step needs two fields.

- **Moved forward, and step 1 has passed.** Leave it for step 3.
- **Moved forward, and step 1 has not passed.** Move it back to `tracker.activeStatus` and finish
  verifying.
- **Moved backwards**, out of `tracker.handoverStatus` or `tracker.approvalStatus`, because this
  request or a sibling documentation or work-log request named the ticket: put it back where it was.
  Undoing somebody's sign-off silently is the worst version of this. Out of the handover status, the
  status and the assignee go back together, by the handover's own rule (`handover.assign`), in one
  write that posts nothing else:

  ```bash
  node "D:/tmp/zero-local/packages/procedures/scripts/ticket-handover.cjs" <ticket> --put-back
  ```

  The tracker may have given the ticket to whoever opened the request; a move of the status alone
  leaves it there.

Then leave it at `tracker.handoverStatus` for step 3. A ticket is not verified because it says done,
and re-closing it yourself is the thing step 3 exists to stop.

**This check is not finished here.** The requests that flip a ticket most often are the log and
documentation ones you have not opened yet, so step 4 ends with the same read again. Doing it only here
is what lets a handover be undone a minute after it is made.

## 3. Hand the ticket over, with the evidence

**Hand it over where and to whom the config says**, with the ticket left at `tracker.handoverStatus`.
The `handover` key is opt-in; with none, the gate asks for neither of the two below, and the one command
still assigns the owner. `handover.rung` is the environment the ticket is verified on before it is handed
over (unset, none is asked for and the handover follows the merge); a rung above it is promoted from the
board after the handover and is the owner's To test, never a wait of yours. `handover.assign` is `owner`
(the default under the key: the handover assigns `tracker.outcomeOwner`, which is what actually hands the
decision over; a verified ticket in review assigned to the engineer who wrote it is waiting on nobody) or
`keep` (the assignee is left, and the posted handover is the handover).

**Draft all of it in the chat first, and get an explicit yes for these writes.** Posting to the tracker
is a write to a shared surface; a broad "close this out" authorizes the work and the draft, not the
write. The environment label is the one exception, and it is marked below.

**Read the plan aloud before drafting.** `<ticket>.md` under `planning.planDirs` is what
`/start-ticket` step 6 wrote before any code existed. Say in the draft where it and what shipped
differ; fix the file only if its pull request has not merged yet, and otherwise let the draft carry the
difference (step 1 says why). If there is no plan file, say so rather than reconstructing intent from
the diff. This is the moment that makes the plan file worth keeping, because
a stale plan is only visible if something reads it at the end.

**Read its `## Slices` back against what shipped**: how many pull requests the plan promised and how
many merged, each with its source lines as the reviewers' record counts them (additions plus deletions
over source files only, the count `lib/change-size.cjs` names on a push). A slice that grew past
`size.remind` in the workspace's `.claude/rules/review-tiers.json`, or a ticket that shipped as one
request where the plan promised three, goes in the draft as a difference, the same as any other.

**Carry step 1's verdict on the verification steps into the draft**, in a sentence: which of the planned
steps held, and what was run instead where one did not, with the `Handover:` grade line when the plan was
reviewed. This is the record of the proof; a merged plan file is not rewritten to carry it. A reader deciding whether to trust this handover
is deciding how it was proved, and "verified" with no account of what was actually driven is the claim
the drive-the-screen rule exists to stop.

**Draft from the ticket memory, the one account of the ticket's runs**, when this machine keeps one:

```bash
node "D:/tmp/zero-local/packages/procedures/scripts/ticket-memory.cjs" <ticket>
```

It prints `.claude/tickets/<ticket>/memory.md`, which every supervised run appended to: **Done** (the facts
with their pull request and commit links), **Learned** (quirks, flaky tests, data needs, decisions and
why), **Open** (what is left, by kind), **Asks** (each question and its answer) and **Last run**. What is
done, what is open and what was decided in the status comment come from there and from step 1's
verification, not from a second reading of the transcripts, so the handover and the runs tell one story.
Exit 1 is no memory here (a ticket worked by hand, or on another machine): draft from the diff and the
verification as before. Read it, never paste it: the memory is machine-local working notes, and the
status comment is a status record a stakeholder reads.

**Six things go on the ticket here, and `ticket-handover.cjs` reads each of them back.**

1. **The status comment**, one per ticket. `tracker-write.cjs <ticket> --comments` lists what is there;
   update an existing one in place with `--comment-file <path> --kind handover --comment-id <id>` rather than adding a
   second the reader has to choose between. The script holds you to it: once the status comment is posted, a
   `--kind handover` without `--comment-id` is refused, names the comment to edit, and posts nothing. That
   includes a run that last saw its handover held: the person's press may have posted it since. Stale sentences are replaced by true ones, with no
   "Correction to the above": a status reads as of now, and candour about what changed belongs in the
   work log. It is a status record in no assistant voice: what is done, what is open, what an open item
   waits on, what is plainly **not** this ticket, and the decision as an ask, each against a record id,
   a timestamp or an environment.

   **An edit notifies nobody, so reply to the stakeholders first.** Before editing the status comment,
   read every stakeholder comment newer than it (`--comments` lists them with their dates; a comment of
   yours or a teammate's is not one). Reply in each thread, in your own words, saying what the edit
   changes for them:

   ```bash
   node "D:/tmp/zero-local/packages/procedures/scripts/tracker-write.cjs" <ticket> --reply-to <comment id> --comment-file <reply>
   ```

   That is one `reply` to a stakeholder through the same door as every write: held, it waits on the
   board like any other message, and the press that approves it posts it in the thread. The author's
   mention is put at the top when the reply lacks one, and nothing else is added. Then edit the status.

   When their comment needs nothing back (it picks the option you said you would build, confirms, or
   thanks), put a 👍 on it instead of words; it is the same `reply` through the same door, and it answers
   that comment:

   ```bash
   node "D:/tmp/zero-local/packages/procedures/scripts/tracker-write.cjs" <ticket> --reply-to <comment id> --react
   ```

   The 👍 is put on once. The ticket is read first: with ours on the comment already, or the same 👍
   held for approval, it says so in one line, holds nothing, asks nobody and exits 0, so asking again is
   never a second approval. `--comments` shows the 👍 on each comment and by whom, `(ours)` beside one
   that answers it.

   Reply in words when it changes the work, asks something, or reports results.

   The read-back's `replies` line shows any thread you missed. On one ticket (2026-10-29) the stakeholder
   posted staging results as a comment of their own; the status comment, created the day before, was
   updated to answer every point and sat above theirs, so their comment read as unanswered, to them and
   to the operator.

   **That list is what the comment answers. It is not a set of headings.** A comment with a section per
   item reads as a form, and the reader scrolls past the structure to find the ask. Write it as one
   person's short note: the ask, a line on why it matters, what happens if it is late. One heading earns
   its place, the numbered **To test** block the agreements require: what the reader does, in order, and
   what they should see when it works. Say what is not this ticket in a sentence, not in three sections.
   The reader runs the To test alone, without an engineer: no step says "ask <Name> for" something,
   and each step names the record or the URL to open. The read-back counts an "ask <Name>" step as a
   hole and refuses the handover on it; a shell command or a step with nothing to open prints a warning.
   The comment carries the one Outcome line from step 1, which the read-back ticks as its own `outcome` row.

   **Brief: about 150 words above the To test**, unless the workspace sets the handover another voice
   (the team's `outbound.voices.handover` in the Zero config, this machine's in `.claude/cockpit.local.json`;
   a worker's terms name the one in force). The reader is the person the ticket is
   for, and a handover that runs to six hundred words is one they skim; the ask, why it matters and
   what is not this ticket fit in a paragraph or two. The To test is counted in steps, not words:
   Brief 5, Standard 10, Detailed 20; the evidence block below it is not counted. A handover over 1.5
   times either target (more than 225 words above the To test, or more than 7 steps, at Brief) is
   held for a person's approval even where handovers are Allowed, with the reason on the board
   ("over length: 400 words against a target of 150 (Brief)"); nothing is cut, and Approve posts it
   as written. So write to the target: a held handover waits for a person, a short one does not.

   It is posted as a `handover`: `--kind handover`. The script checks it is one (the To test block, one
   Outcome line, no step that sends its reader to a person) before anything is sent, and a body that
   fails the check is `other`, which stays on the board.
2. **The evidence block**, for a change to a screen, under the ask:

   ```bash
   node "D:/tmp/zero-local/packages/procedures/scripts/ticket-evidence.cjs" <ticket> --report <checkout>/<e2e.report> --upload
   ```

   Render from the claim check's report when the board's claim check ran the scenarios: its last round
   kept each step's Playwright JSON (`step-NN.playwright.json`, under
   `~/.claude/zero/hosts/board-tests/<workspace>-<ticket>-check/<run>/round-<n>/`), with the screenshots
   copied beside it, and the rework turn and the card's Tests panel (Copy block command) name it with the
   command to run. That run is the one that was judged. Run the scenarios yourself, for
   `<checkout>/<e2e.report>`, only when no claim check kept a report of them (none ran them, or its
   Playwright wrote no JSON there). A plan step that runs the scenarios and then this script needs no
   `--report`: under the claim check the script reads the file the check told Playwright to write
   (`PLAYWRIGHT_JSON_OUTPUT_FILE`) whenever it is there, and `--report` only when it is not.

   It renders each scenario in the workspace's evidence format, with the screenshots under them:
   plain numbered steps by default, the scenario's own Given/When/Then where the team or this machine
   set `gherkin` (Settings › Communication). `--format steps|gherkin` overrides it for one run. How
   much of the run the block says is the evidence voice, this machine's over the team's (Settings ›
   Communication; a worker's terms name the one in force): **Brief**, the default, is the opening
   line and one line per scenario, its title and outcome, with the last screenshot it captured;
   **Standard** is each scenario's own steps, one line each, without the Background, and every
   screenshot; **Detailed** is every Background step and every step, and every screenshot.
   `--length brief|standard|detailed` overrides it for one run. The uploads are `evidence` writes,
   checked and decided like any other, and only the screenshots the block shows are uploaded.

   It prints where and when the run happened, each tagged scenario at the length in force, and its
   screenshots in place, uploaded to the tracker by the script itself through the adapter's own
   upload. **Paste the block whatever the result.** It is the record of the run: a failed or skipped
   scenario is a row of it, with its outcome (and, at Standard or Detailed, the step it failed at), and the block opens "Not a
   verification" with the counts; the status prose above it names what is open and why. It exits 0
   once it rendered a block (a tagged scenario in the report) and every upload answered, whatever the
   verdict. Exit 1 means there is no block to paste: no report (run the scenarios, or pass
   `--report`), no scenario tagged `@<ticket>` in it, or an upload that failed (run it again). It
   never means a failed scenario keeps the block off the ticket. Only an all-passed run opens
   "Verified on", which is what verifies the handover rung. No MCP, no
   `curl`, no person: a handover without its pictures is a handover a worker could not finish
   (2026-10-18). Two things the script gets right and a hand edit will not: the asset URL goes in
   **bare**, because the signature a comment reads back with expires in minutes, and no attachment is
   made from the upload, because an attachment is a card in the ticket header rather than the image
   under the step that produced it. **The ask has to stand on its own above the block**: the read-back
   takes the status comment to be the prose before the first evidence header, so a comment that is only
   the block ticks evidence and leaves the status blank. **Paste the block whole**, its last line
   `` `zero:evidence …` `` included: that line names the uploads the comment shows, and without it the
   board reads the screenshots as shown on no comment.

   When the outcome is a file rather than a screen (a CSV, JSON, xlsx or PDF, such as a receipt), attach the file itself
   with `ticket-evidence.cjs <ticket> --file <path> [--caption <text>] --env <environment> --upload`,
   one `--file` per output; a CSV or JSON file also gets a short redacted excerpt in the block. When the
   acceptance criteria name a screen or a file output, this block is required, not informational.
   When that output cannot be attached from here, either the person in the Outcome line attaches it
   when they run To test 1, or the status comment says `Evidence: n/a, <why>` (for example private
   data, or a file too large). `Outcome: proved on` waives nothing: it ran here, so attach what it
   produced.
3. **The cost record**, its own short comment opening with the `tracker.usageMarker` marker, from

   ```bash
   node "D:/tmp/zero-local/packages/procedures/scripts/ticket-usage.cjs" <ticket>
   ```

   and edited in place on a re-run. Never folded into the status comment, which is prose you rewrite
   wholesale on every pass. It is on the ticket because a dashboard can only scan its own machine's
   transcripts, and an unrecorded ticket and a free one draw identically. `ticket-usage.cjs --check`
   names anything handed over without one, at session start and from the push gate; a mention there is
   this step skipped, not another way to do it.

   **Write it whatever the setting: the record is the file, and posting it is the notice.** Where the
   workspace sets `records.dir`, `--post` writes the cost line as a file in the team's records
   repository first (`<records.dir>/<ticket>/<stamp>-<author>-cost.md` on the author's day branch,
   `scripts/lib/records.cjs`), and `usage-gate.cjs` and `ticket-usage.cjs --check` read it there, from
   GitHub, on every machine. When GitHub does not answer for a ticket, `--check` lists it as not
   checked, with the reason, and lets the push go; that line is no skipped step.
   The setting (`outbound.kinds.cost`, the team's in the Zero config or this
   machine's in `.claude/cockpit.local.json`) decides only whether the ticket is told: Off posts nothing and exits 0, Approve
   waits for one press on the board, Allowed posts it. None of the
   three holds the handover back, and none is the operator's step: never ask anyone to post a kept
   record or to change Settings › Communication.

   A project with no `records.dir` keeps its records as ticket comments. There Off keeps the line on the
   board, where no gate reads it, and the line `--post` prints says so; `usage-gate.cjs` lets the
   handover go with an events row saying why. Held for Approve with nothing pressed, the gate refuses
   the move until a person presses Approve and post or Keep on the board: say in the report that the
   cost record waits there.

   `ticket-usage.cjs` takes each session's tokens and dollars from its OpenTelemetry usage, which the
   Zero process receives and keeps on this machine, falling back to this machine's transcript only for a
   session OpenTelemetry did not measure; each session's line says which.

   **Beside it, the ticket's AI work record**, when the workspace sets `records.dir`:

   ```bash
   node "D:/tmp/zero-local/packages/procedures/scripts/ticket-record.cjs" <ticket> --dir <the day-log worktree>/<records.dir>
   ```

   **Name the day-log worktree with `--dir` whenever the day log is one.** Run bare, the script writes
   under `records.repo`, which is that repository's main checkout: a file there is on no branch step 4
   commits, and it stays behind as an untracked file in a checkout other sessions share. Bare is right
   only when the day-log branch is checked out in `records.repo` itself.

   It builds the record from what this machine already keeps (the ticket-sessions record, the same usage
   reading as the comment above, and Zero's events file for its gates' verdicts, the pull requests and the
   review rounds), checks every value against the record's allow-list (a value that does not match is
   dropped and counted, never written), and writes this machine's own file,
   `<records.dir>/<ticket>/<machine label>.md` in `records.repo`, labelled by `--machine` or the host name.
   One file per machine, so another machine's record is never touched and two authors' day-log branches
   never conflict on it. A re-run with no new facts leaves the file as it is, its stamp included. The
   procedure steps, integrity anchors and unattributed sessions an older record carried are no longer
   included; the file's header says so. The file is not a tracker write
   and needs no yes here; it is committed in step 4, on the day-log branch. Where this machine keeps the
   ticket memory, the record carries its share in a section of its own: how many runs, fresh and resumed,
   and the pull requests and commits it links, each checked against the same allow-list; its prose stays
   on the machine.
4. **The environment label**, `environments[].trackerLabel` for the environment the merge reached, with
   `tracker-write.cjs <ticket> --label +<child>`, which drops any other child of
   `tracker.environmentLabelGroup` and writes the whole set back (the MCP's `labels` argument would
   replace every label on the ticket). **Confirm the change actually reached that environment first:** a
   merge starts an automatic deploy and does not finish it, so read this merge's deploy announcement and
   check the health endpoint reports a version at or past the merge commit
   (`environments[].versionAssertion`). This is the one write here **not** gated on the yes, the label
   being a fact about where the code is rather than a judgement. Write it and report it. A change that
   deploys nowhere, workspace config or a documentation request, carries no label.
5. **The state** and 6. **the assignee**, in one command and last, because the others gate it. **Not
   before step 1 has concluded against the environment the merge deployed to**: a merge starts a
   deploy and does not finish it, so the move waits for the deploy to finish, the verification steps
   to run there (or be handed to a person by name), and the status comment to say so.
   `usage-gate.cjs` refuses the move while the ticket carries the cost record and no status comment
   from the last day, and a status comment is one carrying the numbered To test block, not any long
   comment; a worker once handed a ticket over a minute after its merge, before the dev deploy had
   started, with the cost record alone. It also refuses a status comment with no valid Outcome line
   (step 1), a To test step that sends its reader to a person, and a missing evidence block the
   acceptance criteria require; a worker is also refused until the completeness review is answered.
   Where the config writes `handover.rung`, it refuses a move with no `Verified on **<rung>**` block from the last day (or the status
   comment's `Evidence: n/a, <why>`), and, under `handover.assign: owner`, a move whose same write does
   not assign `tracker.outcomeOwner` to a ticket that is not already theirs: the state and the assignee
   are one command, below, never two.

It is a write to a shared surface, so it waits for the yes above.

**In this order: the cost record, the evidence, the status comment, the label, then the state and
the assignee last.** `ticket-usage.cjs <ticket> --post` writes the cost record line itself, as a
`cost` message; where the workspace keeps the record off the ticket (`outbound.costRecord: "records"`)
it stays in the records repository, written there as every record is, and the usage gate and the
read-back read it there. Nothing in a tracker is atomic, so each write leaves a receipt in
`.claude/events.local.jsonl` (`sent`, `held`, `kept`, or `uncertain` when the tracker did not answer
and the write may have landed; the next attempt reads the ticket back before it posts again). A
cost record that is Off, or kept on the board by a person, does not hold the handover back (step 3).

```bash
node "D:/tmp/zero-local/packages/procedures/scripts/tracker-write.cjs" <ticket> --comment "<the cost line>" --kind cost [--comment-id <id>]
node "D:/tmp/zero-local/packages/procedures/scripts/tracker-write.cjs" <ticket> --comment-file <drafted status> --kind handover [--comment-id <id>]
node "D:/tmp/zero-local/packages/procedures/scripts/tracker-write.cjs" <ticket> --label +<environment child>
node "D:/tmp/zero-local/packages/procedures/scripts/tracker-write.cjs" <ticket> --state "In Review" --assignee <stakeholder>
```

**The status comment is a record too, and a held or kept one is handed over.** Where the workspace sets
`records.dir`, the comment write puts the status comment in the records repository first, whatever the
setting, and the gates read that file as the ticket's status comment: Outcome, To test, the
completeness hash. So the state move after it is judged on the handover, not on whether the ticket was
told:

- **Allowed**: posted, then moved.
- **Approve**: the write prints `held for approval: <outboxId>, on the board` and exits 0. The post
  waits for one press on the board (`tracker-write.cjs --send <outboxId>`, run by the board's press,
  which checks the approval is a person's, sealed by the board with a signature that verifies, and that
  the body is the one approved);
  nothing else waits on it. Make the move, say in the report that the post waits for that press, and
  carry on with step 4.
- **Off**: nothing is posted, and the write exits 0. Make the move as well.

Where `status` itself is Off, the move prints `not moved (status is Off here)` and exits 0: the ticket
stays where it was on the tracker, which is what Off chose, and the handover is done in every gate's
eyes. Say "handed over; tracker not moved" in the report; nobody is asked to move it.

A project with no `records.dir` keeps the status comment as a ticket comment only: there a held one is
no status comment yet, and the usage gate refuses the move until it is sent. Say in the report that the
handover waits on a person's approval on the board. Never post a held message another way: the tracker
MCP's comment tools are refused for exactly that reason (`tracker-mcp-gate.cjs`).

**Read its `what took longest` sheet before you move on, and carry into the report the dearest row that
is an operation.** Not simply the top row: on a talk-heavy ticket that is the model writing, which is
honest about where the clock went and is not a thing anybody can go and look at. On a ticket that ran
its suites in the background the top row is `waiting on a background task`, which is the same kind of
row for the same reason: the session sat there, and the run it sat for is on the sheet under its own
name a line or two below. The record line drops both, so a report naming either disagrees with the
ticket. The activity split says the
ticket went on testing; the sheet says it went on one suite taking six minutes a run, and only the
second is something anybody can act on. The written line carries that one operation as its `longest`
clause, which is how it reaches the other machines, and the rest of the sheet stays a command away. If
the top row is a surprise, say so in the report in one sentence: a slow thing nobody knew about is worth
more than the total it sits inside.

Each command prints the ticket as it then reads. The move is refused while no comment carries the cost
record, by the same check the MCP hook runs, so that order is the order that works; the MCP stays for
the screenshots. **It is refused a second way: a stakeholder decision on the ticket with no page
recorded for it.** A rule settled in a ticket comment reaches `docs.decisionsPath` by accident
otherwise, in a request somebody wrote by hand after noticing. So before the move:

```bash
node "D:/tmp/zero-local/packages/procedures/scripts/decision-check.cjs" <ticket>
node "D:/tmp/zero-local/packages/procedures/scripts/decision-check.cjs" <ticket> --record "<id>=<page under docs.decisionsPath> · <repo>#<pr>"
node "D:/tmp/zero-local/packages/procedures/scripts/decision-check.cjs" <ticket> --record "<id>=nothing to record: a question, not a rule"
```

It lists every stakeholder comment that reads as a decision or a definition, with its id and the
sentences, and it lists generously: answer each once with a page and the pull request that adds it,
opened here if it does not exist yet, or "nothing to record" with a reason. A sentence that is not a
decision costs one line; a decision it missed costs what building the opposite of a settled rule costs.
The record is one `zero:decisions` comment, edited in place on a re-run, and it rides this step's yes.
The same check refuses `gh pr merge`, where `DECISION_GATE_SKIP="<why>"` is the recorded override.

**Record it whatever the setting, and then go on: a record kept in the records repo is the record.**
Where the workspace sets `records.dir`, `--record` writes the decisions record as a file there first,
and the decision gate reads every copy, the files and any tracker comment, and counts an answer given in
any of them; it still refuses a decision no copy answers. Off posts nothing, Approve waits for one press
on the board, Allowed posts it; `--record` exits 0 for all three, and none holds the merge or the
handover back. Never ask a person to send a kept record, or to change Settings › Communication.

A project with no `records.dir`: with the decisions record Off, or a held one kept on the board by a
person, the record never reaches the ticket, and the decision gate lets the merge and the handover go
without it, with an events row saying why; the record stays on the board, under the card's Messages.
Held for Approve with nothing pressed yet, the gate refuses until a person presses Approve and post or
Keep on the board, so say in the handover that it waits.

**Then read the ticket back, and do not leave this step with a blank tick.** Six writes under one yes is
how one gets dropped, and the one that gets dropped is the cost record, by sessions that had this page
in front of them.

```bash
node "D:/tmp/zero-local/packages/procedures/scripts/ticket-handover.cjs" <ticket>
```

One line per write: status, assignee, status comment, environment label, cost record, evidence block,
plus two lines that read the status comment: its Outcome line and whether its To test can be run, and
a `replies` line naming each stakeholder comment newer than the status comment with no reply from you or
a teammate in its thread and no 👍 of yours or theirs on it (a 👍 answers it; another emoji does not). A `[ ]` is a write this step skipped; make it and read again. It writes nothing, asks nothing, and exits 1
with a hole. A tick on the status comment and the cost record means written in *this* pass, within the
last day, so a comment from a previous pass does not count and the order of the writes does not matter.
The `[-]` on the evidence and environment lines is informational (the evidence line is required
once the acceptance criteria name an output), because whether a ticket needed either
is a fact about the diff: no block is right for an API, job or infrastructure change and a hole for a
change to a screen; no label is right for a change that deploys nowhere and a hole for one that reached
an environment. Paste its output into the report, so what was handed over is what the ticket says rather
than what you remember writing.

**If this ticket was a bug fix, ask where the bug came from, and charge it if a review put it there.**
This is the one moment anybody is in a position to: the fix is written up in front of you, the cause is
fresh, and nobody will be asking again. Three questions, and you only ask when the answer could
plausibly be yes:

- Did a previous review ask for a change that turned out to be the thing that broke? That is a
  `bad-finding`, and it charges the reviewer that raised it and the person who accepted it.
- Did this defect ship through a pull request whose `code-review` status was green? That is a `miss`,
  and it charges whoever reviewed that head.
- Did a review raise this exact defect and the developer argue it down? That is the author's, not the
  reviewer's: `--kind authored --declined`, with the reviewer that raised it named. It is the only
  authored charge filed by hand; accepted findings are charged by `review-pr.cjs` at the fix round.
  Without this question, arguing findings down would be free, and the sheet would reward it.

**File a miss yourself, here, without asking.** When the bug traces to a request that shipped through a
green review, find the reviewer in the rows for that request in the reviewers' record, charge it in this
step and report it done; do not hand it to a person as a to-do, which is how none of them get filed. A
miss is the one measure of what a green review let through. The exception is a session registered as an
autopilot worker, where `--charge` is refused and a shell command typed into that terminal runs as the
worker too: there, hand a person the filled-in command to run from their own terminal, not a request for
permission. The miss is its own charge, filed against the reviewer that read that head, and it is not the
`bad-finding` command below:

```bash
node "D:/tmp/zero-local/packages/procedures/scripts/review-ledger.cjs" --charge --kind miss -R <owner>/<repo> --pr <n> \
     --reviewer <engine> --what "<what shipped through a green review>" --ticket <ticket>
```

```bash
node "D:/tmp/zero-local/packages/procedures/scripts/review-ledger.cjs" --charge --kind bad-finding -R <owner>/<repo> --pr <n> \
     --reviewer <engine> --what "<what the finding asked for, and what it broke>" --ticket <ticket>
```

The reviewers' record is `.claude/review-ledger.jsonl` in the workspace root and it is committed:
`--charge` pushes the row onto a rows branch itself, the step every review pass ends on, and prints the
`gh pr create` line for that branch. While an earlier rows branch of yours is unmerged it refuses in one
line and the row waits in the root for the first pass after that merge. It is not a tracker write and
does not need the yes above, but do not invent a charge to fill the sheet: a record with guesses in it is
worse than a short one, because the demotion it drives is a default other people then work under. If
neither question has a clear answer, file nothing.

**Land the rows before the ticket is finished, not at the next pass.** Every review pass and every charge
writes rows into the root copy of the record, and a row that exists only there is on this laptop alone:
the cockpit's `e` sheet and every other machine never see it, and the next `git checkout --` of the root
takes it. So once this step's charge is filed, or it was decided there was none, commit what the ticket
left behind and see it merged:

```bash
node "D:/tmp/zero-local/packages/procedures/scripts/ledger-rows.cjs"            # what would be committed, writes nothing
node "D:/tmp/zero-local/packages/procedures/scripts/ledger-rows.cjs" --write    # branch, commit, push, open the request
node "D:/tmp/zero-local/packages/procedures/scripts/review-pr.cjs" <pr> -R <owner>/<repo> --skip-dated
```

`--write` opens the pull request itself and prints its url. **When it says instead that the branch has no
pull request and that every later pass is blocked, run the `gh pr create` it prints, there and then**: it
prints that when nothing could open one, a worker most often, and a rows branch left without a request
blocks every later pass for ever. Six of them held 1,283 rows on one laptop for ten days (2026-09-23).

Then the sign-off and the merge, like any other pull request. `--write` refuses while an earlier rows
branch of yours is still unmerged, and names it; land that one first, the same way. That refusal reads
whether the branch has a pull request and opens the missing one where it can, so what it names is always
something to act on.
A worker session is refused `--write` typed by hand, the rows request and the dated skip, and so is a
shell command typed into its terminal: hand these lines to a person to run from their own session and say
so in the report, rather than leaving the rows to whoever notices them next.

**The approved status is not yours to set.** `tracker.outcomeOwner` moves a ticket from
`tracker.handoverStatus` to `tracker.approvalStatus` once they have tested it. Verifying the acceptance
criteria in step 1 is what makes the change ready for that; it is not the same act. Approval is what
allows a production release, so a session that sets it is approving its own work for production. Leave
the ticket where the team's flow puts it and say what you verified, rather than marking your own work
approved.

## 4. Log the work

Append to today's work log, `logs.workLog.path` in `logs.workLog.repo`: what it was, the ticket and the
pull request, its status, and anything that became a blocker.

The day file may already exist on an open feature branch, so run `git -C <log repo> worktree list` and
check those before concluding today is unlogged. If any infrastructure command ran, it belongs in the
runbook, `logs.runbook.path`, instead, or as well.

The ticket's record file from step 3, `<records.dir>/<ticket>/<machine label>.md`, rides the same
branch: stage it by its path (never `git add -A`) in the author's day-log branch beside the log entry, so it lands through
the log's one pull request a day. Where `records.repo` is not the log's repository, it goes on that
repository's day-log branch, named the same way.

**The day branch on GitHub is usually ahead of yours.** A ticket's record files (decisions, cost,
acceptance, evidence, handover, a follow-up's deferral line, the estimate) ride the same day branch as
the machine file, and the script already put them there: they are committed onto it through the GitHub
API as they are written (`scripts/lib/records.cjs`), whatever the outbound setting, so there is nothing
of theirs to stage. Append the log entry the way `log-pr-gate.cjs` prints it: `git fetch origin`, a
detached worktree on `origin/<day branch>`, the entry added by its path, committed, and `git push origin
HEAD:<day branch>`. Never push a local log branch you checked out earlier as it is: git refuses it
non-fast-forward, which is git keeping those records, and the procedure is the route.

**The day-log worktree goes under `vcs.worktrees.root`**, as `<vcs.worktrees.root>/<repo>-worklog-<day>-<ticket>`
for a worker dispatched on a ticket (the ticket in lower case, so workers appending the same night never share a
tree) and `<vcs.worktrees.root>/<repo>-worklog-<day>` otherwise: the names `log-pr-gate.cjs` prints. The root is
relative to the log repository, `..` by default, so `../<repo>-worklog-<day>-<ticket>`. The tree is detached
on `origin/<day branch>`. Never under `.claude/worktrees`, or anywhere else inside the repository
unless the root was set there: the unattended policy refuses that target, a worker can stand and write in a tree under the root, and five
day-log trees nested in one repository were found on 2026-11-01 because workers had copied a note
saying only the repository was writable.

**A worker's records are on a day branch with no pull request yet**, by design: the worker ceiling keeps
the day's log request a person's, and the gates read branches, not pull requests, so the records count
already. Open the day's one log pull request here if that branch has none (a person's first record of
the day opens it by itself); after that, push to it. It merges the next day with no code review
(`review-pr.cjs --skip-dated`), and a record is read from the branch until then and from main after.

Both of those are pull requests like anything else. Which is the problem, and the reason for the next
paragraph.

**Re-read the ticket after the LAST pull request you open, and put its state back if it moved**, with the
same one-line read step 2 used:

```bash
node "D:/tmp/zero-local/packages/procedures/scripts/tracker-write.cjs" <ticket>
```

Step 2 ran this check already and it is not enough on its own: it runs before step 3 hands the ticket
over and before this step opens a log request, and a log request's title names the ticket by convention.
So the sequence the skill itself prescribes ends with an untested write.

**What that looks like when it goes wrong:** a ticket set to the handover status and assigned to the
stakeholder; a work-log request naming that ticket opened a minute later; the tracker's request-opened
automation putting the ticket back to the active status about a minute after that. The handover is
undone, the board says the work is still in flight, and nobody notices until a person opens the tracker
and asks why it did not work. Every rule needed to prevent it was already written down, including in step
2 of this file; what was missing was a check positioned after the last thing that can break it.

So the order is: hand over (step 3), log (step 4), **then** read the ticket one more time. Not before. If
it moved, set it back and say so in the report; do not quietly re-fix it, because a state that flips
twice is worth the operator knowing about.

Keeping the identifier out of a log request's title reduces the odds and is not a fix: a tracker scans
the branch, the body and the commit subjects too, and a title alone has knocked a ticket out of its
approved state. Check afterwards; do not write cleverly and hope.

## 5. Clean up, in this session, across every repository the ticket touched

This step is not optional and it is not "the worktree I happen to be standing in". A ticket usually leaves
a trail in several repositories at once: a worktree per stack it changed, one for the documentation it
updated, and one or more work-log branches. Cleaning the repository you merged last and leaving the rest
is how a workspace accumulates dozens of dead worktrees before somebody sweeps. So first, enumerate the
whole trail:

```bash
# From the workspace root, not a ticket worktree: the script resolves the workspace from where it
# lives, and from a worktree it finds no repositories beside it and reports nothing to do.
node "D:/tmp/zero-local/packages/procedures/scripts/prune-debris.cjs"            # dry run, the default: what it would do and why
node "D:/tmp/zero-local/packages/procedures/scripts/prune-debris.cjs" --remote   # the same, against origin
```

Read that and run the moved-branch check below on everything it named REMOVE. Then remove **this
ticket's** items by name, because `--prune` takes no filter and would take the rest of the list with them,
including a branch the check just told you to keep:

```bash
git -C <repo> worktree remove <path> && git -C <repo> worktree prune
git -C <repo> branch -D <branch>
git -C <repo> fetch origin <branch>                 # the remote may be ahead of what you hold
git -C <repo> log --oneline <branch>..FETCH_HEAD    # empty, or somebody pushed after the merge
git -C <repo> push origin --delete <branch>
```

The remote branch goes with the local one, deleted by name rather than swept, because a sweep has no way
to tell yours from a colleague's. **Fetch it before you delete it.** The moved-branch check reads your
local ref, and several sessions may share this checkout: a commit pushed to that branch from another
worktree after the request merged exists only on origin, so a delete judged on the local ref alone
destroys the one copy of it. An empty log is the answer that clears it.

**Never `--prune-remote` here.** It marks every merged pull request in every repository, with no filter
for author or ticket, so from a per-ticket step it would delete a colleague's branches as readily as
yours. Sweeping origin is a deliberate act on its own, taken when somebody has read the whole list.

The dry run walks every repository and classifies each worktree and branch against its request, marking
REMOVE only where nothing can be lost: a **merged** request, or commits already in the base branch. It
never marks a dirty worktree, or anything in `vcs.protectedBranches`, on the remote. Where the repository
squash-merges (`vcs.mergeStyle`), use `-D` rather than `-d` on the local branch: a squash-merged branch
never reports as merged and `-d` refuses it.

**A clean worktree whose branch has no pull request is "ask", not "remove".** The script classifies it
that way and stops there, and so should you: a branch nobody opened a request for is as likely to be work
in flight as debris. The same goes for a worktree another session is actively using, even when its branch
looks merged.

**A worktree outside `vcs.worktrees.root` is "ask" too**, listed as a misplaced worktree, the ones nested
inside the repository first, since that is the worst case. It is never "remove": it may be dirty, and a
day-log tree may hold an entry nobody pushed. Push or move what it holds (`git worktree move` to a path
under the root), then remove it by name like the rest.

**One gap in the classifier is yours to close.** A merged request is classified REMOVE on its state alone,
with no check that the branch has stayed where the merge left it, so a branch that took a further commit
after its request merged loses that commit to the `git branch -D`. The dirty-worktree guard does not catch
it, because the commit is committed. Containment cannot answer this either, under a squash merge: the
branch's commits are never ancestors of the base, and `origin/<base>..<branch>` prints the whole branch
every time. Ask whether the branch has moved since the merge instead, for anything the dry run named
REMOVE:

```bash
gh pr view <n> -R <owner>/<repo> --json headRefOid --jq .headRefOid
git -C <repo> rev-parse <branch>
```

Two different SHAs mean a commit landed after the request merged, and the `-D` would take it. Keep that
branch and say so; everything else is debris.

**Remove any linked dependency directory from inside the worktree before pruning it**, where the
repository's setup put one there: a forced removal follows the link and empties the main checkout's copy.

Finish with a glance at the workspace root, since a forced removal and any by-hand deletion leave an
empty directory behind: remove the ones that belong to this ticket.

`stale-worktrees.cjs` names anything this step missed at the start of every later session. It is a
backstop, not the mechanism: treat a mention there as this step having failed, not as an alternative way
to run it.

**A worker writes the list here, after the cleanup.** When this session is a dispatched autopilot worker
that the ceiling file let finish (the workspace's `.claude/rules/worker-ceiling.json`), run

```bash
node "D:/tmp/zero-local/packages/procedures/scripts/worker-checklist.cjs" <ticket> --post
```

from the workspace root checkout, never from a worktree step 5 just removed: the list of what a person
verifies by hand, as its own `zero:verify` comment on the ticket's most recently merged pull request (its
own branch first, never the work log's), and the same list in the report. **Never on the ticket**: the
ticket is where the stakeholder reads, and this list is the engineer's. With no pull request it prints and
posts nothing. Here its "left behind" line reads what the cleanup actually left, and the plan steps come
from the base branch once the worktree that held them is gone. What a gate refused and a person granted is
on it as a question; what a gate refused and nobody granted is what the report says the ticket still waits
on.

## 6. Release the shared environment

If the work was verified in an environment `sharedResources[]` names as shared, that resource is still
marked busy where it is announced (`sharedResources[].signalledIn`) and nothing in CI clears it. **Post
the release, without asking**, with `sharedResources[].releaseCommand`. This step is the exception to the
line at the top of this skill, because the cost of not sending is a colleague waiting on nothing.

The old "do not offer it when..." list is a precondition check, and it is the part of this step that still
requires judgment. Do not send when a fix is coming straight back to that environment, when a deploy or a
rerun is still in flight, when you verified only part of what the ticket changed, when what you verified
is not what the environment is now running, or when this deploy thread has already been announced. In
those cases say what is still holding it, and do not turn that into a question either: "it is free" means
nobody has to wait, not "my session ended".

Where `sharedResources` is empty, this step does not apply and the skill ends at step 5.

## Report

The ticket, its new state and its environment label, **who now holds the decision**, what verified it, the
pull request, the work-log entry, the reviewers' rows request and whether it merged (or the lines a person
has to run for it), what was cleaned up, and either that the release went out or what is still holding the
environment.

**What the ticket cost, in one line, and what took the most of it.** The total from step 3's record and the
dearest row of its `what took longest` sheet **that is an operation**, the same one the record line
carries: not the top row, which on a talk-heavy ticket is the model writing and would make this report
disagree with the ticket beside it. So: `7h 26m worked, the dearest single thing <that command> at 42m over
9 runs`. Two figures, not the whole sheet, and **do not write "most of it"**: the top row is usually a
minority of the total, and often under a tenth of it. A ticket whose dearest operation is under a minute has
nothing to report here and the clause is left out rather than padded.

**Report the state you read back at the end of step 4, not the state you wrote in step 3.** They are the
same value only when nothing flipped it, which is the case this skill keeps getting wrong. If they differ,
say so and say what moved it.

## Then end the session

A ticket is the right size for a session, and the end of this skill is the boundary. Every turn re-reads the
whole conversation, so a session's cost is its length times its context, and carrying a finished ticket's
history into the next one pays for it again on every message of the next.

The shape of it, measured over a week on one machine: tens of thousands of turns at a few hundred thousand
tokens of re-read context each, with a single session reaching several thousand turns and billions of tokens
of re-read context, more than every code review of that week put together by a large factor. The cockpit
names a session once it crosses that line, but by then the tokens are spent. The cheap moment is this one.
