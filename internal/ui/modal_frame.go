package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// modalPanel drops its border and padding on short or narrow terminals.
func modalPanel(w, h int) lipgloss.Style {
	panel := lipgloss.NewStyle()
	if w >= 10 && h >= 5 {
		panel = panel.Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#3A4A55"))
	}
	if w >= 30 {
		panel = panel.PaddingLeft(2).PaddingRight(2)
	}
	if h >= 12 {
		panel = panel.PaddingTop(1).PaddingBottom(1)
	}
	return panel
}

// modalDimensions gives the usable content size, excluding padding and borders.
func modalDimensions(w, h int) (int, int) {
	panel := modalPanel(w, h)
	outerW := min(w, max(50, w*9/10))
	outerH := min(h, max(12, h*9/10))
	return max(1, outerW-panel.GetHorizontalFrameSize()), max(1, outerH-panel.GetVerticalFrameSize())
}

func renderModalFrame(base string, m Model, content string, width, height int) string {
	if m.width <= 0 || m.height <= 0 {
		return ""
	}
	panel := modalPanel(m.width, m.height)
	// Fit content before adding the border so an overflowing row cannot
	// expand the panel or push the last border off screen.
	lines := strings.Split(content, "\n")
	lines = lines[:min(height, len(lines))]
	for i, line := range lines {
		lines[i] = ansi.Truncate(line, width, "")
	}
	modal := panel.Width(width + panel.GetHorizontalPadding()).
		Height(height + panel.GetVerticalPadding()).
		Render(strings.Join(lines, "\n"))
	modalRows := strings.Split(paintSurface(modal, "#E6F0F2", "#14181C"), "\n")
	modalWidth := lipgloss.Width(modal)
	left := (m.width - modalWidth) / 2
	top := (m.height - len(modalRows)) / 2

	// The underlying view is deliberately muted while the modal has focus.
	// Clip and pad in terminal cells so wide glyphs do not shift the panel.
	baseRows := strings.Split(ansi.Strip(base), "\n")
	dim := lipgloss.NewStyle().Foreground(lipgloss.Color("#5E6A72")).Background(lipgloss.Color("#0E1114"))
	backdrop := func(line string, start, end int) string {
		text := ansi.Cut(line, start, end)
		return dim.Render(text + strings.Repeat(" ", max(0, end-start-lipgloss.Width(text))))
	}
	frame := make([]string, m.height)
	for y := range frame {
		var line string
		if y < len(baseRows) {
			line = baseRows[y]
		}
		if y < top || y >= top+len(modalRows) {
			frame[y] = backdrop(line, 0, m.width)
			continue
		}
		frame[y] = backdrop(line, 0, left) + modalRows[y-top] + backdrop(line, left+modalWidth, m.width)
	}
	return strings.Join(frame, "\n")
}

// Lip Gloss child styles emit SGR 0 at the end of each span. Restore the
// surface colors there so the rest of the row uses the dialog's palette.
func paintSurface(content, foreground, background string) string {
	profile := lipgloss.ColorProfile()
	fg := profile.Color(foreground).Sequence(false)
	bg := profile.Color(background).Sequence(true)
	if bg == "" {
		return content
	}
	surface := "\x1b[" + fg + ";" + bg + "m"
	restore := ansi.ResetStyle + surface
	replacer := strings.NewReplacer("\x1b[0m", restore, ansi.ResetStyle, restore, "\n", ansi.ResetStyle+"\n"+surface)
	return surface + replacer.Replace(content) + ansi.ResetStyle
}
