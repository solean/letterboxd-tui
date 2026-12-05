package ui

import (
	"errors"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/solean/letterboxd-tui/internal/letterboxd"
	"github.com/solean/letterboxd-tui/internal/logging"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if ws, ok := msg.(tea.WindowSizeMsg); ok {
		m.width = ws.Width
		m.height = ws.Height
		m.resizeViewport()
		if m.logModal {
			m.logForm.setSize(m.width)
		}
		m.searchInput.Width = max(10, m.width-4)
		m.cookieInput.Width = max(20, min(56, m.width-12))
		m.refreshModalViewport()
		cmd := m.maybeFillCmd()
		if m.activeTab == tabFilm {
			cmd = tea.Batch(cmd, m.maybeLoadMoreReviewsCmd())
		}
		return m, cmd
	}

	switch sm := msg.(type) {
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.logSpinner, cmd = m.logSpinner.Update(sm)
		if m.logModal {
			return m, cmd
		}
		return m, nil
	}

	if rm, ok := msg.(reviewsMsg); ok {
		if m.activeTab != tabFilm || rm.requestID != m.filmRequestID {
			return m, nil
		}
		switch rm.kind {
		case "popular":
			if rm.page <= 1 {
				m.popReviews = rm.reviews
				m.popReviewsErr = m.logAndSanitize("reviews popular", rm.err)
				m.popReviewsPage = max(1, rm.page)
				m.popReviewsDone = rm.err == nil && len(rm.reviews) == 0
				m.popReviewsLoadingMore = false
				m.popReviewsMoreErr = nil
			} else {
				m.popReviewsLoadingMore = false
				if rm.err != nil {
					m.popReviewsMoreErr = m.logAndSanitize("reviews popular more", rm.err)
					m.refreshModalViewport()
					return m, nil
				}
				m.popReviewsMoreErr = nil
				var added int
				m.popReviews, added = appendReviews(m.popReviews, rm.reviews)
				if added == 0 {
					m.popReviewsDone = true
				} else {
					m.popReviewsPage = rm.page
				}
			}
		case "friends":
			if rm.page <= 1 {
				m.friendReviews = rm.reviews
				m.friendReviewsErr = m.logAndSanitize("reviews friends", rm.err)
				m.friendReviewsPage = max(1, rm.page)
				m.friendReviewsDone = rm.err == nil && len(rm.reviews) == 0
				m.friendReviewsLoadingMore = false
				m.friendReviewsMoreErr = nil
			} else {
				m.friendReviewsLoadingMore = false
				if rm.err != nil {
					m.friendReviewsMoreErr = m.logAndSanitize("reviews friends more", rm.err)
					m.refreshModalViewport()
					return m, nil
				}
				m.friendReviewsMoreErr = nil
				var added int
				m.friendReviews, added = appendReviews(m.friendReviews, rm.reviews)
				if added == 0 {
					m.friendReviewsDone = true
				} else {
					m.friendReviewsPage = rm.page
				}
			}
		default:
			return m, nil
		}
		m.refreshModalViewport()
		return m, m.maybeLoadMoreReviewsCmd()
	}

	switch ev := msg.(type) {
	case cookieSavedMsg:
		return m.updateCookieModal(ev)
	case logResultMsg:
		if m.logModal {
			return m.updateLogModal(ev)
		}
	case tea.KeyMsg:
		if m.cookieModal {
			return m.updateCookieModal(ev)
		}
		if m.logModal {
			return m.updateLogModal(ev)
		}
		if cmd, handled := m.handleSearchKey(ev); handled {
			return m, cmd
		}
		switch {
		case key.Matches(ev, m.keys.QuitAll):
			return m, tea.Quit
		case key.Matches(ev, m.keys.Help):
			m.help.ShowAll = !m.help.ShowAll
			m.resizeViewport()
			return m, nil
		case m.handleJumpKeys(ev):
			return m, nil
		case m.modalOpen() && key.Matches(ev, m.keys.ModalBack):
			if m.activeTab == tabFilm {
				m.activeTab = m.filmReturn
				m.resetTabPosition()
				if m.filmReturnProfileModal {
					m.profileModal = true
					m.modalVP.YOffset = m.modalReturnYOffset
					m.filmReturnProfileModal = false
					m.refreshModalViewport()
					m.resizeViewport()
				}
			} else if m.profileModal {
				m.profileModal = false
				m.resizeViewport()
			}
			return m, nil
		case key.Matches(ev, m.keys.SearchTab):
			if m.profileModal {
				m.profileModal = false
				m.resizeViewport()
			}
			if m.activeTab != tabSearch {
				m.activeTab = tabSearch
				m.resetTabPosition()
				return m, nil
			}
			m.searchFocusInput = true
			m.searchInput.Focus()
			m.resizeViewport()
			return m, nil
		case key.Matches(ev, m.keys.Quit):
			return m, tea.Quit
		case key.Matches(ev, m.keys.NextTab):
			if m.activeTab == tabFilm {
				m.activeTab = m.filmReturn
			} else {
				m.activeTab = nextTab(m, m.activeTab)
			}
			m.resetTabPosition()
			return m, m.maybeFillCmd()
		case key.Matches(ev, m.keys.PrevTab):
			if m.activeTab == tabFilm {
				m.activeTab = m.filmReturn
			} else {
				m.activeTab = prevTab(m, m.activeTab)
			}
			m.resetTabPosition()
			return m, m.maybeFillCmd()
		case key.Matches(ev, m.keys.Down):
			if m.profileModal {
				if m.modalProfileSelectableCount() == 0 {
					m.modalVP.LineDown(1)
				} else {
					m.moveModalProfileSelection(1)
					m.syncModalViewportToSelection()
					m.refreshModalViewport()
				}
			} else if m.modalOpen() {
				m.modalVP.LineDown(1)
				if m.activeTab == tabFilm {
					return m, m.maybeLoadMoreReviewsCmd()
				}
			} else if m.activeTab == tabProfile {
				if m.profileSelectableCount() == 0 {
					m.viewport.LineDown(1)
				} else {
					m.moveSelection(1)
					m.syncViewportToSelection()
				}
			} else {
				m.moveSelection(1)
				m.syncViewportToSelection()
				return m, m.maybeLoadMoreCmd()
			}
		case key.Matches(ev, m.keys.Up):
			if m.profileModal {
				if m.modalProfileSelectableCount() == 0 {
					m.modalVP.LineUp(1)
				} else {
					m.moveModalProfileSelection(-1)
					m.syncModalViewportToSelection()
					m.refreshModalViewport()
				}
			} else if m.modalOpen() {
				m.modalVP.LineUp(1)
			} else if m.activeTab == tabProfile {
				if m.profileSelectableCount() == 0 {
					m.viewport.LineUp(1)
				} else {
					m.moveSelection(-1)
					m.syncViewportToSelection()
				}
			} else {
				m.moveSelection(-1)
				m.syncViewportToSelection()
				return m, m.maybeLoadMoreCmd()
			}
		case key.Matches(ev, m.keys.PageDown):
			if m.profileModal {
				if m.modalProfileSelectableCount() == 0 {
					m.modalVP.ViewDown()
				} else {
					m.pageModalProfileSelection(1)
					m.syncModalViewportToSelection()
					m.refreshModalViewport()
				}
			} else if m.modalOpen() {
				m.modalVP.ViewDown()
				if m.activeTab == tabFilm {
					return m, m.maybeLoadMoreReviewsCmd()
				}
			} else if m.activeTab == tabProfile {
				if m.profileSelectableCount() == 0 {
					m.viewport.ViewDown()
				} else {
					m.pageSelection(1)
					m.syncViewportToSelection()
				}
			} else {
				m.pageSelection(1)
				m.syncViewportToSelection()
				return m, m.maybeLoadMoreCmd()
			}
		case key.Matches(ev, m.keys.PageUp):
			if m.profileModal {
				if m.modalProfileSelectableCount() == 0 {
					m.modalVP.ViewUp()
				} else {
					m.pageModalProfileSelection(-1)
					m.syncModalViewportToSelection()
					m.refreshModalViewport()
				}
			} else if m.modalOpen() {
				m.modalVP.ViewUp()
			} else if m.activeTab == tabProfile {
				if m.profileSelectableCount() == 0 {
					m.viewport.ViewUp()
				} else {
					m.pageSelection(-1)
					m.syncViewportToSelection()
				}
			} else {
				m.pageSelection(-1)
				m.syncViewportToSelection()
				return m, m.maybeLoadMoreCmd()
			}
		case key.Matches(ev, m.keys.Refresh):
			m.loading = true
			m.resetPagination()
			cmds := []tea.Cmd{
				fetchProfileCmd(m.client, m.profileUser),
				fetchDiaryCmd(m.client, m.username, 1, m.diarySortParam()),
				fetchWatchlistCmd(m.client, m.username, 1, m.watchlistSortParam()),
				fetchActivityCmd(m.client, m.username, tabActivity, ""),
			}
			if m.hasCookie() {
				cmds = append(cmds, fetchActivityCmd(m.client, m.username, tabFollowing, ""))
			}
			return m, tea.Batch(cmds...)
		case key.Matches(ev, m.keys.Sort):
			switch m.activeTab {
			case tabDiary:
				m.diarySort = m.diarySort.next()
				m.resetDiaryList()
				return m, fetchDiaryCmd(m.client, m.username, 1, m.diarySortParam())
			case tabWatchlist:
				m.watchlistSort = m.watchlistSort.next()
				m.resetWatchlist()
				return m, fetchWatchlistCmd(m.client, m.username, 1, m.watchlistSortParam())
			}
		case key.Matches(ev, m.keys.Select):
			if m.profileModal {
				m = m.openSelectedModalFilm()
				if m.activeTab == tabFilm {
					return m, fetchFilmCmd(m.client, m.filmRequestID, m.film.URL, m.username)
				}
				return m, nil
			}
			if m.activeTab == tabFollowing {
				m = m.openSelectedProfile()
				return m, fetchProfileModalCmd(m.client, m.modalUser)
			} else if m.activeTab == tabProfile || m.activeTab == tabDiary || m.activeTab == tabWatchlist || m.activeTab == tabActivity {
				m = m.openSelectedFilm()
				if m.activeTab == tabFilm {
					return m, fetchFilmCmd(m.client, m.filmRequestID, m.film.URL, m.username)
				}
			}
		case key.Matches(ev, m.keys.Back):
			if m.profileModal {
				m.profileModal = false
			} else if m.activeTab == tabProfile {
				m = m.goBackProfile()
				if m.activeTab == tabProfile {
					return m, fetchProfileCmd(m.client, m.profileUser)
				}
			}
		case key.Matches(ev, m.keys.Log):
			if m.activeTab == tabFilm && m.hasCookie() {
				m = m.startLogModal()
				return m, m.logSpinner.Tick
			}
		case key.Matches(ev, m.keys.WatchlistAdd):
			if m.activeTab == tabFilm && m.hasCookie() {
				if m.watchlistPending {
					return m, nil
				}
				if inWatchlist, ok := m.watchlistState(); ok && inWatchlist {
					return m, nil
				}
				req, err := m.buildWatchlistRequest()
				if err != nil {
					logging.LogError("watchlist request add", err)
					m.watchlistStatus = "Error: " + err.Error()
					return m, nil
				}
				m.watchlistPending = true
				m.watchlistRequestID++
				m.watchlistStatus = "Adding to watchlist..."
				return m, setWatchlistCmd(m.client, m.watchlistRequestID, req, true)
			}
		case key.Matches(ev, m.keys.WatchlistRemove):
			if m.activeTab == tabFilm && m.hasCookie() {
				if m.watchlistPending {
					return m, nil
				}
				inWatchlist, ok := m.watchlistState()
				if ok && !inWatchlist {
					return m, nil
				}
				req, err := m.buildWatchlistRequest()
				if err != nil {
					logging.LogError("watchlist request remove", err)
					m.watchlistStatus = "Error: " + err.Error()
					return m, nil
				}
				m.watchlistPending = true
				m.watchlistRequestID++
				m.watchlistStatus = "Removing from watchlist..."
				return m, setWatchlistCmd(m.client, m.watchlistRequestID, req, false)
			}
		case key.Matches(ev, m.keys.Open):
			if m.profileModal {
				return m, openBrowserCmd(letterboxd.ProfileURL(m.modalUser))
			} else if m.activeTab == tabProfile {
				return m, openBrowserCmd(letterboxd.ProfileURL(m.profileUser))
			} else if m.activeTab == tabFilm {
				return m, openBrowserCmd(m.film.URL)
			}
		case key.Matches(ev, m.keys.Cancel):
			if m.activeTab == tabFilm {
				m.activeTab = m.filmReturn
				m.resetTabPosition()
				if m.filmReturnProfileModal {
					m.profileModal = true
					m.modalVP.YOffset = m.modalReturnYOffset
					m.filmReturnProfileModal = false
					m.refreshModalViewport()
					m.resizeViewport()
				}
			} else if m.profileModal {
				m.profileModal = false
				m.resizeViewport()
			}
		}
	case profileMsg:
		if ev.modal {
			m.modalProfile = ev.profile
			m.modalProfileErr = m.logAndSanitize("profile modal fetch", ev.err)
			m.modalLoading = false
			m.modalProfileList.selected = 0
			m.modalVP.YOffset = 0
			m.refreshModalViewport()
		} else {
			m.profile = ev.profile
			m.profileErr = m.logAndSanitize("profile fetch", ev.err)
			m.loading = false
			m.profileList.selected = 0
		}
	case diaryMsg:
		if ev.sort != m.diarySortParam() {
			return m, nil
		}
		if ev.page <= 1 {
			m.diary = ev.items
			m.diaryErr = m.logAndSanitize("diary fetch", ev.err)
			m.diaryPage = max(1, ev.page)
			m.diaryDone = ev.err == nil && len(ev.items) == 0
			m.diaryLoadingMore = false
			m.diaryMoreErr = nil
			m.loading = false
			m.diaryList.selected = 0
			if m.activeTab == tabDiary {
				m.viewport.YOffset = 0
			}
		} else {
			m.diaryLoadingMore = false
			if ev.err != nil {
				m.diaryMoreErr = m.logAndSanitize("diary fetch more", ev.err)
				return m, nil
			}
			m.diaryMoreErr = nil
			var added int
			m.diary, added = appendDiaryEntries(m.diary, ev.items)
			if added == 0 {
				m.diaryDone = true
			} else {
				m.diaryPage = ev.page
			}
		}
		return m, m.maybeFillCmd()
	case watchlistMsg:
		if ev.sort != m.watchlistSortParam() {
			return m, nil
		}
		if ev.page <= 1 {
			m.watchlist = ev.items
			m.watchErr = m.logAndSanitize("watchlist fetch", ev.err)
			m.watchlistLoaded = true
			m.watchPage = max(1, ev.page)
			m.watchlistComplete = ev.err == nil && len(ev.items) == 0
			m.watchDone = m.watchlistComplete
			m.watchLoadingMore = false
			m.watchMoreErr = nil
			m.loading = false
			m.watchList.selected = 0
			if m.activeTab == tabWatchlist {
				m.viewport.YOffset = 0
			}
		} else {
			m.watchLoadingMore = false
			if ev.err != nil {
				m.watchMoreErr = m.logAndSanitize("watchlist fetch more", ev.err)
				return m, nil
			}
			m.watchMoreErr = nil
			var added int
			m.watchlist, added = appendWatchlistItems(m.watchlist, ev.items)
			if added == 0 {
				m.watchlistComplete = len(ev.items) == 0
				m.watchDone = true
			} else {
				m.watchPage = ev.page
			}
		}
		return m, m.maybeFillCmd()
	case filmMsg:
		if m.activeTab != tabFilm || ev.requestID != m.filmRequestID {
			return m, nil
		}
		m.film = ev.film
		m.filmErr = m.logAndSanitize("film fetch", ev.err)
		m.loading = false
		m.refreshModalViewport()
		if ev.film.Slug != "" {
			cmds := []tea.Cmd{fetchReviewsCmd(m.client, m.filmRequestID, ev.film.Slug, m.username, "popular", 1)}
			if m.hasCookie() {
				cmds = append(cmds, fetchReviewsCmd(m.client, m.filmRequestID, ev.film.Slug, m.username, "friends", 1))
			}
			return m, tea.Batch(cmds...)
		}
	case searchMsg:
		if m.activeTab != tabSearch || ev.requestID != m.searchRequestID {
			return m, nil
		}
		m.searchResults = ev.results
		m.searchErr = m.logAndSanitize("search", ev.err)
		m.searchLoading = false
		m.searchList.selected = 0
		m.syncViewportToSelection()
	case activityMsg:
		if ev.after == "" {
			if ev.tab == tabActivity {
				m.activity = ev.items
				m.actList.selected = 0
				m.activityErr = m.logAndSanitize("activity fetch", ev.err)
				m.activityDone = ev.err == nil && len(ev.items) == 0
				m.activityLoadingMore = false
				m.activityMoreErr = nil
			} else {
				m.following = ev.items
				m.followList.selected = 0
				m.followErr = m.logAndSanitize("following activity fetch", ev.err)
				m.followDone = ev.err == nil && len(ev.items) == 0
				m.followLoadingMore = false
				m.followMoreErr = nil
			}
			if m.activeTab == ev.tab {
				m.viewport.YOffset = 0
			}
			m.loading = false
			return m, m.maybeFillCmd()
		}
		if ev.tab == tabActivity {
			m.activityLoadingMore = false
			if ev.err != nil {
				m.activityMoreErr = m.logAndSanitize("activity fetch more", ev.err)
				return m, nil
			}
			m.activityMoreErr = nil
			var added int
			m.activity, added = appendActivityItems(m.activity, ev.items)
			if added == 0 {
				m.activityDone = true
			}
		} else {
			m.followLoadingMore = false
			if ev.err != nil {
				m.followMoreErr = m.logAndSanitize("following activity fetch more", ev.err)
				return m, nil
			}
			m.followMoreErr = nil
			var added int
			m.following, added = appendActivityItems(m.following, ev.items)
			if added == 0 {
				m.followDone = true
			}
		}
		return m, m.maybeFillCmd()
	case errMsg:
		m.diaryErr = m.logAndSanitize("activity tab", ev.err)
		m.loading = false
	case openMsg:
		if ev.err != nil {
			logging.LogError("open browser", ev.err)
			m.profileErr = ev.err
		}
	case watchlistResultMsg:
		if m.activeTab != tabFilm || !m.watchlistPending || ev.requestID != m.watchlistRequestID {
			if ev.err != nil {
				logging.LogError("watchlist update", ev.err)
				return m, nil
			}
			// The write still changed the account's watchlist after the user left the film.
			return m, fetchWatchlistCmd(m.client, m.username, 1, m.watchlistSortParam())
		}
		m.watchlistPending = false
		if ev.err != nil {
			err := m.logAndSanitize("watchlist update", ev.err)
			m.watchlistStatus = "Error: " + err.Error()
			return m, nil
		}
		m.film.InWatchlist = ev.inWatchlist
		m.film.WatchlistOK = true
		if ev.inWatchlist {
			m.watchlistStatus = "Added to watchlist."
		} else {
			m.watchlistStatus = "Removed from watchlist."
		}
		m.refreshModalViewport()
		m.loading = true
		m.filmRequestID++
		return m, tea.Batch(
			fetchFilmCmd(m.client, m.filmRequestID, m.film.URL, m.username),
			fetchWatchlistCmd(m.client, m.username, 1, m.watchlistSortParam()),
		)
	default:
		// Forward widget messages such as clipboard and cursor events to the active form.
		if m.cookieModal {
			return m.updateCookieModal(msg)
		}
		if m.logModal {
			return m.updateLogModal(msg)
		}
	}
	return m, nil
}

func (m *Model) refreshModalViewport() {
	if m.logModal {
		return
	}
	if m.cookieModal {
		return
	}
	if !m.profileModal && m.activeTab != tabFilm {
		return
	}
	theme := newTheme()
	width, height := modalDimensions(m.width, m.height)
	innerWidth := width - 4
	innerHeight := height - 2
	legend := renderHelp(*m, theme, innerWidth)
	bodyHeight := max(1, innerHeight-lipgloss.Height(legend)-1)

	m.modalVP.Width = innerWidth
	m.modalVP.Height = bodyHeight

	if m.profileModal {
		selected := m.modalProfileSelectedIndex()
		content := renderProfileContent(m.modalProfile, m.modalProfileErr, m.modalLoading, m.modalUser, nil, selected, innerWidth, theme)
		m.modalVP.SetContent(content)
		return
	}
	content := renderFilm(*m, theme)
	m.modalVP.SetContent(content)
}

func (m *Model) logAndSanitize(context string, err error) error {
	if err != nil {
		logging.LogError(context, err)
	}
	return m.sanitizeCloudflare(err)
}

func (m *Model) handleSearchKey(msg tea.KeyMsg) (tea.Cmd, bool) {
	if m.activeTab != tabSearch {
		return nil, false
	}
	if m.searchFocusInput && editorOwnsKey(msg) {
		var cmd tea.Cmd
		m.searchInput, cmd = m.searchInput.Update(msg)
		return cmd, true
	}
	switch {
	case key.Matches(msg, m.keys.QuitAll, m.keys.Quit, m.keys.Help, m.keys.NextTab, m.keys.PrevTab):
		return nil, false
	case key.Matches(msg, m.keys.Select):
		if m.searchFocusInput {
			query := strings.TrimSpace(m.searchInput.Value())
			if query == "" {
				return nil, true
			}
			m.searchLoading = true
			m.searchRequestID++
			m.searchErr = nil
			m.searchResults = nil
			m.searchFocusInput = false
			m.searchInput.Blur()
			m.resizeViewport()
			return fetchSearchCmd(m.client, m.searchRequestID, query), true
		}
		updated := m.openSelectedFilm()
		*m = updated
		if m.activeTab == tabFilm {
			return fetchFilmCmd(m.client, m.filmRequestID, m.film.URL, m.username), true
		}
		return nil, true
	case key.Matches(msg, m.keys.SearchTab):
		m.searchFocusInput = true
		m.searchInput.Focus()
		m.resizeViewport()
		return nil, true
	case key.Matches(msg, m.keys.Cancel):
		m.searchFocusInput = false
		m.searchInput.Blur()
		m.resizeViewport()
		return nil, true
	case key.Matches(msg, m.keys.Down):
		if m.searchFocusInput {
			break
		}
		m.moveSelection(1)
		m.syncViewportToSelection()
		return nil, true
	case key.Matches(msg, m.keys.Up):
		if m.searchFocusInput {
			break
		}
		m.moveSelection(-1)
		m.syncViewportToSelection()
		return nil, true
	case key.Matches(msg, m.keys.PageDown):
		if m.searchFocusInput {
			break
		}
		m.pageSelection(1)
		m.syncViewportToSelection()
		return nil, true
	case key.Matches(msg, m.keys.PageUp):
		if m.searchFocusInput {
			break
		}
		m.pageSelection(-1)
		m.syncViewportToSelection()
		return nil, true
	}

	if m.searchFocusInput {
		var cmd tea.Cmd
		m.searchInput, cmd = m.searchInput.Update(msg)
		return cmd, true
	}
	return nil, false
}

func (m *Model) handleJumpKeys(msg tea.KeyMsg) bool {
	if key.Matches(msg, m.keys.JumpBottom) {
		m.pendingG = false
		m.jumpToBottom()
		return true
	}

	if msg.String() != "g" {
		m.pendingG = false
		return false
	}

	now := time.Now()
	if m.pendingG && now.Sub(m.pendingGAt) <= 600*time.Millisecond {
		m.pendingG = false
		m.jumpToTop()
		return true
	}

	m.pendingG = true
	m.pendingGAt = now
	return true
}

// Printable characters and horizontal cursor movement belong to focused editors.
func editorOwnsKey(msg tea.KeyMsg) bool {
	switch msg.Type {
	case tea.KeyRunes, tea.KeySpace, tea.KeyLeft, tea.KeyRight:
		return true
	}
	return false
}

func (m Model) updateLogModal(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch typed := msg.(type) {
	case tea.KeyMsg:
		if m.logForm.submitting {
			if key.Matches(typed, m.keys.QuitAll) {
				return m, tea.Quit
			}
			return m, nil
		}
		switch {
		case m.logForm.editingText() && editorOwnsKey(typed):
			break // Forward the key to the focused field below.
		case key.Matches(typed, m.keys.QuitAll):
			return m, tea.Quit
		case key.Matches(typed, m.keys.Help):
			m.help.ShowAll = !m.help.ShowAll
			m.resizeViewport()
			return m, nil
		case key.Matches(typed, m.keys.Cancel, m.keys.ModalBack):
			m.logModal = false
			m.logForm.submitting = false
			m.refreshModalViewport()
			m.resizeViewport()
			return m, nil
		case key.Matches(typed, m.keys.NextTab):
			m.logForm.focusField(m.logForm.focus + 1)
			return m, nil
		case key.Matches(typed, m.keys.PrevTab):
			m.logForm.focusField(m.logForm.focus - 1)
			return m, nil
		case key.Matches(typed, m.keys.Select, m.keys.Submit):
			if m.logForm.focus == logFieldSubmit {
				if m.film.ViewingUID == "" {
					logging.LogError("log entry", errors.New("missing film id"))
					m.logForm.status = "Missing film id; cannot log."
					return m, nil
				}
				req := m.buildDiaryRequest()
				m.logForm.submitting = true
				return m, saveDiaryEntryCmd(m.client, req)
			}
			switch m.logForm.focus {
			case logFieldRewatch:
				m.logForm.rewatch = !m.logForm.rewatch
				return m, nil
			case logFieldSpoilers:
				m.logForm.spoilers = !m.logForm.spoilers
				return m, nil
			case logFieldLiked:
				m.logForm.liked = !m.logForm.liked
				return m, nil
			case logFieldPrivacy:
				m.logForm.privacyIndex = (m.logForm.privacyIndex + 1) % len(privacyOptions)
				return m, nil
			case logFieldDraft:
				m.logForm.draft = !m.logForm.draft
				return m, nil
			}
		case key.Matches(typed, m.keys.Toggle):
			switch m.logForm.focus {
			case logFieldRewatch:
				m.logForm.rewatch = !m.logForm.rewatch
				return m, nil
			case logFieldSpoilers:
				m.logForm.spoilers = !m.logForm.spoilers
				return m, nil
			case logFieldLiked:
				m.logForm.liked = !m.logForm.liked
				return m, nil
			case logFieldPrivacy:
				m.logForm.privacyIndex = (m.logForm.privacyIndex + 1) % len(privacyOptions)
				return m, nil
			case logFieldDraft:
				m.logForm.draft = !m.logForm.draft
				return m, nil
			}
		}
	case logResultMsg:
		m.logForm.submitting = false
		if typed.err != nil {
			err := m.logAndSanitize("save diary entry", typed.err)
			m.logForm.status = "Error: " + err.Error()
			return m, nil
		}
		m.logForm.status = "Saved!"
		m.loading = true
		m.filmRequestID++
		return m, fetchFilmCmd(m.client, m.filmRequestID, m.film.URL, m.username)
	default:
		if m.logForm.submitting {
			var cmd tea.Cmd
			m.logSpinner, cmd = m.logSpinner.Update(msg)
			return m, cmd
		}
	}

	switch m.logForm.focus {
	case logFieldRating:
		m.logForm.rating, _ = m.logForm.rating.Update(msg)
	case logFieldDate:
		m.logForm.date, _ = m.logForm.date.Update(msg)
	case logFieldTags:
		m.logForm.tags, _ = m.logForm.tags.Update(msg)
	case logFieldReview:
		m.logForm.review, _ = m.logForm.review.Update(msg)
	}
	return m, nil
}

func (m Model) updateCookieModal(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch typed := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(typed, m.keys.QuitAll):
			return m, tea.Quit
		case key.Matches(typed, m.keys.Cancel):
			if m.cookieSaving {
				return m, nil
			}
			m.cookieModal = false
			m.cookieStatus = ""
			m.refreshModalViewport()
			m.resizeViewport()
			return m, nil
		case key.Matches(typed, m.keys.Select, m.keys.Submit):
			if m.cookieSaving {
				return m, nil
			}
			value := strings.TrimSpace(m.cookieInput.Value())
			if value == "" {
				m.cookieStatus = "Error: Cookie cannot be empty."
				return m, nil
			}
			if !cookieHasCSRF(value) {
				m.cookieStatus = "Error: Cookie missing com.xk72.webparts.csrf."
				return m, nil
			}
			if !cookieHasClearance(value) {
				m.cookieStatus = "Error: Cookie missing cf_clearance."
				return m, nil
			}
			m.cookiePending = value
			m.cookieSaving = true
			m.cookieStatus = "Saving cookie..."
			return m, saveCookieCmd(value)
		}
	case cookieSavedMsg:
		m.cookieSaving = false
		if typed.err != nil {
			logging.LogError("cookie save", typed.err)
			m.cookieStatus = "Error: " + typed.err.Error()
			return m, nil
		}
		if m.client != nil {
			m.client = m.client.WithCookie(m.cookiePending)
		}
		m.cookiePending = ""
		m.cookieModal = false
		m.cookieStatus = ""
		m.refreshModalViewport()
		m.loading = true
		m.resetPagination()
		cmds := []tea.Cmd{
			fetchProfileCmd(m.client, m.profileUser),
			fetchDiaryCmd(m.client, m.username, 1, m.diarySortParam()),
			fetchWatchlistCmd(m.client, m.username, 1, m.watchlistSortParam()),
			fetchActivityCmd(m.client, m.username, tabActivity, ""),
		}
		if m.hasCookie() {
			cmds = append(cmds, fetchActivityCmd(m.client, m.username, tabFollowing, ""))
		}
		return m, tea.Batch(cmds...)
	}

	if m.cookieSaving {
		return m, nil
	}
	var cmd tea.Cmd
	m.cookieInput, cmd = m.cookieInput.Update(msg)
	return m, cmd
}

func appendDiaryEntries(existing, incoming []letterboxd.DiaryEntry) ([]letterboxd.DiaryEntry, int) {
	seen := make(map[string]struct{}, len(existing))
	for _, entry := range existing {
		key := diaryKey(entry)
		if key != "" {
			seen[key] = struct{}{}
		}
	}
	added := 0
	for _, entry := range incoming {
		key := diaryKey(entry)
		if key != "" {
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
		}
		existing = append(existing, entry)
		added++
	}
	return existing, added
}

func diaryKey(entry letterboxd.DiaryEntry) string {
	if entry.FilmURL != "" {
		return entry.FilmURL + "|" + entry.Date
	}
	if entry.Title != "" {
		return entry.Title + "|" + entry.Date
	}
	return ""
}

func appendWatchlistItems(existing, incoming []letterboxd.WatchlistItem) ([]letterboxd.WatchlistItem, int) {
	seen := make(map[string]struct{}, len(existing))
	for _, item := range existing {
		key := watchlistKey(item)
		if key != "" {
			seen[key] = struct{}{}
		}
	}
	added := 0
	for _, item := range incoming {
		key := watchlistKey(item)
		if key != "" {
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
		}
		existing = append(existing, item)
		added++
	}
	return existing, added
}

func watchlistKey(item letterboxd.WatchlistItem) string {
	if item.FilmURL != "" {
		return item.FilmURL
	}
	if item.Title != "" {
		return item.Title + "|" + item.Year
	}
	return ""
}

func appendActivityItems(existing, incoming []letterboxd.ActivityItem) ([]letterboxd.ActivityItem, int) {
	seen := make(map[string]struct{}, len(existing))
	for _, item := range existing {
		key := activityKey(item)
		if key != "" {
			seen[key] = struct{}{}
		}
	}
	added := 0
	for _, item := range incoming {
		key := activityKey(item)
		if key != "" {
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
		}
		existing = append(existing, item)
		added++
	}
	return existing, added
}

func activityKey(item letterboxd.ActivityItem) string {
	if item.ID != "" {
		return item.ID
	}
	if item.FilmURL != "" || item.ActorURL != "" {
		return item.ActorURL + "|" + item.FilmURL + "|" + item.When
	}
	return item.Summary + "|" + item.When
}

func appendReviews(existing, incoming []letterboxd.Review) ([]letterboxd.Review, int) {
	seen := make(map[string]struct{}, len(existing))
	for _, review := range existing {
		key := reviewKey(review)
		if key != "" {
			seen[key] = struct{}{}
		}
	}
	added := 0
	for _, review := range incoming {
		key := reviewKey(review)
		if key != "" {
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
		}
		existing = append(existing, review)
		added++
	}
	return existing, added
}

func reviewKey(review letterboxd.Review) string {
	if review.Link != "" {
		return review.Link
	}
	if review.Author != "" || review.Text != "" || review.Rating != "" {
		return review.Author + "|" + review.Rating + "|" + review.Text
	}
	return ""
}
