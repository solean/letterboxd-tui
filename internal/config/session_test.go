package config

import (
	"os"
	"testing"
)

func TestForgetSession(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	if err := ForgetSession(); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(); !os.IsNotExist(err) {
		t.Fatal("logout created a config")
	}
	if err := Save(Config{Username: "reader", Cookie: "fixture"}); err != nil {
		t.Fatal(err)
	}
	if err := ForgetSession(); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load()
	if err != nil || cfg != (Config{Username: "reader"}) {
		t.Fatal("logout did not preserve the profile")
	}
}
