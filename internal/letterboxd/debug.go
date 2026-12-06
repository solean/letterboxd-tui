package letterboxd

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"runtime/debug"
	"sort"
	"strings"
)

const maxDebugBody = 8192

type debugError struct {
	err   error
	stack string
}

func (e debugError) Error() string {
	if e.stack == "" {
		return e.err.Error()
	}
	return e.err.Error() + "\n" + e.stack
}

func (e debugError) Unwrap() error {
	return e.err
}

// diagnosticError keeps the underlying cause available to errors.Is and errors.As.
type diagnosticError struct {
	cause   error
	message string
}

func (e diagnosticError) Error() string { return e.message }
func (e diagnosticError) Unwrap() error { return e.cause }

func (c *Client) wrapDebug(err error) error {
	if err == nil || c == nil {
		return err
	}
	// Transport errors, redirects and response bodies can echo the token even
	// when the request headers themselves have been redacted.
	if csrf := cookieValue(c.Cookie, "com.xk72.webparts.csrf"); csrf != "" {
		message := err.Error()
		redacted := strings.NewReplacer(url.QueryEscape(csrf), "<redacted>", csrf, "<redacted>").Replace(message)
		if redacted != message {
			err = diagnosticError{cause: err, message: redacted}
		}
	}
	if !c.Debug {
		return err
	}
	var existing debugError
	if errors.As(err, &existing) {
		return err
	}
	return debugError{err: err, stack: string(debug.Stack())}
}

func (c *Client) httpStatusError(req *http.Request, resp *http.Response) error {
	body := readBodySnippet(resp.Body)
	if hasChallengeHeader(resp) || isCloudflareChallenge(resp.StatusCode, body) {
		return c.cloudflareError(req, resp, body)
	}
	return c.httpStatusErrorWithBody(req, resp, body)
}

func (c *Client) httpStatusErrorWithBody(req *http.Request, resp *http.Response, body string) error {
	if resp == nil {
		return c.wrapDebug(errors.New("unexpected nil response"))
	}
	if !c.Debug {
		return c.wrapDebug(fmt.Errorf("unexpected status %d for %s", resp.StatusCode, req.URL.String()))
	}
	lines := []string{fmt.Sprintf("unexpected status %d for %s", resp.StatusCode, req.URL.String())}
	if body != "" {
		lines = append(lines, "response body: "+body)
	}
	if headerLine := formatHeaders(resp.Header); headerLine != "" {
		lines = append(lines, "response headers: "+headerLine)
	}
	if headerLine := formatHeaders(req.Header); headerLine != "" {
		lines = append(lines, "request headers: "+headerLine)
	}
	return c.wrapDebug(errors.New(strings.Join(lines, "\n")))
}

func readBodySnippet(r io.Reader) string {
	data, _ := io.ReadAll(io.LimitReader(r, maxDebugBody+1))
	if len(data) == 0 {
		return ""
	}
	truncated := len(data) > maxDebugBody
	if truncated {
		data = data[:maxDebugBody]
	}
	body := strings.TrimSpace(string(data))
	if body == "" {
		return ""
	}
	if truncated {
		body += "...(truncated)"
	}
	return body
}

func formatHeaders(headers http.Header) string {
	if len(headers) == 0 {
		return ""
	}
	keys := make([]string, 0, len(headers))
	for key := range headers {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var b strings.Builder
	for i, key := range keys {
		if i > 0 {
			b.WriteString("; ")
		}
		b.WriteString(key)
		b.WriteString("=")
		b.WriteString(formatHeaderValue(key, headers.Values(key)))
	}
	return b.String()
}

func formatHeaderValue(key string, values []string) string {
	switch strings.ToLower(key) {
	case "cookie", "set-cookie", "authorization", "x-csrf-token":
		return "<redacted>"
	}
	return strings.Join(values, ",")
}
