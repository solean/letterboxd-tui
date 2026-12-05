package letterboxd

import (
	"fmt"
	"net/http"
	"strconv"
	"testing"
)

func TestLegacyWatchlistVerifiesDesiredMembership(t *testing.T) {
	for _, tc := range []struct {
		name                 string
		before, after        string
		want, write, success bool
	}{
		{"add", "false", "true", true, true, true},
		{"remove", "true", "false", false, true, true},
		{"already present", "true", "", true, false, true},
		{"already absent", "false", "", false, false, true},
		{"membership unavailable", "null", "", true, false, false},
		{"add ignored", "false", "false", true, true, false},
		{"remove ignored", "true", "true", false, true, false},
		{"unverifiable result", "false", "null", true, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			writes := 0
			c := newTestClient(func(req *http.Request) (*http.Response, error) {
				switch req.URL.Path {
				case "/film/fixture/json":
					state := tc.before
					if writes > 0 {
						state = tc.after
					}
					return newHTTPResponse(200, fmt.Sprintf(`{"inWatchlist":%s}`, state), nil), nil
				case "/film/fixture/watchlist/":
					writes++
					if req.Method != http.MethodPost || req.FormValue("inWatchlist") != strconv.FormatBool(tc.want) {
						t.Fatal("incorrect legacy write")
					}
					return newHTTPResponse(200, `{"result":true}`, nil), nil
				default:
					t.Fatalf("unexpected request %s", req.URL.Path)
					return nil, nil
				}
			})
			err := c.SetWatchlist(WatchlistRequest{FilmSlug: "fixture", JSONResponse: true}, tc.want)
			if (err == nil) != tc.success || (writes == 1) != tc.write || writes > 1 {
				t.Errorf("writes=%d error=%v", writes, err)
			}
		})
	}
}

func TestLegacyWatchlistDoesNotReplayAnAmbiguousWrite(t *testing.T) {
	writes := 0
	c := newTestClient(func(req *http.Request) (*http.Response, error) {
		if req.Method == http.MethodGet {
			return newHTTPResponse(200, `{"inWatchlist":false}`, nil), nil
		}
		writes++
		return newHTTPResponse(http.StatusServiceUnavailable, "unavailable", nil), nil
	})
	if err := c.SetWatchlist(WatchlistRequest{FilmSlug: "fixture"}, true); err == nil || writes != 1 {
		t.Fatalf("writes=%d error=%v", writes, err)
	}
}
