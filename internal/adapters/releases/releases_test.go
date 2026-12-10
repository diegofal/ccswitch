package releases_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/diegofal/ccswitch/internal/adapters/releases"
)

// rig is a Claude Code folder in a temp dir and one server standing in for
// both downloads.claude.ai (/dl/<channel>) and npm (/npm/@anthropic-ai/...).
type rig struct {
	dir      string
	srv      *httptest.Server
	asked    []string
	code     int
	dlBody   string
	npmBody  string
	settings string // settings.json; "" = no file
	config   string // .claude.json; "" = no file
}

func newRig(t *testing.T) *rig {
	t.Helper()
	r := &rig{dir: t.TempDir(), code: http.StatusOK,
		dlBody: "2.1.341\n", npmBody: `{"name":"@anthropic-ai/claude-code","version":"2.1.337","dist":{}}`}
	r.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		r.asked = append(r.asked, req.URL.Path)
		if ua := req.Header.Get("User-Agent"); ua != "ccswitch/1.2.3" {
			t.Errorf("User-Agent %q", ua)
		}
		w.WriteHeader(r.code)
		if strings.HasPrefix(req.URL.Path, "/dl/") {
			_, _ = io.WriteString(w, r.dlBody)
			return
		}
		_, _ = io.WriteString(w, r.npmBody)
	}))
	t.Cleanup(r.srv.Close)
	return r
}

func (r *rig) source(t *testing.T) *releases.Source {
	t.Helper()
	for name, body := range map[string]string{"settings.json": r.settings, ".claude.json": r.config} {
		if body == "" {
			continue
		}
		if err := os.WriteFile(filepath.Join(r.dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return releases.New(releases.Config{
		SettingsFile: filepath.Join(r.dir, "settings.json"),
		ConfigFile:   filepath.Join(r.dir, ".claude.json"),
		Downloads:    r.srv.URL + "/dl/",
		NPM:          r.srv.URL + "/npm",
		Version:      "1.2.3",
	})
}

const native = `{"installMethod":"native","oauthAccount":{}}`

// The fault seen 2026-12-10: a native install on "latest" got 2.1.341 from
// `claude update` while npm's latest tag said 2.1.337.
func TestNativeReadsTheDownloadsChannel(t *testing.T) {
	cases := map[string]struct{ settings, want, path string }{
		"no settings file": {"", "2.1.341", "/dl/latest"},
		"no channel key":   {`{"model":"x"}`, "2.1.341", "/dl/latest"},
		"latest":           {`{"autoUpdatesChannel":"latest"}`, "2.1.341", "/dl/latest"},
		"stable":           {`{"autoUpdatesChannel":"stable"}`, "2.1.341", "/dl/stable"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			r := newRig(t)
			r.settings, r.config = tc.settings, native
			v, err := r.source(t).Latest(context.Background())
			if err != nil || v != tc.want {
				t.Fatalf("Latest %q, %v", v, err)
			}
			if len(r.asked) != 1 || r.asked[0] != tc.path {
				t.Fatalf("asked %v, want only %s", r.asked, tc.path)
			}
		})
	}
}

func TestOtherInstallsReadTheNPMTag(t *testing.T) {
	cases := map[string]struct{ settings, config, path string }{
		"npm global, latest":  {"", `{"installMethod":"global"}`, "/npm/@anthropic-ai/claude-code/latest"},
		"npm global, stable":  {`{"autoUpdatesChannel":"stable"}`, `{"installMethod":"global"}`, "/npm/@anthropic-ai/claude-code/stable"},
		"no install method":   {"", `{}`, "/npm/@anthropic-ai/claude-code/latest"},
		"no .claude.json yet": {"", "", "/npm/@anthropic-ai/claude-code/latest"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			r := newRig(t)
			r.settings, r.config = tc.settings, tc.config
			v, err := r.source(t).Latest(context.Background())
			if err != nil || v != "2.1.337" {
				t.Fatalf("Latest %q, %v", v, err)
			}
			if len(r.asked) != 1 || r.asked[0] != tc.path {
				t.Fatalf("asked %v, want only %s", r.asked, tc.path)
			}
		})
	}
}

// A channel changed in Claude Code counts from the next check on.
func TestChannelIsReadOnEveryCall(t *testing.T) {
	r := newRig(t)
	r.config = native
	s := r.source(t)
	if _, err := s.Latest(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(r.dir, "settings.json"), []byte(`{"autoUpdatesChannel":"stable"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Latest(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(r.asked) != 2 || r.asked[1] != "/dl/stable" {
		t.Fatalf("asked %v", r.asked)
	}
}

func TestLatestFailures(t *testing.T) {
	cases := map[string]struct {
		settings, config string
		code             int
		dlBody, npmBody  string
		want             string
	}{
		"unknown channel":       {settings: `{"autoUpdatesChannel":"nightly"}`, config: native, want: `unknown autoUpdatesChannel "nightly"`},
		"settings not JSON":     {settings: `{`, config: native, want: "update channel"},
		"config not JSON":       {config: `{`, want: "install method"},
		"downloads 5xx":         {config: native, code: http.StatusBadGateway, want: "downloads.claude.ai latest: HTTP 502"},
		"downloads 404":         {config: native, code: http.StatusNotFound, want: "HTTP 404"},
		"downloads empty":       {config: native, dlBody: " \n", want: "not a version"},
		"downloads HTML":        {config: native, dlBody: "<html>", want: "not a version"},
		"downloads two words":   {config: native, dlBody: "2.1.341 extra", want: "not a version"},
		"npm 5xx":               {config: `{}`, code: http.StatusBadGateway, want: "npm registry latest: HTTP 502"},
		"npm bad JSON":          {config: `{}`, npmBody: "<html>", want: "not JSON"},
		"npm without a version": {config: `{}`, npmBody: `{"name":"x"}`, want: "no version"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			r := newRig(t)
			r.settings, r.config = tc.settings, tc.config
			if tc.code != 0 {
				r.code = tc.code
			}
			if tc.dlBody != "" {
				r.dlBody = tc.dlBody
			}
			if tc.npmBody != "" {
				r.npmBody = tc.npmBody
			}
			_, err := r.source(t).Latest(context.Background())
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error %v, want %q", err, tc.want)
			}
		})
	}
}

func TestUnreadableFiles(t *testing.T) {
	dir := t.TempDir()
	for _, c := range []releases.Config{{SettingsFile: dir}, {ConfigFile: dir}} {
		if _, err := releases.New(c).Latest(context.Background()); err == nil {
			t.Fatalf("want an error for a folder read as a file: %+v", c)
		}
	}
}

func TestUnreachable(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()
	dir := t.TempDir()
	cfg := filepath.Join(dir, ".claude.json")
	if err := os.WriteFile(cfg, []byte(native), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := releases.New(releases.Config{ConfigFile: cfg, Downloads: srv.URL}).Latest(context.Background()); err == nil {
		t.Fatal("want an error for a closed server")
	}
	if _, err := releases.New(releases.Config{ConfigFile: cfg, Downloads: "::"}).Latest(context.Background()); err == nil {
		t.Fatal("want an error for a bad base URL")
	}
}

func TestDefaults(t *testing.T) {
	if releases.DefaultDownloads != "https://downloads.claude.ai/claude-code-releases" || releases.DefaultNPM != "https://registry.npmjs.org" {
		t.Fatal("default sources changed")
	}
	if releases.New(releases.Config{}) == nil {
		t.Fatal("nil source")
	}
}
