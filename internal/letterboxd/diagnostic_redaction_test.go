package letterboxd

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestFollowingActivityRedactsCSRFFromDiagnostics(t *testing.T) {
	const token = "fixture+token/value"
	transportErr := errors.New("request interrupted")
	for _, debug := range []bool{false, true} {
		for _, failTransport := range []bool{false, true} {
			client := newTestClient(func(req *http.Request) (*http.Response, error) {
				if got := req.URL.Query().Get("__csrf"); got != token {
					t.Fatalf("unexpected CSRF on outgoing request")
				}
				if failTransport {
					return nil, transportErr
				}
				return newHTTPResponse(400, "invalid token: "+token, nil), nil
			})
			client.Cookie = "com.xk72.webparts.csrf=" + token
			client.Debug = debug
			_, err := client.FollowingActivity("fixture", "page2")
			if err == nil || strings.Contains(err.Error(), token) || strings.Contains(err.Error(), url.QueryEscape(token)) {
				t.Fatalf("expected a redacted error, debug=%t transport=%t", debug, failTransport)
			}
			if !strings.Contains(err.Error(), "following/") || (failTransport && !errors.Is(err, transportErr)) {
				t.Fatal("expected request context and original cause")
			}
		}
	}
}

func TestDebugRedactsCSRFHeader(t *testing.T) {
	client := NewClient(nil, "")
	client.Debug = true
	req, err := http.NewRequest(http.MethodPatch, BaseURL+"/api/v0/me/watchlist/film", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-CSRF-Token", "fixture-header")
	message := client.cloudflareError(req, newHTTPResponse(403, "", nil), "").Error()
	if strings.Contains(message, "fixture-header") || !strings.Contains(message, "<redacted>") {
		t.Fatal("expected redacted challenge diagnostic")
	}
}
