package ui

import (
	"errors"
	"os/exec"
	"runtime"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/solean/letterboxd-tui/internal/letterboxd"
)

func TestCookieFreeFilmActionsOpenSelectedFilm(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	previous := execCommand
	t.Cleanup(func() { execCommand = previous })
	var opened []string
	execCommand = func(name string, args ...string) *exec.Cmd {
		opened = append(opened, args[len(args)-1])
		if runtime.GOOS == "windows" {
			return exec.Command("cmd", "/c", "exit", "0")
		}
		return exec.Command("true")
	}
	m := NewModel("viewer", nil)
	m.activeTab = tabFilm
	m.film = letterboxd.Film{URL: letterboxd.BaseURL + "/viewer/film/example/?tracking=x"}
	// An unavailable details page must still allow opening the film we selected.
	result, _ := m.Update(filmMsg{err: errors.New("details unavailable")})
	m = result.(Model)
	for _, shortcut := range []rune{'l', 'w', 'u'} {
		result, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{shortcut}})
		if cmd == nil {
			t.Fatalf("%c did not open a film", shortcut)
		}
		msg, ok := cmd().(filmWebsiteMsg)
		if !ok || msg.err != nil {
			t.Fatalf("%c result = %#v", shortcut, msg)
		}
		result, cmd = result.Update(msg)
		m = result.(Model)
		if cmd != nil || m.logModal || m.watchlistPending || m.film.WatchlistOK || m.watchlistStatus != "" {
			t.Fatalf("%c altered TUI account state", shortcut)
		}
	}
	if len(opened) != 3 {
		t.Fatalf("opened %v", opened)
	}
	for _, target := range opened {
		if target != letterboxd.BaseURL+"/film/example/" {
			t.Fatalf("wrong film target %q", target)
		}
	}
}

func TestFilmBrowserFailureStaysWithCurrentFilm(t *testing.T) {
	m := NewModel("viewer", nil)
	m.activeTab = tabFilm
	m.filmRequestID = 2
	m.film.Title = "Current film"
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	failed := errors.New("unavailable")
	model, _ := m.Update(filmWebsiteMsg{requestID: 1, err: failed})
	m = model.(Model)
	if m.filmBrowserFailed {
		t.Fatal("old browser result affected new film")
	}
	model, _ = m.Update(filmWebsiteMsg{requestID: 2, err: failed})
	m = model.(Model)
	if !strings.Contains(renderFilm(m, newTheme()), "Couldn’t open the film") || m.profileErr != nil {
		t.Fatal("missing film-specific error")
	}
	model, _ = m.Update(filmWebsiteMsg{requestID: 2})
	if model.(Model).filmBrowserFailed {
		t.Fatal("failed state persisted after successful open")
	}
}
