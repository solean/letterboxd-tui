package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/solean/letterboxd-tui/internal/letterboxd"
)

func typeAndEdit(m tea.Model) tea.Model {
	for _, r := range "quiet/" {
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyLeft})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'h'}})
	return m
}

func TestShortcutCharactersInSearch(t *testing.T) {
	m := NewModel("reader", nil)
	start, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	edited := typeAndEdit(start).(Model)
	if edited.activeTab != tabSearch || edited.searchInput.Value() != "quiet?/h" || !edited.searchFocusInput {
		t.Errorf("search editor has value %q, tab %v and focus %v", edited.searchInput.Value(), edited.activeTab, edited.searchFocusInput)
	}
	results, _ := edited.Update(tea.KeyMsg{Type: tea.KeyEsc})
	_, quit := results.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if quit == nil {
		t.Fatal("q should still quit outside the query editor")
	}
	if _, ok := quit().(tea.QuitMsg); !ok {
		t.Fatal("q did not quit from results")
	}
}

func TestShortcutCharactersInModalEditors(t *testing.T) {
	m := NewModel("reader", nil)
	m.film = letterboxd.Film{ViewingUID: "film:1"}
	m = m.startLogModal()
	m.logForm.focusField(logFieldReview)
	edited := typeAndEdit(m).(Model)
	if !edited.logModal || edited.logForm.review.Value() != "quiet?/h" {
		t.Errorf("review editor lost focus or text: %q", edited.logForm.review.Value())
	}
	next, _ := edited.Update(tea.KeyMsg{Type: tea.KeyTab})
	if next.(Model).logForm.focus != logFieldSpoilers {
		t.Fatal("Tab did not advance the form")
	}

	m = NewModel("reader", nil)
	m.promptCookieUpdate("")
	edited = typeAndEdit(m).(Model)
	if !edited.cookieModal || edited.cookieInput.Value() != "quiet?/h" {
		t.Errorf("cookie editor lost focus or text: %q", edited.cookieInput.Value())
	}
	closed, _ := edited.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if closed.(Model).cookieModal {
		t.Fatal("Esc did not close cookie editor")
	}
}

func TestShortcutCharactersInOnboarding(t *testing.T) {
	m := newOnboardingModel(OnboardingOptions{NeedUser: true, NeedCookie: true})
	user, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	result := typeAndEdit(user).(onboardingModel)
	if result.username.Value() != "quiet?/h" || result.result.Cancelled {
		t.Fatal("could not edit onboarding username")
	}
	cookie, _ := result.Update(tea.KeyMsg{Type: tea.KeyEnter})
	result = typeAndEdit(cookie).(onboardingModel)
	if result.cookie.Value() != "quiet?/h" || result.result.Cancelled || result.cookieHelp {
		t.Fatal("could not edit onboarding cookie")
	}
	help, _ := result.Update(tea.KeyMsg{Type: tea.KeyF1})
	if !help.(onboardingModel).cookieHelp {
		t.Fatal("F1 did not open cookie help")
	}
	back, _ := help.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if back.(onboardingModel).cookieHelp {
		t.Fatal("Esc did not close cookie help")
	}
}
