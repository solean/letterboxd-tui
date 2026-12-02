package ui

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/solean/letterboxd-tui/internal/letterboxd"
)

func TestSearchNavigationKeepsSelectionAndQueryVisible(t *testing.T) {
	m := NewModel("jane", nil)
	m.activeTab = tabSearch
	m.searchFocusInput = false
	for i := 1; i <= 30; i++ {
		m.searchResults = append(m.searchResults, letterboxd.SearchResult{Title: fmt.Sprintf("Result %02d", i)})
	}
	for _, msg := range []tea.Msg{
		tea.WindowSizeMsg{Width: 80, Height: 12},
		tea.KeyMsg{Type: tea.KeyCtrlF},
		tea.KeyMsg{Type: tea.KeyDown},
		tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'G'}},
		tea.WindowSizeMsg{Width: 80, Height: 9},
		tea.KeyMsg{Type: tea.KeyUp},
		tea.KeyMsg{Type: tea.KeyCtrlB},
	} {
		next, _ := m.Update(msg)
		m = next.(Model)
		view := stripANSI(m.View())
		selected := "> " + m.searchResults[m.searchList.selected].Title
		if !strings.Contains(view, selected) || !strings.Contains(view, "Query:") {
			t.Fatalf("after %v expected query and %q in view:\n%s", msg, selected, view)
		}
	}
}
