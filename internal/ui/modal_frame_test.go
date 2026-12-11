package ui

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/cellbuf"
	"github.com/muesli/termenv"
)

func TestModalFramesFitTerminal(t *testing.T) {
	for _, size := range []tea.WindowSizeMsg{{Width: 120, Height: 40}, {Width: 37, Height: 13}, {Width: 18, Height: 6}, {Width: 1, Height: 1}} {
		for _, modal := range []string{"film", "profile", "diary", "cookie"} {
			t.Run(fmt.Sprintf("%s_%dx%d", modal, size.Width, size.Height), func(t *testing.T) {
				m := NewModel("example", nil)
				switch modal {
				case "film":
					m.activeTab = tabFilm
				case "profile":
					m.profileModal = true
				case "diary":
					m.logModal = true
					m.logForm = newLogForm(m.film)
				case "cookie":
					m.cookieModal = true
				}
				resized, _ := m.Update(size)
				view := resized.(Model).View()
				rows := strings.Split(view, "\n")
				if len(rows) != size.Height {
					t.Fatalf("got %d rows, want %d", len(rows), size.Height)
				}
				for i, row := range rows {
					if w := lipgloss.Width(row); w != size.Width {
						t.Fatalf("row %d has %d columns, want %d", i, w, size.Width)
					}
				}
			})
		}
	}
}

func TestCookieDialogPaintAndResize(t *testing.T) {
	profile := lipgloss.ColorProfile()
	dark := lipgloss.HasDarkBackground()
	t.Cleanup(func() {
		lipgloss.SetColorProfile(profile)
		lipgloss.SetHasDarkBackground(dark)
	})
	lipgloss.SetColorProfile(termenv.TrueColor)
	for _, darkBackground := range []bool{false, true} {
		lipgloss.SetHasDarkBackground(darkBackground)
		m := NewModel("example", nil)
		for _, size := range []tea.WindowSizeMsg{{Width: 120, Height: 40}, {Width: 32, Height: 12}} {
			resized, _ := m.Update(size)
			m = resized.(Model)
			previous := m.View()
			m.cookieModal = true
			m.cookieInput.Focus()
			m.cookieInput.SetValue(strings.Repeat("synthetic", 20))
			m.cookieStatus = "Sample status that wraps onto multiple lines"
			view := m.View()
			plain := ansi.Strip(view)
			if strings.Contains(plain, "synthetic") || !strings.Contains(plain, "***") || !strings.Contains(plain, "Esc cancel") {
				t.Fatalf("missing field masking or actions on %dx%d", size.Width, size.Height)
			}
			if !strings.Contains(plain, "multiple lines") {
				t.Fatalf("missing wrapped status on %dx%d", size.Width, size.Height)
			}
			buf := cellbuf.NewBuffer(size.Width, size.Height)
			cellbuf.SetContent(buf, view)
			top := strings.IndexRune(plain, '╭')
			bottom := strings.IndexRune(plain, '╰')
			if top < 0 || bottom < top {
				t.Fatal("missing dialog border")
			}
			first := strings.Count(plain[:top], "\n")
			last := strings.Count(plain[:bottom], "\n")
			if size.Height == 40 && (last-first >= 15 || first < 1) {
				t.Error("dialog did not shrink to fit its contents")
			}
			for y := 0; y < size.Height; y++ {
				for x := 0; x < size.Width; x++ {
					cell := buf.Cell(x, y)
					if cell.Width > 0 && cell.Style.Bg == nil {
						t.Fatalf("terminal default background at (%d, %d), dark=%v row=%q", x, y, darkBackground, strings.Split(view, "\n")[y])
					}
				}
			}
			row := buf.Line(first + 2)
			title := strings.Index(row.String(), "Connect terminal session")
			if title < 0 {
				t.Fatal("missing dialog title")
			}
			before, after := row.At(title), row.At(title+len("Connect terminal session"))
			if before.Style.Bg != after.Style.Bg {
				t.Fatal("background changed immediately after the title")
			}
			closed, _ := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
			m = closed.(Model)
			if m.View() != previous {
				t.Fatal("closing the cookie dialog did not restore the original view")
			}
		}
	}
}
