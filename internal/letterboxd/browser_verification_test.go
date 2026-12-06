package letterboxd

import (
	"errors"
	"net/http"
	"testing"
)

func TestBrowserVerificationStopsRequest(t *testing.T) {
	actions := []struct {
		name string
		run  func(*Client) error
	}{
		{"profile", func(c *Client) error { _, err := c.Profile("fixture"); return err }},
		{"friend reviews", func(c *Client) error { _, err := c.FriendReviews("film", "fixture", 1); return err }},
		{"metadata", func(c *Client) error { _, err := c.filmJSON("film"); return err }},
		{"diary post", func(c *Client) error { return c.SaveDiaryEntry(DiaryEntryRequest{ViewingUID: "film:1"}) }},
		{"watchlist patch", func(c *Client) error {
			return c.SetWatchlist(WatchlistRequest{WatchlistID: "lid", FilmSlug: "fixture"}, true)
		}},
		{"watchlist post", func(c *Client) error {
			_, err := c.postWatchlist(BaseURL+"/film/fixture/watchlist/", nil, "")
			return err
		}},
	}
	for _, response := range []struct {
		name    string
		status  int
		body    string
		headers map[string]string
	}{
		{"challenge page", 403, "Just a moment", nil},
		{"challenge header", 200, "", map[string]string{"Cf-Mitigated": "challenge"}},
	} {
		for _, action := range actions {
			t.Run(response.name+"/"+action.name, func(t *testing.T) {
				calls := 0
				c := newTestClient(func(_ *http.Request) (*http.Response, error) {
					calls++
					return newHTTPResponse(response.status, response.body, response.headers), nil
				})
				if err := action.run(c); !errors.Is(err, ErrBrowserVerification) || calls != 1 {
					t.Fatalf("requests = %d, error = %v", calls, err)
				}
			})
		}
	}
}
