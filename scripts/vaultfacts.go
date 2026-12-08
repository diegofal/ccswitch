//go:build ignore

// vaultfacts prints, per vault account, the dates of its login and whether
// its tokens are there; never a token. Read only.
// Usage: go run scripts/vaultfacts.go
package main

import (
	"fmt"
	"os"
	"time"

	"github.com/diegofal/ccswitch/internal/adapters/paths"
	"github.com/diegofal/ccswitch/internal/adapters/vault"
)

func main() {
	dir, err := paths.DataDir()
	if err != nil {
		panic(err)
	}
	v, err := vault.Open(dir)
	if err != nil {
		panic(err)
	}
	accts, err := v.Load()
	if err != nil {
		panic(err)
	}
	day := func(t time.Time, err error) string {
		if err != nil {
			return "error: " + err.Error()
		}
		if t.IsZero() {
			return "-"
		}
		return t.Local().Format("2006-01-02 15:04")
	}
	for _, a := range accts {
		_, aerr := a.AccessToken()
		_, rerr := a.RefreshToken()
		fmt.Fprintf(os.Stdout, "%s\n  captured %s · access token %v · refresh token %v\n  access expires %s · refresh expires %s\n",
			a.Email, a.CapturedAt.Local().Format("2006-01-02 15:04"), aerr == nil, rerr == nil,
			day(a.ExpiresAt()), day(a.RefreshExpiresAt()))
	}
}
