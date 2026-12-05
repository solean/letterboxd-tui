package ui

import (
	"testing"

	"github.com/solean/letterboxd-tui/internal/config"
)

func TestSaveCookiePreservesConfiguredProfile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	if err := config.Save(config.Config{Username: "owner", Cookie: "before"}); err != nil {
		t.Fatal(err)
	}
	if result := saveCookieCmd("after")().(cookieSavedMsg); result.err != nil {
		t.Fatal(result.err)
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Username != "owner" || cfg.Cookie != "after" {
		t.Fatal("cookie update changed the stored profile or lost the new cookie")
	}
}
