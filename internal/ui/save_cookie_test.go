package ui

import (
	"net/http"
	"testing"

	"github.com/solean/letterboxd-tui/internal/config"
)

func TestSaveCookiePreservesConfiguredProfile(t *testing.T) {
	for _, tc := range []struct{ name, account, saved string }{
		{"matching account", "Owner", "after"},
		{"different account", "someone_else", "before"},
		{"missing identity", "", "before"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("HOME", dir)
			t.Setenv("XDG_CONFIG_HOME", dir)
			if err := config.Save(config.Config{Username: "owner", Cookie: "before"}); err != nil {
				t.Fatal(err)
			}
			client := newStubClient(func(r *http.Request) (*http.Response, error) {
				if r.Header.Get("Cookie") != "after" || r.Method != "GET" || r.URL.String() != "https://letterboxd.com/settings/" {
					t.Fatal("unexpected session check")
				}
				return newHTTPResponse(200, "<header><a href='/"+tc.account+"/'><img>"+tc.account+"</a></header>"), nil
			})
			if result := saveCookieCmd(client, "after")().(cookieSavedMsg); (result.err == nil) != (tc.saved == "after") {
				t.Fatal("wrong session check result")
			}
			cfg, err := config.Load()
			if err != nil || cfg.Username != "owner" || cfg.Cookie != tc.saved {
				t.Fatal("wrong config after session check")
			}
		})
	}
}

func TestSessionCookieInput(t *testing.T) {
	const valid = "session=example; com.xk72.webparts.csrf=value"
	for _, input := range []string{valid, "Cookie: " + valid, "cookie: " + valid + "\r\n"} {
		if got := sessionCookieValue(input); got != valid || !cookieHasCSRF(got) {
			t.Fatal("expected a usable cookie value")
		}
	}
	for _, input := range []string{"session=com.xk72.webparts.csrf=value", "com.xk72.webparts.csrf="} {
		if cookieHasCSRF(input) {
			t.Fatal("accepted missing CSRF value")
		}
	}
}
