package main

import (
	"testing"

	"github.com/solean/letterboxd-tui/internal/config"
	"github.com/solean/letterboxd-tui/internal/ui"
)

func TestCookieOnboardingPreservesConfiguredUsername(t *testing.T) {
	for _, cookie := range []string{"", "com.xk72.webparts.csrf=fixture"} {
		state := startupState{
			username:   "guest",
			needCookie: true,
			config:     config.Config{Username: "owner"},
		}
		state.applyOnboarding(ui.OnboardingResult{Cookie: cookie})
		if state.username != "guest" || state.config.Username != "owner" {
			t.Fatalf("unexpected session or saved username: %q, %q", state.username, state.config.Username)
		}
		if state.config.Cookie != cookie || state.configDirty != (cookie != "") {
			t.Fatal("unexpected cookie persistence after onboarding")
		}
	}
}
