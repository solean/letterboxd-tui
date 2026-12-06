package ui

import "strings"

func cookieHasCSRF(cookie string) bool {
	return strings.Contains(cookie, "com.xk72.webparts.csrf=")
}
