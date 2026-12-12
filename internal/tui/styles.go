package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/hmans/beans/internal/ui"
	"github.com/hmans/beans/pkg/bean"
)

var (
	accent    = lipgloss.AdaptiveColor{Light: "#5B36AE", Dark: "#C2ACFF"}
	contrast  = lipgloss.AdaptiveColor{Light: "#FFFFFF", Dark: "#1C1630"}
	muted     = lipgloss.AdaptiveColor{Light: "#57627A", Dark: "#A1AEC5"}
	rule      = lipgloss.AdaptiveColor{Light: "#B5BED0", Dark: "#485671"}
	selection = lipgloss.AdaptiveColor{Light: "#EDE7FC", Dark: "#302A4B"}
	ink       = lipgloss.AdaptiveColor{Light: "#211933", Dark: "#F4F2FF"}

	listTitleStyle   = lipgloss.NewStyle().Foreground(accent).Bold(true)
	detailTitleStyle = lipgloss.NewStyle().Foreground(contrast).Background(accent).Bold(true).Padding(0, 1)
	helpStyle        = lipgloss.NewStyle().Foreground(muted)
	helpKeyStyle     = listTitleStyle
	panelStyle       = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(rule)
)

func panelFrame(focused bool) lipgloss.Style {
	if focused {
		return panelStyle.BorderForeground(accent)
	}
	return panelStyle
}

// Keep the same status cues on the board, preview and full detail page.
var statusStyles = map[string]lipgloss.Style{
	"todo":        lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#126897", Dark: "#83CCFF"}),
	"in-progress": lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#985000", Dark: "#FFC773"}),
	"completed":   lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#137057", Dark: "#6EDAB5"}),
	"draft":       helpStyle,
	"scrapped":    helpStyle,
	"":            listTitleStyle,
}

func beanMetadata(b *bean.Bean) string {
	parts := []string{statusStyles[b.Status].Bold(true).Render("● " + b.Status)}
	if b.Type != "" {
		parts = append(parts, ui.Bold.Render(b.Type))
	}
	if b.Priority != "" {
		priority := helpStyle
		if b.Priority == "critical" {
			priority = ui.Danger.Bold(true)
		}
		if b.Priority == "high" {
			priority = ui.Warning.Bold(true)
		}
		parts = append(parts, priority.Render(b.Priority))
	}
	return strings.Join(parts, helpStyle.Render(" · "))
}
