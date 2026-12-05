package letterboxd

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

type WatchlistRequest struct {
	WatchlistID  string
	FilmID       string
	FilmSlug     string
	Referer      string
	JSONResponse bool
}

func (c *Client) AddToWatchlist(req WatchlistRequest) error {
	return c.SetWatchlist(req, true)
}

func (c *Client) RemoveFromWatchlist(req WatchlistRequest) error {
	return c.SetWatchlist(req, false)
}

func (c *Client) SetWatchlist(req WatchlistRequest, inWatchlist bool) error {
	watchlistID := strings.TrimSpace(req.WatchlistID)
	slug := strings.TrimSpace(req.FilmSlug)
	if slug == "" {
		slug = FilmSlug(req.Referer)
	}
	filmID := strings.TrimSpace(req.FilmID)
	if watchlistID == "" && slug == "" && filmID == "" {
		return c.wrapDebug(errors.New("missing film id"))
	}
	csrf := cookieValue(c.Cookie, "com.xk72.webparts.csrf")
	if csrf == "" {
		return c.wrapDebug(errors.New("missing csrf token in cookie"))
	}

	var lastErr error
	var current *bool
	if watchlistID == "" && slug != "" {
		meta, err := c.filmJSON(slug)
		if err != nil {
			return err
		}
		watchlistID = meta.LID
		current = meta.InWatchlist
	}
	if watchlistID != "" {
		status, err := c.patchWatchlist(fmt.Sprintf("%s/api/v0/me/watchlist/%s", BaseURL, watchlistID), csrf, req.Referer, inWatchlist)
		if err == nil {
			return nil
		}
		if (status != http.StatusNotFound && status != http.StatusMethodNotAllowed) || errors.Is(err, ErrBrowserVerification) {
			return err
		}
		lastErr = c.wrapDebug(err)
	}

	// Legacy handlers can toggle membership. Only write when we can read the
	// film's current state, and check it again before reporting success.
	if slug == "" {
		if lastErr != nil {
			return lastErr
		}
		return c.wrapDebug(errors.New("cannot verify watchlist membership without a film slug"))
	}
	if lastErr != nil {
		// The PATCH could have taken effect even if its response failed.
		meta, err := c.filmJSON(slug)
		if err != nil {
			return err
		}
		current = meta.InWatchlist
	}
	if current == nil {
		return c.wrapDebug(errors.New("current watchlist membership is unknown"))
	}
	if *current == inWatchlist {
		return nil
	}

	values := url.Values{}
	if req.JSONResponse {
		values.Set("json", "true")
	}
	values.Set("__csrf", csrf)
	values.Set("inWatchlist", strconv.FormatBool(inWatchlist))
	if filmID != "" {
		values.Set("filmId", filmID)
		values.Set("filmID", filmID)
	}

	status, err := c.postWatchlist(fmt.Sprintf("%s/film/%s/watchlist/", BaseURL, slug), values, req.Referer)
	if err != nil && !errors.Is(err, ErrBrowserVerification) && filmID != "" && (status == http.StatusNotFound || status == http.StatusMethodNotAllowed) {
		_, err = c.postWatchlist(fmt.Sprintf("%s/ajax/film/%s/watchlist/", BaseURL, filmID), values, req.Referer)
	}
	if err != nil {
		return err
	}

	meta, err := c.filmJSON(slug)
	if err != nil {
		return err
	}
	if meta.InWatchlist == nil || *meta.InWatchlist != inWatchlist {
		return c.wrapDebug(errors.New("Letterboxd did not confirm the requested watchlist membership"))
	}
	return nil
}

func (c *Client) patchWatchlist(reqURL, csrf, referer string, inWatchlist bool) (int, error) {
	payload := fmt.Sprintf(`{"inWatchlist":%t}`, inWatchlist)
	httpReq, err := http.NewRequest(http.MethodPatch, reqURL, strings.NewReader(payload))
	if err != nil {
		return 0, c.wrapDebug(err)
	}
	applyDefaultHeaders(httpReq)
	httpReq.Header.Set("Content-Type", "application/json; charset=UTF-8")
	httpReq.Header.Set("Accept", "*/*")
	httpReq.Header.Set("Origin", BaseURL)
	httpReq.Header.Set("X-CSRF-Token", csrf)
	if strings.TrimSpace(referer) != "" {
		httpReq.Header.Set("Referer", referer)
	}
	if c.Cookie != "" {
		httpReq.Header.Set("Cookie", c.Cookie)
	}

	return c.sendWrite(httpReq, "watchlist update failed")
}

func (c *Client) postWatchlist(reqURL string, values url.Values, referer string) (int, error) {
	httpReq, err := http.NewRequest(http.MethodPost, reqURL, strings.NewReader(values.Encode()))
	if err != nil {
		return 0, c.wrapDebug(err)
	}
	applyDefaultHeaders(httpReq)
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	httpReq.Header.Set("Origin", BaseURL)
	httpReq.Header.Set("Accept", "application/json, text/javascript, */*; q=0.01")
	httpReq.Header.Set("X-Requested-With", "XMLHttpRequest")
	if strings.TrimSpace(referer) != "" {
		httpReq.Header.Set("Referer", referer)
	}
	if c.Cookie != "" {
		httpReq.Header.Set("Cookie", c.Cookie)
	}

	return c.sendWrite(httpReq, "watchlist update failed")
}
