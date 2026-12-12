package tui

import (
	"strings"

	"github.com/charmbracelet/glamour/ansi"
	"github.com/charmbracelet/glamour/styles"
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

func markdownStyle() ansi.StyleConfig {
	s := styles.LightStyleConfig
	highlight, text, subtle, tint := accent.Light, ink.Light, muted.Light, selection.Light
	theme := "github"
	if lipgloss.HasDarkBackground() {
		s = styles.DarkStyleConfig
		highlight, text, subtle, tint = accent.Dark, ink.Dark, muted.Dark, selection.Dark
		theme = "github-dark"
	}

	// The panel already provides the gutters. Glamour starts each following
	// paragraph or list on a new line, so headings need no trailing blank.
	s.Document = ansi.StyleBlock{}
	s.Heading = ansi.StyleBlock{StylePrimitive: ansi.StylePrimitive{Color: &highlight, Bold: new(true)}}
	s.H1 = ansi.StyleBlock{StylePrimitive: ansi.StylePrimitive{Underline: new(true)}}
	s.H2 = ansi.StyleBlock{}
	s.H3 = ansi.StyleBlock{StylePrimitive: ansi.StylePrimitive{Color: &text}}
	s.H4 = ansi.StyleBlock{StylePrimitive: ansi.StylePrimitive{Color: &subtle}}
	s.H5, s.H6 = s.H4, s.H4

	s.List.Indent = new(uint(1))
	s.Item.Color, s.Enumeration.Color, s.Task.Color = &highlight, &highlight, &highlight
	s.Code = ansi.StyleBlock{StylePrimitive: ansi.StylePrimitive{Color: &highlight, BackgroundColor: &tint}}
	s.CodeBlock = ansi.StyleCodeBlock{Theme: theme, StyleBlock: ansi.StyleBlock{Indent: new(uint(2))}}
	return s
}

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
