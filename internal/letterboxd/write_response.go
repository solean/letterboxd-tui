package letterboxd

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

var errUnconfirmedWrite = errors.New("Letterboxd did not confirm the change")

// sendWrite sends one mutation. A missing acknowledgement can mean the server
// applied the change even though the client received an error.
func (c *Client) sendWrite(req *http.Request, action string) (int, error) {
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return 0, c.wrapDebug(err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 || hasChallengeHeader(resp) {
		defer resp.Body.Close()
		return resp.StatusCode, fmt.Errorf("%s: %w", action, c.httpStatusError(req, resp))
	}
	if err := verifyWriteResponse(resp, req.Method); err != nil {
		return resp.StatusCode, c.wrapDebug(fmt.Errorf("%s: %w", action, err))
	}
	return resp.StatusCode, nil
}

func verifyWriteResponse(resp *http.Response, method string) error {
	defer resp.Body.Close()
	if method == http.MethodPatch && resp.StatusCode == http.StatusNoContent {
		return nil
	}
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("%w (HTTP %d)", errUnconfirmedWrite, resp.StatusCode)
	}
	const limit = 1 << 20
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return fmt.Errorf("%w: %w", errUnconfirmedWrite, err)
	}
	if len(body) > limit {
		return fmt.Errorf("%w: oversized response", errUnconfirmedWrite)
	}
	// Some website handlers return a plain acknowledgement.
	if bytes.Equal(bytes.TrimSpace(body), []byte("ok")) {
		return nil
	}
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil || payload == nil {
		return errUnconfirmedWrite
	}
	if message := extractJSONError(payload); message != "" {
		return fmt.Errorf("%w: %s", errUnconfirmedWrite, message)
	}
	confirmed := false
	for _, key := range []string{"success", "result"} {
		value, present := payload[key]
		if !present {
			continue
		}
		if value == true {
			confirmed = true
			continue
		}
		if result, ok := value.(string); ok {
			switch strings.ToLower(strings.TrimSpace(result)) {
			case "true", "success", "ok":
				confirmed = true
				continue
			}
		}
		for _, key := range []string{"message", "messages"} {
			if message := extractJSONMessage(payload[key]); message != "" {
				return fmt.Errorf("%w: %s", errUnconfirmedWrite, message)
			}
		}
		return fmt.Errorf("%w: unknown error", errUnconfirmedWrite)
	}
	// The watchlist API returns an object with a single optional videoMessage.
	if method == http.MethodPatch {
		if len(payload) == 0 {
			return nil
		}
		if video, present := payload["videoMessage"]; present && len(payload) == 1 {
			if video == nil {
				return nil
			}
			if object, ok := video.(map[string]any); ok && extractJSONString(object, "videoUrl") != "" {
				return nil
			}
		}
	}
	if !confirmed {
		return errUnconfirmedWrite
	}
	return nil
}
