package tui

import (
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func formTheme() huh.Theme {
	return huh.ThemeFunc(func(bool) *huh.Styles {
		t := huh.ThemeBase(darkBackground)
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
	})
}

// Reserve the frame, heading and shortcut line outside Huh's viewport.
func formSize(width, height int) (int, int) {
	return max(12, min(width-6, 74)), max(1, min(height-4, 22))
}

func formModal(bg, heading, content, footer string, w, width, height int) string {
	_, h := formSize(width, height)
	content = lipgloss.NewStyle().MaxWidth(w).MaxHeight(h).Render(content)
	modal := panelFrame(true).Padding(0, 1).Width(w + 4).Render(
		ansi.Truncate(detailLine(heading), w, "…") + "\n" + content + "\n" + ansi.Truncate(footer, w, "…"),
	)
	return overlayModal(bg, modal, width, height)
}

// Let Lip Gloss composite terminal cells, including wide glyphs and combining marks.
func overlayModal(bgView, modal string, width, height int) string {
	dialog := lipgloss.NewLayer(modal)
	if bgView == "" || width-dialog.Width() < 6 {
		return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, modal)
	}
	dim := lipgloss.NewStyle().Foreground(rule).Render(ansi.Strip(bgView))
	dialog.X((width - dialog.Width()) / 2).Y(max(0, (height-dialog.Height())/2)).Z(1)
	layers := lipgloss.NewCompositor(lipgloss.NewLayer(dim), dialog)
	return lipgloss.NewCanvas(width, height).Compose(layers).Render()
}
