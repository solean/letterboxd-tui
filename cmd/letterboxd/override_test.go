package main

import (
	"testing"

	"github.com/solean/letterboxd-tui/internal/config"
	"github.com/solean/letterboxd-tui/internal/ui"
)

func TestTemporaryProfileDoesNotChangeSavedAccount(t *testing.T) {
	state := startupState{username: "guest", config: config.Config{Username: "owner", Cookie: "saved"}}
	state.applyOnboarding(ui.OnboardingResult{Username: "guest"})
	if state.config.Username != "owner" || state.config.Cookie != "saved" || state.configDirty {
		t.Fatal("temporary profile modified saved account")
	}
}
