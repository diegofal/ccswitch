package usageapi

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"strings"

	"github.com/diegofal/ccswitch/internal/domain"
	"github.com/diegofal/ccswitch/internal/ports"
)

// DefaultCodexBase is where the Codex CLI reads its limits and spends its
// limit resets with a ChatGPT login (codex-rs backend-client, PLAN F8).
const DefaultCodexBase = "https://chatgpt.com/backend-api"

var _ ports.Codex = (*Codex)(nil)

// Codex reads the Codex CLI's login file for each call and asks the Codex
// backend with it. It never writes the file and never refreshes the token.
type Codex struct {
	authFile, base string
	userAgent      string
	clock          ports.Clock
	http           *http.Client
}

// NewCodex returns the client for the login in authFile (paths.CodexAuthFile).
// base "" is DefaultCodexBase; tests point it at httptest.
func NewCodex(authFile, base, version string, clock ports.Clock) *Codex {
	if base == "" {
		base = DefaultCodexBase
	}
	return &Codex{
		authFile:  authFile,
		base:      strings.TrimRight(base, "/"),
		userAgent: "ccswitch/" + version,
		clock:     clock,
		http:      &http.Client{Timeout: DefaultTimeout},
	}
}

// Usage reads the limits and, when a limit reset is available, when the
// first one expires.
func (c *Codex) Usage(ctx context.Context) (domain.CodexState, error) {
	l, err := c.login()
	if err != nil {
		return domain.CodexState{}, err
	}
	body, err := c.call(ctx, l, http.MethodGet, "/wham/usage", nil, "codex usage")
	if err != nil {
		return domain.CodexState{}, err
	}
	st, err := domain.ParseCodexUsage(body, c.clock.Now())
	if err != nil || st.Resets == 0 {
		return st, err
	}
	body, err = c.call(ctx, l, http.MethodGet, "/wham/rate-limit-reset-credits", nil, "codex limit resets")
	if err != nil {
		return domain.CodexState{}, err
	}
	if st.ResetExpires, err = domain.CodexResetExpiry(body); err != nil {
		return domain.CodexState{}, err
	}
	return st, nil
}

// Reset spends one limit reset: the call behind Codex's own "Reset usage".
func (c *Codex) Reset(ctx context.Context) (string, error) {
	l, err := c.login()
	if err != nil {
		return "", err
	}
	// The id makes a repeated request spend one reset, not two.
	id := make([]byte, 16)
	if _, err := rand.Read(id); err != nil {
		return "", fmt.Errorf("codex limit reset: %w", err)
	}
	payload, err := json.Marshal(map[string]string{"redeem_request_id": fmt.Sprintf("%x-%x-%x-%x-%x", id[:4], id[4:6], id[6:8], id[8:10], id[10:])})
	if err != nil {
		return "", fmt.Errorf("codex limit reset: %w", err)
	}
	body, err := c.call(ctx, l, http.MethodPost, "/wham/rate-limit-reset-credits/consume", payload, "codex limit reset")
	if err != nil {
		return "", err
	}
	var r struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(body, &r); err != nil {
		return "", fmt.Errorf("codex limit reset: response is not JSON: %w", err)
	}
	if r.Code == "" {
		return "", errors.New("codex limit reset: response has no code")
	}
	return r.Code, nil
}

func (c *Codex) login() (domain.CodexLogin, error) {
	data, err := os.ReadFile(c.authFile)
	if errors.Is(err, fs.ErrNotExist) {
		return domain.CodexLogin{}, ports.ErrNoCodex
	}
	if err != nil {
		return domain.CodexLogin{}, fmt.Errorf("codex login: %w", err)
	}
	l, ok, err := domain.ParseCodexLogin(data)
	if err != nil {
		return domain.CodexLogin{}, err
	}
	if !ok {
		return domain.CodexLogin{}, ports.ErrNoCodex
	}
	return l, nil
}

func (c *Codex) call(ctx context.Context, l domain.CodexLogin, method, path string, payload []byte, what string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", what, err)
	}
	req.Header.Set("Authorization", "Bearer "+l.AccessToken)
	if l.AccountID != "" {
		req.Header.Set("ChatGPT-Account-Id", l.AccountID)
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return send(c.http, c.userAgent, req, what, l.AccessToken)
}
