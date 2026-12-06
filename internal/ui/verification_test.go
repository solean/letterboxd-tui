package ui

import (
	"net/http"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/solean/letterboxd-tui/internal/letterboxd"
)

func TestBackgroundChallengeAllowsRetryOfAffectedRead(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	var reads []string
	client := newStubClient(func(req *http.Request) (*http.Response, error) {
		reads = append(reads, req.URL.Path)
		return newHTTPResponse(200, "<html></html>"), nil
	})
	m := NewModel("fixture", client)
	m.diary = []letterboxd.DiaryEntry{{Title: "First"}, {Title: "Second"}}
	m.diaryPage = 1
	m.diaryList.selected = 1
	m.diaryLoadingMore = true
	m.activeTab = tabWatchlist
	next, cmd := m.Update(diaryMsg{sort: m.diarySortParam(), page: 2, err: letterboxd.ErrBrowserVerification})
	m = next.(Model)
	if cmd != nil || m.cookieModal || m.activeTab != tabWatchlist || m.visibleVerification() != nil || m.diaryList.selected != 1 || len(m.diary) != 2 {
		t.Fatal("background challenge interrupted browsing or discarded existing diary rows")
	}
	m.activeTab = tabDiary
	if n := m.visibleVerification(); n == nil || n.url != letterboxd.BaseURL+"/fixture/diary/" || m.maybeLoadMoreCmd() != nil {
		t.Fatal("expected one notice for the blocked diary read")
	}
	for _, text := range []string{"Letterboxd blocked this TUI request", "Ctrl+O use website", "Ctrl+R retry read"} {
		if legend := m.visibleVerification().legend(120); !strings.Contains(legend, text) {
			t.Fatalf("notice does not contain %q: %s", text, legend)
		}
	}
	notice := m.visibleVerification()
	next, cmd = m.Update(verificationOpenMsg{notice: notice})
	m = next.(Model)
	if cmd != nil || m.visibleVerification() != notice {
		t.Fatal("opening the website should leave the blocked request available for retry")
	}
	next, retry := m.Update(tea.KeyMsg{Type: tea.KeyCtrlR})
	if retry == nil {
		t.Fatal("missing retry for a failed read")
	}
	if _, dup := next.Update(tea.KeyMsg{Type: tea.KeyCtrlR}); dup != nil {
		t.Fatal("repeated retry started a second read")
	}
	next, _ = next.Update(retry())
	m = next.(Model)
	if len(reads) != 1 || !strings.Contains(reads[0], "/page/2/") || m.visibleVerification() != nil || m.diaryList.selected != 1 {
		t.Fatalf("after retry: paths %v, selection %d, notice %v", reads, m.diaryList.selected, m.visibleVerification())
	}
}

func TestChallengePreservesDiaryDraftAndNeverOffersWriteRetry(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	m := NewModel("fixture", letterboxd.NewClient(nil, "fixture"))
	m.activeTab = tabFilm
	m.film = letterboxd.Film{URL: "https://example.org/someone/film/fixture/?token=private#fragment", ViewingUID: "film:1"}
	m = m.startLogModal()
	m.logForm.review.SetValue("In-progress review")
	m.logForm.focusField(logFieldReview)
	m.logForm.submitting = true
	next, cmd := m.Update(logResultMsg{err: letterboxd.ErrBrowserVerification})
	m = next.(Model)
	n := m.visibleVerification()
	if cmd != nil || m.cookieModal || !m.logModal || m.logForm.submitting || n == nil || n.retry != nil || n.url != letterboxd.BaseURL+"/film/fixture/" {
		t.Fatalf("expected an unconfirmed diary write on the canonical film page, got %v", n)
	}
	legend := n.legend(120)
	if !strings.Contains(legend, "Write unconfirmed") || strings.Contains(legend, "Ctrl+R") {
		t.Fatalf("wrong write actions: %s", legend)
	}
	next, cmd = m.Update(tea.KeyMsg{Type: tea.KeyCtrlR})
	if cmd != nil {
		t.Fatal("write was replayed")
	}
	next, cmd = next.Update(tea.KeyMsg{Type: tea.KeyCtrlX})
	m = next.(Model)
	if cmd != nil || m.visibleVerification() != nil || !m.logModal || m.logForm.focus != logFieldReview || m.logForm.review.Value() != "In-progress review" {
		t.Fatal("dismiss changed the draft")
	}
}

func TestProfileCookieReplacementIsExplicitAndStartsEmpty(t *testing.T) {
	m := NewModel("fixture", letterboxd.NewClient(nil, "existing-cookie"))
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'C'}})
	m = next.(Model)
	if !m.cookieModal || !m.cookieInput.Focused() || m.cookieInput.Value() != "" {
		t.Fatal("expected a focused empty replacement field")
	}
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = next.(Model)
	if m.cookieModal || m.client.Cookie != "existing-cookie" || m.activeTab != tabProfile {
		t.Fatal("cancel changed the current account")
	}
}
