package ui

import (
	"net/http"
	"testing"
)

func TestCookieRefreshPreservesCredentialsForQueuedCommands(t *testing.T) {
	var cookies []string
	client := newStubClient(func(req *http.Request) (*http.Response, error) {
		cookies = append(cookies, req.Header.Get("Cookie"))
		return newHTTPResponse(http.StatusOK, "<html></html>"), nil
	})
	client.Debug = true
	m := NewModel("jane", client)
	pending := fetchProfileCmd(client, "jane")
	m.cookieModal = true
	m.cookiePending = "com.xk72.webparts.csrf=new"
	updated, _ := m.Update(cookieSavedMsg{})
	out := updated.(Model)
	pending()
	fetchProfileCmd(out.client, "jane")()
	if len(cookies) != 2 || cookies[0] != "com.xk72.webparts.csrf=csrf123" || cookies[1] != m.cookiePending || !out.client.Debug {
		t.Fatal("expected queued and refreshed commands to keep their respective credentials and debug setting")
	}
}
