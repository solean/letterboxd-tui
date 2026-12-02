package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/solean/letterboxd-tui/internal/letterboxd"
)

func TestWatchlistMembershipAcrossPages(t *testing.T) {
	m := NewModel("jane", letterboxd.NewClient(nil, "fixture"))
	m.activeTab = tabFilm
	m.film = letterboxd.Film{URL: letterboxd.BaseURL + "/film/later/"}
	page := func(n int, films ...letterboxd.WatchlistItem) {
		updated, _ := m.Update(watchlistMsg{page: n, items: films, sort: m.watchlistSortParam()})
		m = updated.(Model)
	}
	page(1, letterboxd.WatchlistItem{FilmURL: "/film/earlier/"})
	if _, known := m.watchlistState(); known {
		t.Fatal("absence from page one is not conclusive")
	}
	for _, key := range []rune{'w', 'u'} {
		updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{key}})
		if cmd == nil || !updated.(Model).watchlistPending {
			t.Errorf("key %c should request an explicit state", key)
		}
	}
	page(2, letterboxd.WatchlistItem{FilmURL: "/film/later/"})
	if in, known := m.watchlistState(); !known || !in {
		t.Fatal("expected positive membership from page two")
	}
	m.film.URL = letterboxd.BaseURL + "/film/absent/"
	// A repeated page stops pagination without proving that the list ended.
	page(3, letterboxd.WatchlistItem{FilmURL: "/film/later/"})
	if _, known := m.watchlistState(); known {
		t.Fatal("a repeated page does not confirm absence")
	}
	page(3)
	if in, known := m.watchlistState(); !known || in {
		t.Fatal("expected confirmed absence after the last page")
	}
}
