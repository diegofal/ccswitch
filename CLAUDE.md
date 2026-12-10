# ccswitch

## What this is

Tray app + CLI (Go 1.26, Wails v3.0.0; the CLI is pure Go everywhere, the tray is pure Go on Windows and
needs cgo on Linux and macOS) that holds several Claude Code logins, shows their limits, warns, switches,
and updates Claude Code. It also shows the one Codex login's limits and limit
resets. The people who use it download a release zip or build it from source; on this PC it is used daily
(README). If it wrote the wrong thing, Claude Code would be logged out or its MCP logins lost, which is what
the hard rules below are about.

Read [PLAN.md](PLAN.md) before changing anything: §2 lists the facts the design rests on, §3 the decisions,
§6 what is still unverified.

## Working agreements

**Canonical: [docs/working-agreements.md](docs/working-agreements.md). Read it before starting work.**

The loop (understand, plan, build, verify), branching, worktrees and pull requests, the local gate, verify
before you assert, what needs explicit approval, the records that must stay current, and the data
boundaries all live there and apply here.

**Do not add a rule back into this file, and do not summarize one: link.** What stays below is what
is true of this repository and nowhere else.

## Commands

All from the repository root.

### Dev setup on this PC

The system Go is 1.25.6; put the 1.26 toolchain first on PATH before any `go` or `task` command:

    export PATH="/c/Users/User/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.26.10.windows-amd64/bin:$PATH"

| What | Command |
| --- | --- |
| Everything CI runs (the local gate) | `task ci` |
| Tests with coverage | `task test` (writes `coverage.out`) |
| Coverage gates | `task cover` |
| Architecture test | `task arch` |
| Lint | `task lint` (golangci-lint v2, `.golangci.yml`) |
| Format check / format | `task fmt-check` / `task fmt` |
| Build | `task build` → `bin/ccswitch(.exe)` and `bin/ccswitch-app(.exe)` |
| The real tray on made-up accounts | `go run -ldflags "-H windowsgui" scripts/traydemo.go` |
| An account's raw usage response | `go run scripts/usageraw.go <email> [query]` (reads the real vault: only with the account owner) |
| When each vault login ends, no token shown | `go run scripts/vaultfacts.go` (reads the real vault: only with the account owner) |

`task ci` = fmt check, vet, golangci-lint, tests with coverage gates (domain ≥ 90 %, core and adapters ≥ 85 %), the architecture
test, and the build. Run the full Go suite before every commit.

## Layout

- `cmd/ccswitch/`: the CLI and status line, a console program. `cmd/ccswitch-app/`: the tray, built
  windowed on Windows. Both get the same core from `internal/wiring` (PLAN §4 says why there are two).
- `internal/domain/`: pure rules, no IO and no `time.Now`. `internal/ports/`: the interfaces.
  `internal/adapters/`: the real ones (login, vault, usageapi, releases, claudecli, notify, lock, execx,
  paths…). `internal/core/`: the Switcher and the state cache. `internal/cli/`, `internal/tray/`: the
  front ends. `internal/testkit/`: a fake for every port and the fixtures.
- `internal/arch_test.go`: the import rules (front ends import only core and domain; no
  `os.UserHomeDir` outside `internal/adapters/paths`; programs start only through `execx`).
- `scripts/*.go`: `//go:build ignore` programs run with `go run`: `fmtcheck.go` and `covergate.go` are
  parts of `task ci`; `traydemo.go`, `usageraw.go` and `vaultfacts.go` are the three in the table above.
- `PLAN.md`: design, facts, decisions, the build history up to 2026-11-30 (§8). `TRY-IT.md`: the
  maintainer's checklist on the real login. `docs/`: the working agreements and the records.

## Conventions

### Hard rules

1. **Never touch the real `~/.claude` or the real vault from tests or test copies.** Every binary honours
   `CCSWITCH_DATA_DIR`, `CCSWITCH_CLAUDE_DIR`, `CCSWITCH_CLAUDE_BIN`, `CCSWITCH_CODEX_DIR`; tests set them to
   temp folders; the
   arch test fails any `os.UserHomeDir` outside `internal/adapters/paths`. A real-login end-to-end run works
   on a *copy* of `~/.claude` and only with the account owner watching.
2. **Secrets never leave the machine or reach a log.** Access and refresh tokens are not logged, not printed
   by the CLI, not in test fixtures. Fixtures use `usage-max20x.json` (no secrets) and made-up tokens.
3. **Only `claudeAiOauth`, `organizationUuid` and `oauthAccount` are ever written to Claude Code's files.**
   Every other key is preserved byte for byte (test enforced). Writes are atomic (temp + rename, mode kept).
4. **ccswitch never refreshes the active account's token** (PLAN D2), and never writes Codex's `auth.json`
   or refreshes its token (PLAN D15).
5. **A failed read is shown, never hidden.** No stale number displayed as current, no empty catch.
6. Red first is the build step of the loop in the [working agreements](docs/working-agreements.md); what is
   particular here: front ends (tray, CLI, statusline) hold no logic.
7. **No real information in the repo, ever.** No real email, name, company or account in code, tests,
   fixtures, docs, commit messages or screenshots: use made-up `example.com` / `example.org` / `example.net`
   accounts (RFC 2606). Screenshots come from `go run -ldflags "-H windowsgui" scripts/traydemo.go`, the real
   tray on made-up accounts (testkit fakes, no network), never from a real login.

### Code rules (same as Fieldwork)

- Reuse before writing; standard library first; a new module needs a reason in the commit message.
- No comments that restate the code; comment only the *why*. No placeholders, no TODO without an issue.
- Errors propagate with context (`fmt.Errorf("…: %w", err)`); never log-and-continue.
- No speculative abstraction: ports exist because they have a fake in `internal/testkit` and a real adapter.
- Delete dead code in the same change. Kebab-case files, Go names in code, user-facing text in English.
- Child processes go through `internal/adapters/execx` (hidden console window on Windows: the tray has no
  console and a flashing `claude` window steals focus).
- Stop a test copy by its exact PID (`powershell -NoProfile -Command "Stop-Process -Id <pid> -Force"`); never
  by exe path, both copies report the same path.

### What CI enforces, and what was decided against

- `.github/workflows/ci.yml` runs `task ci` on Ubuntu, Windows and macOS for every push to `main` and every
  pull request. `main` has no branch protection, so none of it is a required check.
- No mocking framework: `.golangci.yml` denies testify/mock, golang/mock and uber/mock; use the hand-written
  fakes in `internal/testkit`. A `//nolint` needs the linter's name and an explanation.
- `dupl`, `gocyclo` and `unparam` are off for `_test.go` files, on purpose.
- Commit messages are English, a subject that says what changed for the user, and a body that says why and
  what was checked.
- No Zero worktree inside the repository: `.claude/worktrees` is refused by the deny list. A worktree goes
  beside the repository (`../ccswitch-<slug>`).

## Deployment

Nothing deploys on a merge and there is no server. The one thing that ships is a **release**: a `v*` tag
pushed to GitHub runs `.github/workflows/release.yml`, which runs the whole CI matrix and attaches
`ccswitch-<tag>-windows.zip`, `-macos.zip` and `-linux.zip` to the GitHub release of that tag, with
generated notes. It is fired by hand and only through the **deploy-release** skill
(`.claude/skills/deploy-release/`); **verify-release** says what a published release holds without
publishing anything. Made-up data for development comes from **seed-test-data**.

How a release is proven: the tag on GitHub points at the intended commit, the `release` run for it
succeeded, and the `ccswitch` in the zip prints `ccswitch <tag>` for `ccswitch version` (`task build` stamps
`git describe --tags` into `main.version`). The last of those was first run on 2026-12-02, on the
published `v0.1.0` Windows zip and on a build of the tag from source: both printed `ccswitch v0.1.0`
([docs/runbook.md](docs/runbook.md)). The macOS and Linux zips have never been run.

The binaries are not signed (README). `v0.1.0` (2026-11-09) is the only release so far.

The copy in daily use on this PC is not a deployment anybody tracks: it is whatever `task build` last wrote
to `bin/` in the main checkout, if the status line and the tray are started from there as
[TRY-IT.md](TRY-IT.md) §5 and §8 show. Which build the running tray is on is in the first line it logs
(`tray <version> started`).

## The runbook, for this repository

The runbook is [docs/runbook.md](docs/runbook.md). What reaches it here: every `v*` tag created or pushed
and every `gh release` change (a release has no other record of who cut it and why); every change to the
GitHub repository's settings, its visibility included; any rewrite of published history; and every run on
the real login or a copy of it (the TRY-IT steps, `scripts/usageraw.go`, a Codex limit reset spent to check
something). `task ci`, the test suites and the demo tray are not runbook-worthy.

## Gotchas and known rough edges

- `.credentials.json` also holds MCP OAuth logins (Linear, Slack, Vercel). Overwriting the file logs them out.
- `.claude.json` is big and rewritten by Claude Code on most sessions. Read-modify-write it, fast, atomically.
- Refresh tokens rotate. Snapshot the live login before switching or the previous account's stored refresh
  token may be dead.
- **A login ends ~29 days after the browser login, refreshed or not** (PLAN F2, found 2026-12-08). No
  refresh schedule prevents it; only a new login does (D17).
- The usage endpoint is undocumented: `limits[]` is the part we rely on; everything else is optional.
- A Codex limit reset is scarce and cannot be taken back. Never call the real consume endpoint to try
  something; the fake (`testkit.FakeCodex`) and httptest cover it.
- Defender ML sometimes quarantines tiny stripped Go test binaries: build test helpers unstripped.
- **"Pure Go, no cgo" is true of the CLI and of the Windows tray only.** Checked 2026-12-02 by
  cross-compiling with `CGO_ENABLED=0`: `./cmd/ccswitch` builds for Windows, Linux and macOS;
  `./cmd/ccswitch-app` builds for Windows and fails for Linux and macOS inside Wails v3
  (`pkg/application`, whose files for those two are cgo). So the tray there needs a C toolchain:
  `libgtk-4-dev` and `libwebkitgtk-6.0-dev` on Linux (the first Ubuntu CI run failed without them), the
  Xcode command line tools on macOS (`ci.yml`). `Taskfile.yml` sets no `CGO_ENABLED`, so `task build`
  takes Go's default: on for a native build when a C compiler is on `PATH`, off otherwise (off on this PC).
- **macOS has never run it.** It builds in CI; the Keychain code is tested against a fake `security` only
  (PLAN V5, README "Known limits").
- **Green on this PC is green on Windows.** The DPAPI vault test runs on Windows only and the Keychain and
  GTK paths do not run here; the other two legs are only ever proven by the CI run.
- **A read right after a Codex limit reset still shows the numbers from before** (seen 2026-11-30, PLAN
  D16), which is why a spent reset is noted until a read shows it.
- **`*.local.*` is git-ignored everywhere** (`.gitignore`), so a file named that way is never committed,
  fixtures included.
- What trips up someone new beyond these has not been asked of the person who would know: this list is
  what the repository's own pages record, and it was not confirmed with Diego at install.
