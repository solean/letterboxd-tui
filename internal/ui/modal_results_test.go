package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/solean/letterboxd-tui/internal/letterboxd"
)

func TestFormsReceiveInputWhileBackgroundResultsUpdateTheirOwners(t *testing.T) {
	for _, form := range []string{"cookie", "diary"} {
		t.Run(form, func(t *testing.T) {
			m := NewModel("jane", nil)
			sized, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
			m = sized.(Model)
			m.activeTab = tabFilm
			m.film = letterboxd.Film{Title: "Before refresh", ViewingUID: "film:123", URL: letterboxd.BaseURL + "/film/inception/"}
			if form == "cookie" {
				m.promptCookieUpdate("Refresh cookie")
			} else {
				m = m.startLogModal()
			}
			next, _ := m.Update(diaryMsg{page: 1, sort: m.diarySortParam(), items: []letterboxd.DiaryEntry{{Title: "Diary row"}}})
			next, _ = next.Update(filmMsg{film: letterboxd.Film{Title: "Updated film", URL: m.film.URL}})
			out := next.(Model)
			if len(out.diary) != 1 || out.diary[0].Title != "Diary row" || out.film.Title != "Updated film" {
				t.Fatal("form dropped an incoming result")
			}
			if !out.cookieModal && !out.logModal {
				t.Fatal("background result dismissed the active form")
			}
			next, _ = out.Update(tea.KeyMsg{Type: tea.KeyEsc})
			out = next.(Model)
			if out.activeTab != tabFilm || out.logModal || out.cookieModal || !strings.Contains(out.View(), "Updated film") {
				t.Fatal("film changes were not visible after closing the form")
			}
		})
	}
}

func TestDiaryCompletionWhileCookieFormIsInFront(t *testing.T) {
	m := NewModel("jane", nil)
	m.activeTab = tabFilm
	m.film = letterboxd.Film{ViewingUID: "film:123"}
	m = m.startLogModal()
	m.logForm.submitting = true
	m.promptCookieUpdate("Refresh cookie")
	next, cmd := m.Update(logResultMsg{})
	out := next.(Model)
	if !out.cookieModal || !out.logModal || out.logForm.submitting || out.logForm.status != "Saved!" || cmd == nil {
		t.Fatal("cookie form intercepted the diary save response")
	}
}
