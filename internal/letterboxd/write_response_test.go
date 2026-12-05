package letterboxd

import (
	"net/http"
	"net/url"
	"testing"
)

func TestWriteAcknowledgements(t *testing.T) {
	for _, tc := range []struct {
		name, body         string
		status             int
		diary, patch, post bool
	}{
		{"acknowledged", `{"result":true}`, 200, true, true, true},
		{"sign-in", "<html>Sign in</html>", 200, false, false, false},
		{"rejected", `{"result":false}`, 200, false, false, false},
		{"errors override success", `{"success":true,"error":"Rejected"}`, 200, false, false, false},
		{"null", "null", 200, false, false, false},
		{"unrecognized", `{"message":"Sign in"}`, 200, false, false, false},
		{"blank", "", 200, false, false, false},
		{"empty patch response", "{}", 200, false, true, false},
		{"watchlist video", `{"videoMessage":{"videoUrl":"https://example.org/video"}}`, 200, false, true, false},
		{"invalid watchlist object", `{"videoMessage":false}`, 200, false, false, false},
		{"no content", "", 204, false, true, false},
		{"pending", `{"success":true}`, 202, false, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := newTestClient(func(req *http.Request) (*http.Response, error) {
				return newHTTPResponse(tc.status, tc.body, nil), nil
			})
			if got := c.SaveDiaryEntry(DiaryEntryRequest{ViewingUID: "film:1", JSONResponse: true}); (got == nil) != tc.diary {
				t.Errorf("diary error = %v", got)
			}
			if got := c.SetWatchlist(WatchlistRequest{WatchlistID: "lid"}, true); (got == nil) != tc.patch {
				t.Errorf("PATCH error = %v", got)
			}
			if _, got := c.postWatchlist(BaseURL+"/ajax/film/1/watchlist/", url.Values{}, ""); (got == nil) != tc.post {
				t.Errorf("POST error = %v", got)
			}
		})
	}
}

func TestRejectedPatchDoesNotTriggerSecondWrite(t *testing.T) {
	calls := 0
	c := newTestClient(func(req *http.Request) (*http.Response, error) {
		calls++
		return newHTTPResponse(200, `{"success":false}`, nil), nil
	})
	if err := c.SetWatchlist(WatchlistRequest{WatchlistID: "lid", FilmSlug: "slug"}, true); err == nil || calls != 1 {
		t.Fatalf("got %d writes, error %v", calls, err)
	}
}
