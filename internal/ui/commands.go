package ui

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/solean/letterboxd-tui/internal/config"
	"github.com/solean/letterboxd-tui/internal/letterboxd"
)

var execCommand = exec.Command

type diaryMsg struct {
	items []letterboxd.DiaryEntry
	err   error
	page  int
	sort  letterboxd.DiarySort
}

type watchlistMsg struct {
	items []letterboxd.WatchlistItem
	err   error
	page  int
	sort  letterboxd.WatchlistSort
}

type filmMsg struct {
	requestID uint64
	film      letterboxd.Film
	err       error
}

type searchMsg struct {
	query     string
	requestID uint64
	results   []letterboxd.SearchResult
	err       error
}

type reviewsMsg struct {
	requestID uint64
	reviews   []letterboxd.Review
	err       error
	kind      string
	page      int
}

type profileMsg struct {
	username string
	profile  letterboxd.Profile
	err      error
	modal    bool
}

type activityMsg struct {
	items []letterboxd.ActivityItem
	err   error
	tab   tab
	after string
}

type errMsg struct {
	err error
}

type openMsg struct {
	err error
}

type logResultMsg struct {
	err error
}

type cookieSavedMsg struct {
	account string
	err     error
}

type watchlistResultMsg struct {
	requestID   uint64
	err         error
	inWatchlist bool
}

func (m Model) Init() tea.Cmd {
	cmds := []tea.Cmd{
		fetchProfileCmd(m.client, m.profileUser),
		fetchDiaryCmd(m.client, m.username, 1, m.diarySortParam()),
		fetchWatchlistCmd(m.client, m.username, 1, m.watchlistSortParam()),
		fetchActivityCmd(m.client, m.username, tabActivity, ""),
	}
	if m.hasCookie() {
		cmds = append(cmds, fetchActivityCmd(m.client, m.username, tabFollowing, ""))
	}
	return tea.Batch(cmds...)
}

func fetchProfileCmd(client *letterboxd.Client, username string) tea.Cmd {
	return func() tea.Msg {
		profile, err := client.Profile(username)
		return profileMsg{username: username, profile: profile, err: err, modal: false}
	}
}

func fetchProfileModalCmd(client *letterboxd.Client, username string) tea.Cmd {
	return func() tea.Msg {
		profile, err := client.Profile(username)
		return profileMsg{username: username, profile: profile, err: err, modal: true}
	}
}

func fetchDiaryCmd(client *letterboxd.Client, username string, page int, sort letterboxd.DiarySort) tea.Cmd {
	return func() tea.Msg {
		items, err := client.Diary(username, page, sort)
		return diaryMsg{items: items, err: err, page: page, sort: sort}
	}
}

func fetchWatchlistCmd(client *letterboxd.Client, username string, page int, sort letterboxd.WatchlistSort) tea.Cmd {
	return func() tea.Msg {
		items, err := client.Watchlist(username, page, sort)
		return watchlistMsg{items: items, err: err, page: page, sort: sort}
	}
}

func fetchFilmCmd(client *letterboxd.Client, requestID uint64, filmURL, username string) tea.Cmd {
	return func() tea.Msg {
		film, err := client.Film(filmURL, username)
		return filmMsg{requestID: requestID, film: film, err: err}
	}
}

func fetchSearchCmd(client *letterboxd.Client, requestID uint64, query string) tea.Cmd {
	return func() tea.Msg {
		results, err := client.SearchFilms(query)
		return searchMsg{query: query, requestID: requestID, results: results, err: err}
	}
}

func fetchReviewsCmd(client *letterboxd.Client, requestID uint64, slug, username string, which string, page int) tea.Cmd {
	return func() tea.Msg {
		var (
			revs []letterboxd.Review
			err  error
		)
		switch which {
		case "popular":
			revs, err = client.PopularReviews(slug, page)
		case "friends":
			revs, err = client.FriendReviews(slug, username, page)
		default:
			err = fmt.Errorf("unknown reviews kind")
		}
		return reviewsMsg{requestID: requestID, reviews: revs, err: err, kind: which, page: page}
	}
}

func fetchActivityCmd(client *letterboxd.Client, username string, which tab, after string) tea.Cmd {
	return func() tea.Msg {
		var (
			items []letterboxd.ActivityItem
			err   error
		)
		switch which {
		case tabActivity:
			items, err = client.Activity(username, after)
		case tabFollowing:
			items, err = client.FollowingActivity(username, after)
		default:
			return errMsg{err: fmt.Errorf("unknown activity tab")}
		}
		return activityMsg{tab: which, items: items, err: err, after: after}
	}
}

func saveDiaryEntryCmd(client *letterboxd.Client, req letterboxd.DiaryEntryRequest) tea.Cmd {
	return func() tea.Msg {
		err := client.SaveDiaryEntry(req)
		return logResultMsg{err: err}
	}
}

func saveCookieCmd(client *letterboxd.Client, cookie string) tea.Cmd {
	return func() tea.Msg {
		cfg, err := config.Load()
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return cookieSavedMsg{err: err}
		}
		account, err := client.SessionUsername(cookie)
		if errors.Is(err, letterboxd.ErrBrowserVerification) {
			return cookieSavedMsg{err: errors.New("Letterboxd blocked the session check. Try again later")}
		}
		if err != nil {
			return cookieSavedMsg{err: err}
		}
		if cfg.Username != "" && !strings.EqualFold(cfg.Username, account) {
			return cookieSavedMsg{err: fmt.Errorf("session belongs to @%s. Enter the session for your configured profile", account)}
		}
		if cfg.Username == "" {
			cfg.Username = account
		}
		cfg.Cookie = cookie
		return cookieSavedMsg{account: account, err: config.Save(cfg)}
	}
}

func setWatchlistCmd(client *letterboxd.Client, requestID uint64, req letterboxd.WatchlistRequest, inWatchlist bool) tea.Cmd {
	return func() tea.Msg {
		err := client.SetWatchlist(req, inWatchlist)
		return watchlistResultMsg{requestID: requestID, err: err, inWatchlist: inWatchlist}
	}
}

type filmWebsiteMsg struct {
	requestID uint64
	err       error
}

func openFilmWebsiteCmd(rawURL string, requestID uint64) tea.Cmd {
	return func() tea.Msg {
		return filmWebsiteMsg{requestID: requestID, err: openBrowser(filmWebsiteURL(rawURL))}
	}
}

func openBrowserCmd(url string) tea.Cmd {
	return func() tea.Msg {
		return openMsg{err: openBrowser(url)}
	}
}

func openBrowser(url string) error {
	if url == "" {
		return errors.New("missing page URL")
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = execCommand("open", url)
	case "windows":
		cmd = execCommand("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = execCommand("xdg-open", url)
	}
	return cmd.Run()
}
