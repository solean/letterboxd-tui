package letterboxd

import (
	"errors"
	"net/http"
	"strings"
	"testing"
)

func TestSessionIdentity(t *testing.T) {
	for _, tc := range []struct {
		name       string
		status     int
		headers    map[string]string
		body, want string
		challenge  bool
	}{
		{"settings form", 200, nil, "<title>Settings • Letterboxd</title><form><input name=username value=owner></form>", "owner", false},
		{"signed out", 200, nil, "<title>Sign in • Letterboxd</title><form><input name=username value=someone><input type=password></form>", "", false},
		{"unrecognized", 200, nil, "<main><a href='/owner/'>owner</a></main>", "", false},
		{"challenge", 403, map[string]string{"Cf-Mitigated": "challenge"}, "secret-reflection", "", true},
		{"redirect", 302, map[string]string{"Location": "https://example.org/secret-reflection"}, "", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			c := newTestClient(func(r *http.Request) (*http.Response, error) {
				calls++
				if r.URL.Host != "letterboxd.com" || calls > 1 {
					t.Fatal("followed a redirect")
				}
				return newHTTPResponse(tc.status, tc.body, tc.headers), nil
			})
			name, err := c.SessionUsername("private=secret-reflection")
			if calls != 1 || name != tc.want || (err == nil) != (tc.want != "") || errors.Is(err, ErrBrowserVerification) != tc.challenge {
				t.Fatalf("unexpected session check result for %s", tc.name)
			}
			if err != nil && strings.Contains(err.Error(), "secret-reflection") {
				t.Fatal("response data leaked into error")
			}
		})
	}
}
