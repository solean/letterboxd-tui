package main

import (
	"testing"

	"github.com/solean/letterboxd-tui/internal/config"
)

func TestRestartSetupDropsPreviousCookie(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	const previousCookie = "com.xk72.webparts.csrf=old"
	if err := config.Save(config.Config{Username: "original", Cookie: previousCookie}); err != nil {
		t.Fatal(err)
	}
	state, err := resolveStartup("")
	if err != nil {
		t.Fatal(err)
	}
	state.restartSetup()
	if state.cookie != "" || !state.needUsername || !state.needCookie {
		t.Fatal("restarted setup should prompt with an empty cookie")
	}
	// The reset is only persisted when the user completes setup.
	unchanged, err := config.Load()
	if err != nil || unchanged.Cookie != previousCookie {
		t.Fatalf("existing config changed before setup finished: %v", err)
	}
	state.config.Username = "replacement"
	if err := config.Save(state.config); err != nil {
		t.Fatal(err)
	}
	next, err := resolveStartup("")
	if err != nil {
		t.Fatal(err)
	}
	if next.username != "replacement" || next.cookie != "" || !next.needCookie {
		t.Fatal("replacement profile inherited credentials from the previous setup")
	}
}
