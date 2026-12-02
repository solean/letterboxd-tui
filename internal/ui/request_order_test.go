package ui

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/solean/letterboxd-tui/internal/letterboxd"
)

func TestFilmNavigationIgnoresLateDetailsReviewsAndWrites(t *testing.T) {
	client := newStubClient(func(r *http.Request) (*http.Response, error) {
		switch {
		case r.Method == http.MethodPatch:
			return newHTTPResponse(http.StatusNoContent, ""), nil
		case strings.HasSuffix(r.URL.Path, "/json"):
			return newHTTPResponse(http.StatusOK, `{"lid":"lid1","id":1,"inWatchlist":false}`), nil
		case strings.Contains(r.URL.Path, "/reviews/"):
			return newHTTPResponse(http.StatusOK, `<div class="production-viewing"><span class="displayname">Jane</span><div class="js-review-body">A review</div></div>`), nil
		default:
			return newHTTPResponse(http.StatusOK, fmt.Sprintf(`<meta property="og:title" content="%s">`, r.URL.Path)), nil
		}
	})
	m := NewModel("jane", client)
	m.activeTab = tabDiary
	m.lastTab = tabDiary
	m.diary = []letterboxd.DiaryEntry{{FilmURL: "/film/a/"}, {FilmURL: "/film/b/"}}
	selectFilm := tea.KeyMsg{Type: tea.KeyEnter}
	addToWatchlist := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'w'}}

	next, first := m.Update(selectFilm)
	firstDetails := first()
	next, loadReviews := next.Update(firstDetails)
	firstReviews := loadReviews().(tea.BatchMsg)
	next, firstWrite := next.Update(addToWatchlist)
	next, _ = next.Update(tea.KeyMsg{Type: tea.KeyEsc})
	next, _ = next.Update(tea.KeyMsg{Type: tea.KeyDown})
	next, second := next.Update(selectFilm)
	next, _ = next.Update(second())
	next, secondWrite := next.Update(addToWatchlist)
	if firstWrite == nil || secondWrite == nil {
		t.Fatal("expected a watchlist command for each film")
	}

	next, cmd := next.Update(firstDetails)
	if cmd != nil || next.(Model).film.Title != "/film/b/" {
		t.Fatal("older details replaced the selected film")
	}
	for _, load := range firstReviews {
		next, cmd = next.Update(load())
		if cmd != nil || len(next.(Model).popReviews)+len(next.(Model).friendReviews) != 0 {
			t.Fatal("older reviews appeared on the selected film")
		}
	}
	next, refresh := next.Update(firstWrite())
	out := next.(Model)
	if !out.watchlistPending || out.film.InWatchlist || out.watchlistStatus != "Adding to watchlist..." {
		t.Fatal("older watchlist response completed the current film's write")
	}
	if refresh == nil {
		t.Fatal("missing watchlist refresh after a successful write")
	}
	if _, ok := refresh().(watchlistMsg); !ok {
		t.Fatal("older write should refresh only the account watchlist")
	}
	next, _ = next.Update(secondWrite())
	out = next.(Model)
	if out.watchlistPending || !out.film.InWatchlist || out.watchlistStatus != "Added to watchlist." {
		t.Fatal("current write did not update the selected film")
	}
}

func TestOnlyLatestSearchUpdatesResults(t *testing.T) {
	client := newStubClient(func(r *http.Request) (*http.Response, error) {
		title := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/s/search/films/"), "/")
		return newHTTPResponse(http.StatusOK, fmt.Sprintf(`<li class="search-result"><div class="react-component" data-item-name="%s" data-item-link="/film/example/"></div></li>`, title)), nil
	})
	m := NewModel("jane", client)
	m.activeTab = tabSearch
	m.resetTabPosition()
	m.searchInput.SetValue("first")
	next, first := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	next, _ = next.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = next.(Model)
	m.searchInput.SetValue("second")
	next, second := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	next, _ = next.Update(second())
	next, _ = next.Update(first())
	out := next.(Model)
	if len(out.searchResults) != 1 || out.searchResults[0].Title != "second" {
		t.Fatal("older query replaced the latest results")
	}
	next, _ = next.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	next, third := next.Update(tea.KeyMsg{Type: tea.KeyEnter})
	next, _ = next.Update(tea.KeyMsg{Type: tea.KeyTab})
	next, _ = next.Update(tea.KeyMsg{Type: tea.KeyShiftTab})
	next, _ = next.Update(third())
	out = next.(Model)
	if out.activeTab != tabSearch || !out.searchFocusInput || out.searchLoading || len(out.searchResults) != 0 {
		t.Fatal("abandoned query changed the reopened search tab")
	}
}
