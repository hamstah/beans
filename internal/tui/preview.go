package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/hmans/beans/internal/ui"
	"github.com/hmans/beans/pkg/bean"
)

// Keep the rendered Markdown while moving focus or scrolling.
type previewModel struct {
	bean     *bean.Bean
	viewport viewport.Model
	focused  bool
}

func newPreviewModel(b *bean.Bean, width, height int) previewModel {
	vp := viewport.New(max(1, width-4), max(1, height-2))
	m := previewModel{bean: b, viewport: vp}
	if b == nil {
		m.viewport.SetContent(ui.Muted.Render("No bean selected"))
		return m
	}
	meta := b.Status + " · " + b.Type
	if b.Priority != "" {
		meta += " · " + b.Priority
	}
	lines := []string{listTitleStyle.Render(b.ID), lipgloss.NewStyle().Bold(true).Render(b.Title), ui.Muted.Render(meta)}
	if len(b.Tags) > 0 {
		lines = append(lines, ui.RenderTags(b.Tags))
	}
	lines = append(lines, "", renderMarkdownBody(b.Body, vp.Width))
	m.viewport.SetContent(ansi.Hardwrap(strings.Join(lines, "\n"), vp.Width, true))
	return m
}

func (m previewModel) View() string {
	color := ui.ColorMuted
	if m.focused {
		color = ui.ColorPrimary
	}
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(color).Padding(0, 1).Render(m.viewport.View())
}

func (a *App) previewWidth() int {
	if a.saved.HidePreview || (a.width < TwoColumnMinWidth && a.saved.PreviewWidth == 0) {
		return 0
	}
	leftMin := 40
	if a.list.mode == boardMode {
		leftMin = 72
	} else if a.list.mode == backlogMode {
		leftMin = 64
	}
	if a.width < leftMin+32 {
		return 0
	}
	width := a.saved.PreviewWidth
	if width == 0 {
		width = min(RightPaneMaxWidth, a.width*2/5)
	}
	return min(max(32, width), a.width-leftMin)
}

func (a *App) syncPreview() {
	w := a.previewWidth()
	if w == 0 || a.height < 7 {
		a.preview = previewModel{}
		return
	}
	b := a.list.current()
	old := &a.preview
	if old.bean == b && old.viewport.Width == w-4 && old.viewport.Height == a.panelHeight()-2 {
		return
	}
	next := newPreviewModel(b, w, a.panelHeight())
	if old.bean != nil && b != nil && old.bean.ID == b.ID {
		next.focused = old.focused
		next.viewport.SetYOffset(old.viewport.YOffset)
	}
	a.preview = next
}
