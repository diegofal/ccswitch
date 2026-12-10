// Package ports are the interfaces between the core and the outside world.
// Each has a fake in internal/testkit and a real adapter in internal/adapters.
package ports

import (
	"context"
	"errors"
	"time"

	"github.com/diegofal/ccswitch/internal/domain"
)

// LoginStore is Claude Code's live login: ~/.claude/.credentials.json and
// ~/.claude.json (the macOS Keychain item instead of the first, PLAN F1).
type LoginStore interface {
	Read() (domain.Login, error)
	Write(domain.Login) error    // patches the two files atomically, mode kept
	ModTime() (time.Time, error) // of the credentials file; tray polls this
}

// Vault holds every account's login, encrypted where the OS allows (PLAN D4).
type Vault interface {
	Load() ([]domain.Account, error)
	Save([]domain.Account) error
}

// ErrUnauthorized is what UsageAPI returns, wrapped, when the server refuses
// the token (HTTP 401 or 403). The core then refreshes an inactive account
// once, and marks an account whose refresh is refused as needing to be added
// again. Adapters wrap it so errors.Is finds it.
var ErrUnauthorized = errors.New("unauthorized")

// UsageAPI is the usage endpoint and the token refresh (PLAN F3, F4).
type UsageAPI interface {
	// Fetch returns transport and HTTP errors as error; a 200 with a body
	// ParseUsage rejects is an error too.
	Fetch(ctx context.Context, accessToken string) (domain.Usage, error)
	Refresh(ctx context.Context, refreshToken string) (domain.Tokens, error)
}

// ErrNoCodex is what Codex returns, wrapped, when this computer has no
// ChatGPT login of the Codex CLI: there is then nothing to show.
var ErrNoCodex = errors.New("no Codex login")

// Codex is the Codex CLI's login on this computer: its limits and its limit
// resets. The login is read for each call and never written or refreshed:
// Codex owns it. A refused token comes back as ErrUnauthorized.
type Codex interface {
	Usage(ctx context.Context) (domain.CodexState, error)
	// Reset spends one limit reset and returns the endpoint's answer (the
	// domain.CodexReset… codes).
	Reset(ctx context.Context) (code string, err error)
}

// AuthStatus is `claude auth status --json`.
type AuthStatus struct {
	LoggedIn                                bool
	Email, OrgName, Subscription, ConfigDir string
}

// Claude is the installed Claude Code binary.
type Claude interface {
	Version(ctx context.Context) (string, error)
	Update(ctx context.Context) (string, error)                           // returns the command's output
	AuthStatus(ctx context.Context, configDir string) (AuthStatus, error) // configDir "" = default
	Login(ctx context.Context, configDir, email string) error             // interactive `claude auth login [--email]`, stdio inherited
}

// Releases tells the newest Claude Code version `claude update` would install.
type Releases interface {
	Latest(ctx context.Context) (string, error)
}

// Notifier posts a desktop notification.
type Notifier interface {
	Notify(title, body string) error
}

// Clock is the time; the core never calls time.Now.
type Clock interface {
	Now() time.Time
}

// Lock is the one-writer-at-a-time file lock shared by tray and CLI
// (PLAN D12).
type Lock interface {
	Acquire(ctx context.Context) (release func(), err error)
}

// StateStore is settings.json and state.json in the app data folder.
type StateStore interface {
	LoadSettings() (domain.Settings, error) // defaults when the file is absent
	SaveSettings(domain.Settings) error
	LoadState() (domain.State, error) // zero State when absent
	SaveState(domain.State) error     // atomic write
}

// Logger writes to ccswitch.log. Tokens never reach it (CLAUDE.md rule 2).
type Logger interface {
	Printf(format string, args ...any)
}
