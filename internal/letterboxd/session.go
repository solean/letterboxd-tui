package letterboxd

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

var memberName = regexp.MustCompile("^[A-Za-z0-9_-]{1,64}$")

// SessionUsername checks a candidate session without following redirects or
// including potentially sensitive response content in diagnostics.
func (c *Client) SessionUsername(cookie string) (string, error) {
	req, err := http.NewRequest(http.MethodGet, BaseURL+"/settings/", nil)
	if err != nil {
		return "", err
	}
	applyDefaultHeaders(req)
	req.Header.Set("Cookie", cookie)
	client := http.Client{
		Transport:     c.HTTP.Transport,
		Timeout:       c.HTTP.Timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", errors.New("couldn’t reach Letterboxd to check the session")
	}
	defer resp.Body.Close()
	if hasChallengeHeader(resp) {
		return "", ErrBrowserVerification
	}
	if resp.StatusCode == http.StatusUnauthorized {
		return "", errors.New("Letterboxd requires a signed-in session")
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Letterboxd could not confirm the session (HTTP %d)", resp.StatusCode)
	}
	doc, err := goquery.NewDocumentFromReader(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", errors.New("couldn’t read Letterboxd’s account settings")
	}
	title := strings.ToLower(doc.Find("title").First().Text())
	if strings.Contains(title, "sign in") {
		return "", errors.New("Letterboxd requires a signed-in session")
	}
	if strings.Contains(title, "settings") {
		input := doc.Find("form input[name=username][value]").FilterFunction(func(_ int, input *goquery.Selection) bool {
			return input.Closest("form").Find("input[type=password]").Length() == 0
		}).First()
		if name := strings.TrimSpace(input.AttrOr("value", "")); memberName.MatchString(name) {
			return name, nil
		}
	}
	// Letterboxd also displays the account's username beside its avatar in the header.
	var account string
	doc.Find("header a[href]").EachWithBreak(func(_ int, a *goquery.Selection) bool {
		href, err := url.Parse(a.AttrOr("href", ""))
		if err != nil || href.Scheme != "" && href.Scheme != "https" || href.Host != "" && href.Host != "letterboxd.com" {
			return true
		}
		name := strings.Trim(href.Path, "/")
		if a.Find("img").Length() == 0 || !memberName.MatchString(name) || !strings.EqualFold(strings.TrimSpace(a.Text()), name) {
			return true
		}
		account = name
		return false
	})
	if account == "" {
		return "", errors.New("couldn’t confirm the signed-in account from Letterboxd’s settings")
	}
	return account, nil
}
