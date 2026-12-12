package tui

import (
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func formTheme() *huh.Theme {
	t := huh.ThemeBase()
	t.FieldSeparator = lipgloss.NewStyle().SetString("\n")
	t.Focused.Base = t.Focused.Base.BorderForeground(accent)
	t.Focused.Title = listTitleStyle
	t.Focused.SelectSelector = listTitleStyle.SetString("❯ ")
	t.Focused.MultiSelectSelector = t.Focused.SelectSelector
	t.Focused.SelectedOption = listTitleStyle
	t.Focused.SelectedPrefix = listTitleStyle.SetString("✓ ")
	t.Focused.UnselectedPrefix = helpStyle.SetString("· ")
	t.Focused.PrevIndicator = t.Focused.PrevIndicator.Foreground(accent)
	t.Focused.NextIndicator = t.Focused.NextIndicator.Foreground(accent)
	t.Focused.FocusedButton = t.Focused.FocusedButton.Foreground(contrast).Background(accent)
	t.Focused.BlurredButton = t.Focused.BlurredButton.Foreground(ink).Background(selection)
	t.Focused.TextInput.Cursor = listTitleStyle
	t.Focused.TextInput.Prompt = listTitleStyle
	t.Focused.TextInput.Placeholder = helpStyle
	t.Blurred.Title = helpStyle
	t.Blurred.TextInput.Placeholder = helpStyle
	t.Blurred.TextInput.Prompt = helpStyle
	return t
}

// Reserve the frame, heading and shortcut line outside Huh's viewport.
func formSize(width, height int) (int, int) {
	return max(12, min(width-6, 74)), max(1, min(height-4, 22))
}

func formModal(bg, heading, content, footer string, w, width, height int) string {
	_, h := formSize(width, height)
	content = lipgloss.NewStyle().MaxWidth(w).MaxHeight(h).Render(content)
	modal := panelFrame(true).Padding(0, 1).Width(w + 2).Render(
		ansi.Truncate(detailLine(heading), w, "…") + "\n" + content + "\n" + ansi.Truncate(footer, w, "…"),
	)
	return overlayModal(bg, modal, width, height)
}

// overlayModal places a modal on top of a background view
func overlayModal(bgView, modal string, width, height int) string {
	// Split background into lines
	bgLines := strings.Split(bgView, "\n")

	// Pad or truncate background to fill the screen
	for len(bgLines) < height {
		bgLines = append(bgLines, "")
	}
	if len(bgLines) > height {
		bgLines = bgLines[:height]
	}

	// Dim the background
	dimStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#555"))
	for i, line := range bgLines {
		bgLines[i] = dimStyle.Render(stripAnsi(line))
	}

	// Split modal into lines
	modalLines := strings.Split(modal, "\n")
	modalHeight := len(modalLines)
	modalWidth := lipgloss.Width(modal)

	// Calculate center position
	startY := (height - modalHeight) / 2
	startX := (width - modalWidth) / 2
	if startY < 0 {
		startY = 0
	}
	if startX < 0 {
		startX = 0
	}

	// Overlay modal onto background
	for i, modalLine := range modalLines {
		bgY := startY + i
		if bgY >= 0 && bgY < len(bgLines) {
			bgLines[bgY] = overlayLine(bgLines[bgY], modalLine, startX, width)
		}
	}

	return strings.Join(bgLines, "\n")
}

// overlayLine places a modal line on top of a background line at position x
func overlayLine(bgLine, modalLine string, startX, maxWidth int) string {
	bgRunes := []rune(stripAnsi(bgLine))
	for len(bgRunes) < maxWidth {
		bgRunes = append(bgRunes, ' ')
	}

	prefix := string(bgRunes[:startX])
	modalWidth := lipgloss.Width(modalLine)
	suffixStart := startX + modalWidth
	suffix := ""
	if suffixStart < len(bgRunes) {
		suffix = string(bgRunes[suffixStart:])
	}

	dimStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#555"))
	return dimStyle.Render(prefix) + modalLine + dimStyle.Render(suffix)
}

// stripAnsi removes ANSI escape codes from a string
func stripAnsi(s string) string {
	result := strings.Builder{}
	inEscape := false
	for _, r := range s {
		if r == '\x1b' {
			inEscape = true
			continue
		}
		if inEscape {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
				inEscape = false
			}
			continue
		}
		result.WriteRune(r)
	}
	return result.String()
}
