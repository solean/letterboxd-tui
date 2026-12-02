package ui

import (
	"net/http"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/solean/letterboxd-tui/internal/letterboxd"
)

func TestDiarySubmissionWaitsForResult(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	posts := 0
	client := newStubClient(func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodPost {
			t.Fatalf("unexpected %s request", req.Method)
		}
		posts++
		if posts == 1 {
			return newHTTPResponse(http.StatusBadRequest, "invalid date"), nil
		}
		return newHTTPResponse(http.StatusOK, `{"result":true}`), nil
	})
	m := NewModel("jane", client)
	m.activeTab = tabFilm
	m.film = letterboxd.Film{ViewingUID: "film:123", URL: letterboxd.BaseURL + "/film/inception/"}
	m = m.startLogModal()
	m.logForm.focusField(logFieldSubmit)

	next, submit := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if submit == nil || !next.(Model).logForm.submitting {
		t.Fatal("submit did not start a save")
	}
	for _, key := range []tea.KeyType{tea.KeyEnter, tea.KeyCtrlS, tea.KeyEsc, tea.KeyTab} {
		var cmd tea.Cmd
		next, cmd = next.Update(tea.KeyMsg{Type: key})
		out := next.(Model)
		if cmd != nil || !out.logModal || !out.logForm.submitting || out.logForm.focus != logFieldSubmit {
			t.Fatalf("%v interrupted the pending submission", key)
		}
	}
	next, _ = next.Update(submit())
	if posts != 1 || next.(Model).logForm.submitting || !next.(Model).logModal {
		t.Fatal("failed save should leave the form available for retry")
	}
	next, retry := next.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	if retry == nil {
		t.Fatal("retry was blocked")
	}
	next, _ = next.Update(retry())
	if posts != 2 || next.(Model).logForm.status != "Saved!" {
		t.Fatal("successful retry did not complete the save")
	}
	next, _ = next.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if next.(Model).logModal {
		t.Fatal("completed form did not close")
	}
}
