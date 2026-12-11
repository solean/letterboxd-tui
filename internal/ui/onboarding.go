package ui

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type OnboardingResult struct {
	Username  string
	Cancelled bool
}

func RunOnboarding(username string) (OnboardingResult, error) {
	p := tea.NewProgram(newOnboardingModel(username), tea.WithAltScreen())
	final, err := p.Run()
	if err != nil {
		return OnboardingResult{}, err
	}
	if m, ok := final.(onboardingModel); ok {
		return m.result, nil
	}
	return OnboardingResult{}, fmt.Errorf("unexpected onboarding model")
}

type onboardingModel struct {
	username textinput.Model
	width    int
	errorMsg string
	result   OnboardingResult
}

func newOnboardingModel(username string) onboardingModel {
	input := textinput.New()
	input.Placeholder = "Username or profile URL"
	input.SetValue(username)
	input.Focus()
	return onboardingModel{username: input}
}

func (m onboardingModel) Init() tea.Cmd { return textinput.Blink }

var memberName = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

func setupUsername(value string) string {
	name := strings.TrimSpace(value)
	if strings.HasPrefix(strings.ToLower(name), "letterboxd.com/") || strings.HasPrefix(strings.ToLower(name), "www.letterboxd.com/") {
		name = "https://" + name
	}
	if strings.Contains(name, "://") {
		u, err := url.Parse(name)
		if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil ||
			(!strings.EqualFold(u.Host, "letterboxd.com") && !strings.EqualFold(u.Host, "www.letterboxd.com")) {
			return ""
		}
		name = strings.TrimSuffix(strings.TrimPrefix(u.Path, "/"), "/")
	} else {
		name = strings.TrimPrefix(name, "@")
	}
	if !memberName.MatchString(name) {
		return ""
	}
	return name
}

func (m onboardingModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.username.Width = max(1, min(48, msg.Width-4))
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC, tea.KeyEsc:
			m.result.Cancelled = true
			return m, tea.Quit
		case tea.KeyEnter:
			name := setupUsername(m.username.Value())
			if name == "" {
				m.errorMsg = "Enter a username or a Letterboxd profile URL."
				return m, nil
			}
			m.result.Username = name
			return m, tea.Quit
		}
		m.errorMsg = ""
	}
	var cmd tea.Cmd
	m.username, cmd = m.username.Update(msg)
	return m, cmd
}

func (m onboardingModel) View() string {
	title := lipgloss.NewStyle().Bold(true).Render("Open a Letterboxd profile")
	rows := []string{title, "Log films and manage your watchlist with your browser sign-in.", "", m.username.View()}
	if m.errorMsg != "" {
		rows = append(rows, m.errorMsg)
	}
	rows = append(rows, "", "Enter to open · Esc to cancel")
	return lipgloss.NewStyle().Width(max(1, m.width)).Render(strings.Join(rows, "\n"))
}
