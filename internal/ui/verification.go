package ui

import (
	"errors"
	"net/url"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/solean/letterboxd-tui/internal/letterboxd"
	"github.com/solean/letterboxd-tui/internal/logging"
)

// Normal tabs each own one notice. Film subrequests and overlays can fail independently.
const (
	verifyModalProfile tab = tabActivity + 1 + iota
	verifyPopular
	verifyFriends
	verifyWatchlistWrite
	verifyDiaryWrite
	verificationSlots
)

type verificationOpenMsg struct {
	notice *verificationNotice
	err    error
}

type verificationNotice struct {
	openFailed bool
	url        string
	retry      func(*Model) tea.Cmd
	requestID  uint64
	dismissed  bool
	retrying   bool
}

func (m *Model) verificationResult(slot tab, err error, pageURL string, retry func(*Model) tea.Cmd) bool {
	if !errors.Is(err, letterboxd.ErrBrowserVerification) {
		if m.verification[slot] != nil {
			m.verification[slot] = nil
			m.resizeViewport()
			m.refreshModalViewport()
		}
		return false
	}
	logging.LogError("browser verification", err)
	n := &verificationNotice{url: pageURL, retry: retry}
	switch slot {
	case tabFilm, verifyPopular, verifyFriends, verifyWatchlistWrite, verifyDiaryWrite:
		n.requestID = m.filmRequestID
		n.url = filmVerificationURL(pageURL)
	case tabSearch:
		n.requestID = m.searchRequestID
	}
	m.verification[slot] = n
	m.resizeViewport()
	m.refreshModalViewport()
	return true
}

func (m Model) visibleVerification() *verificationNotice {
	if m.cookieModal {
		return nil
	}
	if m.logModal {
		return m.visibleNotice(verifyDiaryWrite)
	}
	if m.profileModal {
		return m.visibleNotice(verifyModalProfile)
	}
	if m.activeTab == tabFilm {
		for _, slot := range []tab{verifyWatchlistWrite, tabFilm, verifyPopular, verifyFriends} {
			if n := m.visibleNotice(slot); n != nil {
				return n
			}
		}
		return nil
	}
	return m.visibleNotice(m.activeTab)
}

func (m Model) visibleNotice(slot tab) *verificationNotice {
	n := m.verification[slot]
	if n == nil || n.dismissed {
		return nil
	}
	switch slot {
	case tabFilm, verifyPopular, verifyFriends, verifyWatchlistWrite, verifyDiaryWrite:
		if n.requestID != m.filmRequestID {
			return nil
		}
	case tabSearch:
		if n.requestID != m.searchRequestID {
			return nil
		}
	case verifyModalProfile:
		if n.url != letterboxd.ProfileURL(m.modalUser) {
			return nil
		}
	case tabProfile:
		if n.url != letterboxd.ProfileURL(m.profileUser) {
			return nil
		}
	}
	return n
}

func (m *Model) verificationKey(msg tea.KeyMsg) (tea.Cmd, bool) {
	n := m.visibleVerification()
	if n == nil {
		return nil, false
	}
	switch msg.Type {
	case tea.KeyCtrlO:
		pageURL := n.url
		return func() tea.Msg {
			result := openBrowserCmd(pageURL)().(openMsg)
			return verificationOpenMsg{notice: n, err: result.err}
		}, true
	case tea.KeyCtrlX:
		n.dismissed = true
		m.resizeViewport()
		m.refreshModalViewport()
		return nil, true
	case tea.KeyCtrlR:
		if n.retry == nil || n.retrying {
			return nil, true
		}
		n.retrying = true
		return n.retry(m), true
	}
	return nil, false
}

func (n verificationNotice) legend(width int) string {
	label := "Letterboxd blocked this TUI request"
	if n.retry == nil {
		label = "Letterboxd blocked this TUI request · Write unconfirmed"
	}
	if n.openFailed {
		label += " · Couldn’t open browser"
	}
	parts := []string{label, "Ctrl+O use website"}
	if n.retry != nil {
		if n.retrying {
			parts = append(parts, "Retrying…")
		} else {
			parts = append(parts, "Ctrl+R retry read")
		}
	}
	parts = append(parts, "Ctrl+X dismiss")
	return wrapText(strings.Join(parts, " · "), width)
}

func searchBrowserURL(query string) string {
	return letterboxd.BaseURL + "/search/films/" + url.PathEscape(query) + "/"
}

// Some film links point to member activity or include tracking parameters.
// Hand off a public film page and leave request-specific details in the TUI.
func filmVerificationURL(rawURL string) string {
	page, err := url.Parse(rawURL)
	if err == nil {
		if canonical := letterboxd.NormalizeFilmURL(page.EscapedPath()); canonical != "" {
			return canonical
		}
	}
	return letterboxd.BaseURL + "/"
}
