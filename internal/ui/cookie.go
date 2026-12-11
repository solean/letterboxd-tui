package ui

import "strings"

func cookieHasCSRF(cookie string) bool {
	for field := range strings.SplitSeq(cookie, ";") {
		name, value, found := strings.Cut(strings.TrimSpace(field), "=")
		if found && name == "com.xk72.webparts.csrf" && strings.TrimSpace(value) != "" {
			return true
		}
	}
	return false
}

func sessionCookieValue(input string) string {
	value := strings.TrimSpace(input)
	if name, rest, ok := strings.Cut(value, ":"); ok && strings.EqualFold(name, "cookie") {
		return strings.TrimSpace(rest)
	}
	return value
}
