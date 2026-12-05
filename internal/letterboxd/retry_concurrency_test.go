package letterboxd

import (
	"errors"
	"net/http"
	"sync"
	"testing"
)

func TestConcurrentFetchRetries(t *testing.T) {
	for _, preface := range []bool{false, true} {
		var requested sync.Map
		c := newTestClient(func(req *http.Request) (*http.Response, error) {
			if _, retried := requested.LoadOrStore(req.URL.Path, true); !retried {
				if preface {
					return nil, errors.New("malformed HTTP response")
				}
				return newHTTPResponse(http.StatusForbidden, "", nil), nil
			}
			return newHTTPResponse(http.StatusOK, "<html></html>", nil), nil
		})
		start := make(chan struct{})
		var group sync.WaitGroup
		for _, path := range []string{"/profile/", "/diary/", "/watchlist/", "/activity/"} {
			group.Add(1)
			go func() {
				defer group.Done()
				<-start
				if _, err := c.fetchDocument(BaseURL + path); err != nil {
					t.Error(err)
				}
			}()
		}
		close(start)
		group.Wait()
	}
}
