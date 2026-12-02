# Onboarding

<!--
  Playbook artifact, installed by /zero on 2026-12-01. Yours to edit; Zero updates never touch it.
-->

How to start working on ccswitch. Written for someone, person or session, joining a repository that
already runs this way, so it explains the parts that are not obvious from the code. To *use*
ccswitch, read the [README](../README.md) instead.

## 1. Read these, in this order

1. **The working agreements**, [docs/working-agreements.md](working-agreements.md), linked from
   `CLAUDE.md`. Fifteen minutes, and the only document here you are expected to have actually read
   before your first pull request.
2. **[CLAUDE.md](../CLAUDE.md)**: the hard rules about the real login, and the pitfalls. Short, and
   the part of this repository where a mistake logs somebody out.
3. **[docs/OPERATING-MODEL.md](OPERATING-MODEL.md)**, who holds what. Explains why a release needs
   an explicit yes and a merge needs a recorded review instead.
4. **[PLAN.md](../PLAN.md)** §2, §3 and §6, and **the last week of `docs/work-log/`**. The first is
   what the design rests on; the second shows what is actually being worked on. (PLAN §8 is the
   build history up to 2026-11-30; the work log continues it.)

## 2. Get it running

Work in a worktree, never in the main checkout, which other sessions share:

```bash
git clone https://github.com/diegofal/ccswitch && cd ccswitch      # once
git fetch origin
git worktree add ../ccswitch-<slug> -b <slug> origin/main
cd ../ccswitch-<slug>
task ci
```

It needs Go 1.26 and [Task](https://taskfile.dev), and golangci-lint v2 for the lint step. On this PC
the 1.26 toolchain has to be put first on `PATH` before any `go` or `task` command; the line is in
`CLAUDE.md`. On Linux the tray also needs `libgtk-4-dev libwebkitgtk-6.0-dev`.

`task ci` passing on a fresh worktree is the bar. If it does not pass, that is a bug in the setup
and worth fixing as your first contribution, because you are the only one who can still see it. To
see the tray with made-up accounts, use the `seed-test-data` skill.

Two steps are per clone and cannot be committed, so a new clone needs them once (a linked worktree
shares its main checkout's):

```bash
node -e "require(process.env.CLAUDE_PLUGIN_ROOT+'/scripts/lib/pre-push-shim.cjs').install(process.cwd())"
node "<the procedures package>/install.cjs" --workspace "$PWD" --shims
```

The first points git's `core.hooksPath` at `.githooks`, so a push from a terminal meets Zero's push
checks; the second writes `.claude/procedures.local.json`, where the procedures package is on this
machine, which is git-ignored.

## 3. Understand the loop before your first change

Every change, whoever makes it, runs the same four steps. They are in the working agreements, not in
a set of commands you have to remember.

| Step | What it settles |
| --- | --- |
| Understand | Read it, then say the work back in plain language before touching git |
| Plan | Files that change, the tests that will prove it, scope. Then an explicit go-ahead |
| Build | The failing test written and watched fail, then the implementation |
| Verify, then close | Judged against the plan, recorded, cleaned up |

Plus the local gate between building and opening the pull request: `task ci`, which is what CI runs.

Two things surprise people:

- **The failing test comes first**, and you watch it fail before writing the implementation. Not a
  formality: a test that passes before the code exists is testing nothing, and this is how you find
  out.
- **A merge needs a recorded code review on its head, and nothing else** (working agreements,
  section 3). A release is still a separate approval, every time. Green CI is neither.

## 4. Where the record lives

| File | Holds |
| --- | --- |
| `docs/work-log/<date>.md` | What happened, by day |
| `docs/runbook.md` | Every release tag, every manual change to the GitHub repository, every run on the real login, and its outcome |
| `CHANGELOG.md` | What changed and why, including decisions review changed |
| `docs/debt-register.md` | What was knowingly deferred, and its trigger |
| `PLAN.md` | The facts, the decisions and the verifications still open |

These are not admin overhead, they are how someone resumes your work when you are away. A session
will remind you when an entry is owed.

## 5. The environments

One: **release**, the GitHub release of a `v*` tag, three zips built by CI. Nothing deploys on a
merge and there is no server.

Never point anything at the real login. Not to debug, not to check one value. Here "production data"
is the Claude Code login, the vault and Codex's login on the machine you are sitting at, and a copy
of them is the same thing. The working agreements explain the boundary; the short version is that it
is about access, not discretion. Tests and test copies run on temp folders behind the `CCSWITCH_*`
overrides.

## 6. Your first change

Pick something small and real. Then:

- Read the request, and **say it back** in your own words before planning. This catches the case
  where it has been overtaken by a later commit, which is more common than it sounds.
- Branch from `origin/main` in your own worktree, never from a local copy that may have drifted and
  never by switching the shared checkout.
- Write the failing test first.
- Use made-up accounts everywhere (`example.com`, `example.org`, `example.net`): no real name,
  address or company in code, fixtures, docs, commit messages or screenshots.
- Ask when you are unsure. **A question is not a work order**, and asking one costs nothing; the
  same rule protects you when someone asks you one.

## 7. If something blocks you

A blocked command is the guardrail working, not a bug. Bring it to Diego rather than looking for the
phrasing that gets past it. The deny list and the gates were put there deliberately; what each deny
rule is for is in `guardrails.notes` in `.claude/zero.config.json`.
