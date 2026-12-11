package main

import (
	"github.com/solean/letterboxd-tui/internal/config"
	"github.com/solean/letterboxd-tui/internal/ui"
	"testing"
)

func TestSetupKeepsSessionOnlyForSameAccount(t *testing.T) {
	for _, tc := range []struct{ username, wantCookie string }{{"Owner", "saved"}, {"other", ""}} {
		state := startupState{needUsername: true, cookie: "saved", config: config.Config{Username: "owner", Cookie: "saved"}}
		state.applyOnboarding(ui.OnboardingResult{Username: tc.username, Cancelled: true})
		if state.configDirty || state.config.Cookie != "saved" {
			t.Fatal("cancel modified setup")
		}
		state.applyOnboarding(ui.OnboardingResult{Username: tc.username})
		if state.username != tc.username || state.config.Username != tc.username || state.cookie != tc.wantCookie || state.config.Cookie != tc.wantCookie || !state.configDirty {
			t.Errorf("unexpected saved profile or session for %s", tc.username)
		}
	}
}
