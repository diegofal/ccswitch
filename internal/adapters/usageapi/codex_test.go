package usageapi_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/diegofal/ccswitch/internal/adapters/usageapi"
	"github.com/diegofal/ccswitch/internal/domain"
	"github.com/diegofal/ccswitch/internal/ports"
	"github.com/diegofal/ccswitch/internal/testkit"
)

const codexAuth = `{"auth_mode":"chatgpt","OPENAI_API_KEY":null,"tokens":{"id_token":"fake-id","access_token":"` + access + `","refresh_token":"` + refresh + `","account_id":"acct-1"}}`

// codex is the adapter over an auth.json holding auth ("" = no file) and a
// server answering with h.
func codex(t *testing.T, auth string, h http.HandlerFunc) (*usageapi.Codex, string) {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	file := filepath.Join(t.TempDir(), "auth.json")
	if auth != "" {
		if err := os.WriteFile(file, []byte(auth), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return usageapi.NewCodex(file, srv.URL+"/", "1.2.3", &testkit.FakeClock{T: testkit.T0}), file
}

func TestCodexUsageReadsLimitsAndTheFirstExpiry(t *testing.T) {
	var paths []string
	c, file := codex(t, codexAuth, func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.Method+" "+r.URL.Path)
		for k, v := range map[string]string{
			"Authorization":      "Bearer " + access,
			"ChatGPT-Account-Id": "acct-1",
			"Accept":             "application/json",
			"User-Agent":         "ccswitch/1.2.3",
		} {
			if got := r.Header.Get(k); got != v {
				t.Errorf("%s: header %s = %q, want %q", r.URL.Path, k, got, v)
			}
		}
		name := "codex-usage-reached.json"
		if strings.HasSuffix(r.URL.Path, "/rate-limit-reset-credits") {
			name = "codex-reset-credits.json"
		}
		w.Write(testkit.Fixture(t, name)) //nolint:errcheck // test server
	})
	before, _ := os.ReadFile(file)
	st, err := c.Usage(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if st.Email != "dev@example.org" || st.Resets != 2 || !st.Usage.Reached() || !st.Usage.ReadAt.Equal(testkit.T0) {
		t.Errorf("state = %+v", st)
	}
	if want := time.Date(2026, 12, 12, 22, 24, 43, 443276000, time.UTC); !st.ResetExpires.Equal(want) {
		t.Errorf("first expiry = %v, want %v", st.ResetExpires, want)
	}
	if got := strings.Join(paths, ", "); got != "GET /wham/usage, GET /wham/rate-limit-reset-credits" {
		t.Errorf("calls = %s", got)
	}
	if after, _ := os.ReadFile(file); string(after) != string(before) {
		t.Error("auth.json was changed: Codex owns it")
	}
}

func TestCodexUsageWithoutResetsAsksOnce(t *testing.T) {
	calls := 0
	c, _ := codex(t, codexAuth, func(w http.ResponseWriter, _ *http.Request) {
		calls++
		io.WriteString(w, `{"rate_limit":{"primary_window":{"used_percent":3,"limit_window_seconds":604800,"reset_at":1794398400}}}`) //nolint:errcheck // test server
	})
	st, err := c.Usage(context.Background())
	if err != nil || calls != 1 || st.Resets != 0 || !st.ResetExpires.IsZero() {
		t.Errorf("state = %+v, err %v, calls %d", st, err, calls)
	}
}

func TestCodexWithoutAChatGPTLogin(t *testing.T) {
	for name, auth := range map[string]string{"no file": "", "api key": `{"OPENAI_API_KEY":"sk-fake","tokens":null}`} {
		c, _ := codex(t, auth, func(http.ResponseWriter, *http.Request) { t.Errorf("%s: no request expected", name) })
		if _, err := c.Usage(context.Background()); !errors.Is(err, ports.ErrNoCodex) {
			t.Errorf("%s: Usage err = %v, want ErrNoCodex", name, err)
		}
		if _, err := c.Reset(context.Background()); !errors.Is(err, ports.ErrNoCodex) {
			t.Errorf("%s: Reset err = %v, want ErrNoCodex", name, err)
		}
	}
	c, _ := codex(t, `{broken`, func(http.ResponseWriter, *http.Request) { t.Error("no request expected") })
	if _, err := c.Usage(context.Background()); err == nil || errors.Is(err, ports.ErrNoCodex) {
		t.Errorf("a broken auth.json is an error, not a missing login: %v", err)
	}
}

func TestCodexUsageFailures(t *testing.T) {
	cases := []struct {
		name         string
		status       int
		usage, reset string // bodies; reset "" = usage's
		unauthorized bool
	}{
		{"token refused", http.StatusUnauthorized, `{"detail":"` + access + `"}`, "", true},
		{"server error", http.StatusInternalServerError, "boom " + access, "", false},
		{"usage not json", http.StatusOK, "<html>", "", false},
		{"resets not json", http.StatusOK, string(testkit.Fixture(t, "codex-usage-reached.json")), "<html>", false},
	}
	for _, tc := range cases {
		c, _ := codex(t, codexAuth, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(tc.status)
			body := tc.usage
			if tc.reset != "" && strings.HasSuffix(r.URL.Path, "/rate-limit-reset-credits") {
				body = tc.reset
			}
			io.WriteString(w, body) //nolint:errcheck // test server
		})
		st, err := c.Usage(context.Background())
		noToken(t, err)
		if errors.Is(err, ports.ErrUnauthorized) != tc.unauthorized {
			t.Errorf("%s: err = %v, unauthorized want %v", tc.name, err, tc.unauthorized)
		}
		if len(st.Usage.Limits) != 0 || st.Resets != 0 {
			t.Errorf("%s: a failed read carries numbers: %+v", tc.name, st)
		}
	}
}

func TestCodexResetSpendsOne(t *testing.T) {
	uuid := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	var ids []string
	c, _ := codex(t, codexAuth, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/wham/rate-limit-reset-credits/consume" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Errorf("Content-Type = %q", got)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer "+access {
			t.Errorf("Authorization = %q", got)
		}
		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || len(body) != 1 {
			t.Errorf("body = %v, %v", body, err)
		}
		ids = append(ids, body["redeem_request_id"])
		io.WriteString(w, `{"code":"reset","windows_reset":1}`) //nolint:errcheck // test server
	})
	for range 2 {
		if code, err := c.Reset(context.Background()); err != nil || code != domain.CodexResetDone {
			t.Fatalf("Reset = %q, %v", code, err)
		}
	}
	if !uuid.MatchString(ids[0]) || ids[0] == ids[1] {
		t.Errorf("request ids = %v: want a new UUID per reset", ids)
	}
}

func TestCodexResetFailures(t *testing.T) {
	for name, tc := range map[string]struct {
		status int
		body   string
	}{
		"refused":  {http.StatusForbidden, access},
		"not json": {http.StatusOK, "<html>"},
		"no code":  {http.StatusOK, `{"windows_reset":0}`},
	} {
		c, _ := codex(t, codexAuth, func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(tc.status)
			io.WriteString(w, tc.body) //nolint:errcheck // test server
		})
		code, err := c.Reset(context.Background())
		noToken(t, err)
		if code != "" {
			t.Errorf("%s: code %q with an error", name, code)
		}
	}
}
