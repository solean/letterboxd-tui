package letterboxd

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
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
		err := c.patchWatchlist(fmt.Sprintf("%s/api/v0/me/watchlist/%s", BaseURL, watchlistID), csrf, req.Referer, inWatchlist)
		if err == nil {
			return nil
		}
		if errors.Is(err, errUnconfirmedWrite) {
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
	if err != nil && filmID != "" && (status == http.StatusNotFound || status == http.StatusMethodNotAllowed) {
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

func (c *Client) patchWatchlist(reqURL, csrf, referer string, inWatchlist bool) error {
	const maxAttempts = 1
	useFallback := false
	payload := fmt.Sprintf(`{"inWatchlist":%t}`, inWatchlist)
	for attempt := 0; attempt <= maxAttempts; attempt++ {
		httpReq, err := http.NewRequest(http.MethodPatch, reqURL, strings.NewReader(payload))
		if err != nil {
			return c.wrapDebug(err)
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

		client := c.HTTP
		if useFallback {
			client = c.fallbackClient()
		}
		resp, err := client.Do(httpReq)
		if err != nil {
			return c.wrapDebug(err)
		}
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			if err := verifyWriteResponse(resp, http.MethodPatch); err != nil {
				return c.wrapDebug(fmt.Errorf("watchlist update failed: %w", err))
			}
			return nil
		}
		snippet := ""
		if data, _ := io.ReadAll(io.LimitReader(resp.Body, 512)); len(data) > 0 {
			snippet = strings.TrimSpace(string(data))
		}
		resp.Body.Close()
		isChallenge := isCloudflareChallenge(resp.StatusCode, snippet)
		if attempt < maxAttempts && (isChallenge || shouldRetryStatus(resp.StatusCode)) {
			if !useFallback {
				useFallback = true
				continue
			}
			time.Sleep(cloudflareBackoff(attempt))
			continue
		}
		if isChallenge {
			return c.cloudflareError(httpReq, resp, snippet)
		}
		if snippet != "" {
			return c.wrapDebug(fmt.Errorf("watchlist update failed: status %d body=%q", resp.StatusCode, snippet))
		}
		return c.wrapDebug(fmt.Errorf("watchlist update failed: status %d", resp.StatusCode))
	}
	return c.wrapDebug(errors.New("watchlist update failed: retry attempts exhausted"))
}

func (c *Client) postWatchlist(reqURL string, values url.Values, referer string) (int, error) {
	const maxAttempts = 1
	useFallback := false
	var lastStatus int
	for attempt := 0; attempt <= maxAttempts; attempt++ {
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

		client := c.HTTP
		if useFallback {
			client = c.fallbackClient()
		}
		resp, err := client.Do(httpReq)
		if err != nil {
			return 0, c.wrapDebug(err)
		}
		lastStatus = resp.StatusCode
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			if err := verifyWriteResponse(resp, http.MethodPost); err != nil {
				return resp.StatusCode, c.wrapDebug(fmt.Errorf("watchlist update failed: %w", err))
			}
			return resp.StatusCode, nil
		}
		snippet := ""
		if data, _ := io.ReadAll(io.LimitReader(resp.Body, 512)); len(data) > 0 {
			snippet = strings.TrimSpace(string(data))
		}
		resp.Body.Close()
		isChallenge := isCloudflareChallenge(resp.StatusCode, snippet)
		// Only replay a toggle when the request was explicitly denied. A server
		// error can arrive after the change was applied.
		if attempt < maxAttempts && (resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests) {
			if !useFallback {
				useFallback = true
				continue
			}
			time.Sleep(cloudflareBackoff(attempt))
			continue
		}
		if isChallenge {
			return resp.StatusCode, c.cloudflareError(httpReq, resp, snippet)
		}
		if snippet != "" {
			return resp.StatusCode, c.wrapDebug(fmt.Errorf("add to watchlist failed: status %d body=%q", resp.StatusCode, snippet))
		}
		return resp.StatusCode, c.wrapDebug(fmt.Errorf("add to watchlist failed: status %d", resp.StatusCode))
	}
	return lastStatus, c.wrapDebug(errors.New("add to watchlist failed: retry attempts exhausted"))
}
