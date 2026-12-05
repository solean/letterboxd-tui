package logging

import (
	"errors"
	"os"
	"strings"
	"testing"
)

func TestLogErrorWritesContextAndCause(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("AppData", dir)
	LogError("profile fetch", errors.New("fixture timeout\nsecond line"))
	path, err := ErrorLogPath()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(string(data), " [profile fetch] fixture timeout\n  second line\n") {
		t.Fatalf("unexpected log entry %q", data)
	}
}
