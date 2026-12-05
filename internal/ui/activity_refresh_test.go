package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/solean/letterboxd-tui/internal/letterboxd"
)

func TestActivityRefreshResetsSelection(t *testing.T) {
	for _, feed := range []tab{tabActivity, tabFollowing} {
		m := NewModel("reader", nil)
		m.activeTab = feed
		m.activity = make([]letterboxd.ActivityItem, 3)
		m.following = make([]letterboxd.ActivityItem, 3)
		m.actList.selected = 2
		m.followList.selected = 2
		m.viewport.YOffset = 2

		response := activityMsg{tab: feed, items: []letterboxd.ActivityItem{{ActorURL: "/new-actor/", FilmURL: "/film/new-film/"}}}
		refreshed, _ := m.Update(response)
		m = refreshed.(Model)
		if m.viewport.YOffset != 0 {
			t.Errorf("feed %v retained offset %d", feed, m.viewport.YOffset)
		}
		opened, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		m = opened.(Model)
		if cmd == nil {
			t.Fatalf("feed %v: Enter did not open the refreshed item", feed)
		}
		if feed == tabActivity && m.film.URL != letterboxd.BaseURL+"/film/new-film/" {
			t.Errorf("opened wrong film: %q", m.film.URL)
		}
		if feed == tabFollowing && m.modalUser != "new-actor" {
			t.Errorf("opened wrong profile: %q", m.modalUser)
		}
	}
}
