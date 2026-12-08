# Runbook

<!--
  Installed by /zero (stage 2: memory) on 2026-12-01. Yours to edit; Zero updates never touch it.
-->

The log of record for every **manual** command run against ccswitch that leaves no other trace:
anything that changes what is published on GitHub, the repository itself, or the real login on the
machine a session runs on.

ccswitch has no server and no infrastructure-as-code, so this is not a list of cloud commands. What
it holds is in "What counts" below. The CI runs on a push and on a pull request are not in here:
they already have a record on GitHub.

## How to use it

Append at the moment the command runs, while the outcome is still in front of you, not at the end of
the session. Zero's log reminder prompts after a `git tag`, a tag push, a `gh release` change or a
`gh repo` change (`loggedCommands.runbookExtra` in `.claude/zero.config.json`); a run on the real
login is not something a pattern can recognise, so that one is on whoever runs it.

New entries go at the top, so the most recent state is the first thing a person reads during an
incident.

## What counts

- **A release.** Every `v*` tag created or pushed, and every `gh release` create, edit, upload or
  delete. The tag is what publishes; `release.yml` does the rest.
- **A change to the GitHub repository.** Visibility, branch protection or a ruleset, a secret, a
  rename, an archive.
- **A rewrite of published history.** A force-push, a deleted tag. The deny list stops the first; a
  person who then does it deliberately writes it here.
- **A run on the real login or on a copy of it.** The [TRY-IT.md](../TRY-IT.md) steps,
  `scripts/usageraw.go`, a switch or an add made to check something, a Codex limit reset spent. Say
  which account by its role ("the active account", "the second account"), never by its address:
  [CLAUDE.md](../CLAUDE.md) hard rule 7.

If you are unsure, log it: an unnecessary entry costs a line, a missing one costs an afternoon.

---

## Pending

<!--
  Commands that are planned but not yet run, so the next person does not run them twice or assume
  they already happened. Move an item to Executed the moment it runs, with its outcome.
-->

_Nothing pending._

---

## Executed

<!--
  Newest first. Every field earns its place: without the verbatim command you cannot tell what
  actually ran from what somebody meant to run.

  Each entry takes this shape:

  ### YYYY-MM-DD — what was done, in a few words

  | | |
  | --- | --- |
  | **Environment** | release (GitHub `diegofal/ccswitch`) / the GitHub repository / the real login on this PC / a copy of the login |
  | **Who** | |
  | **Why** | The change, incident or decision that called for it; the commit it shipped, for a release |

  ```bash
  # the verbatim command, exactly as run
  ```

  **Outcome.** What actually happened, including anything unexpected. If it failed, say so and say
  what was done next.

  **Reversible?** How to undo it, or a plain statement that it cannot be undone.
-->

### 2026-12-08 — Read the vault's login dates after two accounts went unreadable

| | |
| --- | --- |
| **Environment** | the real login on this PC (the vault, read only) |
| **Who** | A Claude Code session, at the maintainer's request ("help me recover these accounts") |
| **Why** | The tray showed two accounts unreadable: one "claudeAiOauth has no refreshToken", one "refresh: token refresh: HTTP 400 … Refresh token expired". |

```bash
go run scripts/vaultfacts.go   # prints per account: captured, has access/refresh token, both expiry dates; never a token
```

**Outcome.** Every account's stored `refreshTokenExpiresAt` matched when it broke: the first (active at
the time) ended 2026-12-07 02:02 and Claude Code itself lost the tokens; the second ended 2026-12-08
09:55, refreshed fine at 05:19 and was refused at 13:35. The active account then ended 2026-12-09
02:52; the fourth (added again 2026-12-02) ends 2026-12-31. So a login ends ~29 days after the
browser login whatever the refreshes (PLAN F2 corrected, D17 built). Recovery is a new browser login
per account; nothing was written to the vault or to `~/.claude` by this read.

**Reversible?** Nothing to undo: read only.

### 2026-12-02 — The v0.1.0 Windows zip prints its tag

Nothing was published or changed on GitHub; it is here because it is the first recorded run of the
second half of the version assertion (the binary, not the tag).

| | |
| --- | --- |
| **Environment** | release (GitHub `diegofal/ccswitch`), read only; and a local build on this PC |
| **Who** | A Claude session, for Diego |
| **Why** | That a release zip's `ccswitch version` prints its tag followed from `Taskfile.yml` and `internal/cli/cli.go` and had never been recorded as run. |

```bash
# As run, with the shell variable that held the folder written out.
# 1. The published zip, in a new empty folder, on empty data folders.
mkdir -p /d/tmp/ccswitch-debt/published-v0.1.0 && cd /d/tmp/ccswitch-debt/published-v0.1.0
gh release download v0.1.0 --repo diegofal/ccswitch --pattern '*windows.zip'
sha256sum ccswitch-v0.1.0-windows.zip
unzip -o ccswitch-v0.1.0-windows.zip -d bin
CCSWITCH_DATA_DIR="$PWD/data" CCSWITCH_CLAUDE_DIR="$PWD/claude/.claude" CCSWITCH_CODEX_DIR="$PWD/codex" ./bin/ccswitch.exe version
git -C /d/pocs/_wt/ccswitch-zero ls-remote origin 'refs/tags/v0.1.0^{}'

# 2. The same from source: a clone at the tag, built by the tag's own Taskfile (Go 1.26.10 first on PATH).
git clone -q --branch v0.1.0 /d/pocs/_wt/ccswitch-zero /d/tmp/ccswitch-debt/vcheck/src
cd /d/tmp/ccswitch-debt/vcheck/src
git describe --tags --always --dirty
task build
CCSWITCH_DATA_DIR=/d/tmp/ccswitch-debt/vcheck/run/data CCSWITCH_CLAUDE_DIR=/d/tmp/ccswitch-debt/vcheck/run/claude/.claude CCSWITCH_CODEX_DIR=/d/tmp/ccswitch-debt/vcheck/run/codex ./bin/ccswitch.exe version
```

**Outcome.** 1: the zip (sha256 `ce121dd3194d45d3396649d0b41b35e3e0f6c9318def818c113b2e3d550443cf`)
holds `ccswitch.exe` and `ccswitch-app.exe`; `version` printed `ccswitch v0.1.0`, exit 0, and wrote
nothing into the three folders; `ls-remote` printed `4363502d9ef25ec2964e0e419722e598b052e942`, the
commit the entry below names. 2: `git describe` printed `v0.1.0`, `task build` ran
`go build -trimpath -ldflags "-X main.version=v0.1.0"` for both programs, and `version` printed
`ccswitch v0.1.0`, exit 0. Not proven: the macOS and Linux zips, which cannot be run on this PC, and
`ccswitch-app.exe`, whose version is only in the first line it logs.

**Reversible?** Nothing to undo; the two folders under `/d/tmp/ccswitch-debt` can be deleted.

### 2026-11-09 — The repository is public

Written on 2026-12-02 from what GitHub shows, not at the time it ran.

| | |
| --- | --- |
| **Environment** | the GitHub repository |
| **Who** | `diegofal`, by GitHub's event feed |
| **Why** | Not recorded. The README has addressed people who download a release since `v0.1.0`. |

```bash
# The verbatim command was not recorded. What was read on 2026-12-02, changing nothing:
gh repo view diegofal/ccswitch --json visibility,isPrivate
gh api "repos/diegofal/ccswitch/events?per_page=100" --jq '.[]|select(.type=="PublicEvent")|[.type,.created_at,.actor.login]|@tsv'
```

**Outcome.** The first prints `"isPrivate":false,"visibility":"PUBLIC"`. The second prints one
`PublicEvent` by `diegofal` stamped 2026-11-09T15:12:11Z, which is also the repository's
`created_at`. PLAN.md §8 called the repository private in its entry of that day (12:30 local time);
the two do not agree about that afternoon and nothing else here settles it. What is certain is today:
the source, the history and the three release zips are readable by anyone, and
[CLAUDE.md](../CLAUDE.md) hard rule 7 (no real information) is what that rests on. The tracked files
were searched for it on 2026-12-02 (token shapes, addresses outside the made-up ones, home folder
paths) and the documents and skills read: no token, no person's address, no instruction that pastes
a secret; the commands that write to GitHub name the login `diegofal` and take the token from
`gh auth token`. Not covered by that search: what commits carry outside the tracked files.

**Reversible?** Visibility can be set back to private, but what was public may already have been
copied. GitHub does not keep the event feed forever, so the second command will stop answering.

### 2026-11-09 — Release v0.1.0, the first one

Written on 2026-12-01 from what git and GitHub still show, not at the time it ran.

| | |
| --- | --- |
| **Environment** | release (GitHub `diegofal/ccswitch`) |
| **Who** | The tag's tagger is `diegofal` |
| **Why** | "ccswitch 0.1.0: first release for the team (Windows used daily; macOS never run)", the tag's own message. It carried `4363502`. |

```bash
# The verbatim commands were not recorded. What exists: an annotated tag v0.1.0 on 4363502, pushed
# to origin, which is what starts .github/workflows/release.yml.
```

**Outcome.** The `release` run for `v0.1.0` succeeded (run 42722418169, 3m7s, 2026-11-09T23:40:57Z)
and the release was published at 2026-11-09T23:44:01Z; GitHub lists it as Latest. Whether a
downloaded zip was opened and its `ccswitch version` read was not recorded at the time; it was read
on 2026-12-02, in the entry "The v0.1.0 Windows zip prints its tag" above.

**Reversible?** A release and its tag can be deleted on GitHub, but a zip somebody already
downloaded cannot be recalled. A bad release is answered by a newer tag.
