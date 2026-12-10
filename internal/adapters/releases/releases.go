// Package releases tells the newest Claude Code version `claude update` would
// install (ports.Releases): the release channel Claude Code's settings name
// ("latest" unless autoUpdatesChannel says "stable"), read where that
// installation updates from: downloads.claude.ai for the native installer,
// the npm registry otherwise (PLAN F6).
package releases

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/diegofal/ccswitch/internal/ports"
)

// DefaultDownloads is where the native installer and `claude update` read a
// channel's version: <base>/<channel> is the version as plain text.
const DefaultDownloads = "https://downloads.claude.ai/claude-code-releases"

// DefaultNPM is the public npm registry.
const DefaultNPM = "https://registry.npmjs.org"

const (
	npmPackage = "/@anthropic-ai/claude-code/"
	timeout    = 20 * time.Second
	maxBody    = 1 << 20
)

var _ ports.Releases = (*Source)(nil)

// Config says which Claude Code files to read and where to ask.
type Config struct {
	SettingsFile string // <Claude dir>/settings.json, holds autoUpdatesChannel
	ConfigFile   string // .claude.json, holds installMethod
	Downloads    string // "" = DefaultDownloads
	NPM          string // "" = DefaultNPM
	Version      string // ccswitch's, sent as User-Agent ccswitch/<version>
}

// Source reads the channel and the install method on every call, so a
// channel changed in Claude Code counts from the next check on.
type Source struct {
	settingsFile, configFile string
	downloads, npm           string
	userAgent                string
	http                     *http.Client
}

// New returns a Source for c.
func New(c Config) *Source {
	if c.Downloads == "" {
		c.Downloads = DefaultDownloads
	}
	if c.NPM == "" {
		c.NPM = DefaultNPM
	}
	return &Source{
		settingsFile: c.SettingsFile, configFile: c.ConfigFile,
		downloads: strings.TrimRight(c.Downloads, "/"), npm: strings.TrimRight(c.NPM, "/"),
		userAgent: "ccswitch/" + c.Version, http: &http.Client{Timeout: timeout},
	}
}

// Latest returns the version the configured channel points at.
func (s *Source) Latest(ctx context.Context) (string, error) {
	channel, err := s.channel()
	if err != nil {
		return "", err
	}
	native, err := s.native()
	if err != nil {
		return "", err
	}
	if native {
		return s.fromDownloads(ctx, channel)
	}
	return s.fromNPM(ctx, channel)
}

// channel is autoUpdatesChannel from Claude Code's settings; "latest" when
// the file or the key is missing, as in Claude Code.
func (s *Source) channel() (string, error) {
	var doc struct {
		Channel string `json:"autoUpdatesChannel"`
	}
	if err := readJSON(s.settingsFile, &doc); err != nil {
		return "", fmt.Errorf("update channel: %w", err)
	}
	switch doc.Channel {
	case "", "latest":
		return "latest", nil
	case "stable":
		return "stable", nil
	}
	return "", fmt.Errorf("update channel: unknown autoUpdatesChannel %q in %s", doc.Channel, s.settingsFile)
}

// native is whether .claude.json says the native installer put Claude Code
// there; anything else updates through npm.
func (s *Source) native() (bool, error) {
	var doc struct {
		InstallMethod string `json:"installMethod"`
	}
	if err := readJSON(s.configFile, &doc); err != nil {
		return false, fmt.Errorf("install method: %w", err)
	}
	return doc.InstallMethod == "native", nil
}

// readJSON decodes file into v; a missing file leaves v as it is.
func readJSON(file string, v any) error {
	raw, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, v); err != nil {
		return fmt.Errorf("%s is not JSON: %w", file, err)
	}
	return nil
}

func (s *Source) fromDownloads(ctx context.Context, channel string) (string, error) {
	body, err := s.get(ctx, s.downloads+"/"+channel, "text/plain")
	if err != nil {
		return "", fmt.Errorf("downloads.claude.ai %s: %w", channel, err)
	}
	v := strings.TrimSpace(string(body))
	if v == "" || strings.ContainsAny(v, " \t\r\n<") {
		return "", fmt.Errorf("downloads.claude.ai %s: response is not a version", channel)
	}
	return v, nil
}

func (s *Source) fromNPM(ctx context.Context, channel string) (string, error) {
	body, err := s.get(ctx, s.npm+npmPackage+channel, "application/json")
	if err != nil {
		return "", fmt.Errorf("npm registry %s: %w", channel, err)
	}
	var doc struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(body, &doc); err != nil {
		return "", fmt.Errorf("npm registry %s: response is not JSON: %w", channel, err)
	}
	if doc.Version == "" {
		return "", fmt.Errorf("npm registry %s: response has no version", channel)
	}
	return doc.Version, nil
}

func (s *Source) get(ctx context.Context, url, accept string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", accept)
	req.Header.Set("User-Agent", s.userAgent)
	resp, err := s.http.Do(req)
	if err != nil {
		return nil, err
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	_ = resp.Body.Close() // the body is read; a close error changes nothing
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return body, nil
}
