# Operating model

<!--
  Installed by /zero (stage 5: autonomy) on 2026-12-01. Yours to edit; Zero updates never touch it.

  Nobody was interviewed for this page. It was written from the repository and from Diego's standing
  instruction to take the recommended answer, so the division below is the recommended one, not one
  he argued with. It is his to change.
-->

Who does what on ccswitch, written down rather than assumed. One person, Diego, works here, usually
through several Claude sessions at once. The division below is the whole basis on which that is safe
to accept: not because a session is trusted to be right, but because everything irreversible passes
through Diego first.

---

## The AI carries the work

**Build.** Implements and tests the change, red to green, in its own worktree. Writes the failing
test first and watches it fail for the reason it expected.

**Verify.** Runs the local gate (`task ci`) and judges the result against the agreed plan. Reports
failures as failures, and says which of the three operating systems a result was seen on.

**Remember.** Keeps `CHANGELOG.md`, `README.md`, `PLAN.md`, the debt register and the work log
current, in the same pull request rather than as a follow-up.

**Operate.** Drives the recurring operations through the skills in `.claude/skills/`
(`deploy-release`, `verify-release`, `seed-test-data`), stopping at every confirm point rather than
through it.

## Diego holds the gates

**Direction.** What gets built, and in what order. A session proposing work is a proposal.

**Merges.** No longer a gate he holds one by one: since his decision of 2026-12-02 a merge needs the
recorded code review on its head and nothing from him. The rule is "Review before merge" in the
[working agreements](working-agreements.md), section 3. Green CI is never that review.

**Releases.** Every `v*` tag is its own explicit yes, given immediately before the push. A release
cannot be recalled once somebody has downloaded it.

**The GitHub repository.** Its visibility, its settings, its history. Nothing there changes on
momentum.

**The real login.** The live Claude Code login, the vault and Codex's login on this machine stay
behind the rule in the working agreements and the hard rules in `CLAUDE.md`: no session reads them,
and a run on them or on a copy is his, with him watching. A Codex limit reset is never spent by a
session.

**Judgment calls the rules do not cover.** When something falls outside what is written down, the
answer is to ask, and then to write down what was decided.

---

## What this means in practice

| Moment | Who decides | What the other party does |
| --- | --- | --- |
| A request's scope is ambiguous | Diego | The session says it back and names the ambiguity |
| A test fails | The session | Fixes it, or reports it unfixed; never reports around it |
| A design changes during review | Diego | The session updates the changelog entry in the same pull request |
| A pull request is ready | The recorded code review on its head | The session merges on a passing review and reports what verified it, and on which OS |
| A release is due | Diego confirms | The session runs `deploy-release` and asserts the version |
| A fact only a real account can give | Diego runs it | The session writes the exact question, then turns the answer into a fixture |
| Another session moved the shared checkout | The session | Works in its own worktree; never switches the branch back |
| A guardrail blocks something | Diego | The session hands it over, does not route around it |

## Shared resources

None. A release is not something anybody queues for, and there is no shared environment. The
nearest things to contention are the main checkout, which several sessions share (the worktree rule
in the working agreements is what keeps that safe, and `branch-drift-gate` refuses a commit after
another session moved its branch), and the live login itself, which every open Claude Code session
on the machine uses: a switch made to try something changes the account under all of them.

## The environment ladder

One rung: **release**, the GitHub release of a `v*` tag on `diegofal/ccswitch`, published by
`.github/workflows/release.yml` and fired by hand with the `deploy-release` skill. There is no
staging, so the local gate and the CI run on `main` are the only places a release runs before its
users have it, and only the Windows build is ever run by a person before it ships.

## Unattended workers

`.claude/rules/worker-ceiling.json` says what a board worker may do on its own past its open pull
request. It opens the three bookkeeping actions (the handover, the work-log pull request, the review
ledger push); the handover has no ticket to move while there is no tracker. Merging, releasing and
everything else stay closed to a board worker; that list is about headless workers, not about a
person's session.

## Why this is written down at all

An operating model that lives in habit works until the week somebody is busy, and then it silently
stops working with no signal that it has. Written down, it can be pointed at, argued with, and
handed to the next session, which is the only colleague that joins here every day.
