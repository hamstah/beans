package tui

import (
	"image/color"
	"strings"

	"charm.land/glamour/v2/ansi"
	"charm.land/glamour/v2/styles"
	"charm.land/lipgloss/v2"
	"github.com/hamstah/beans/internal/ui"
	"github.com/hamstah/beans/pkg/bean"
)

var (
	darkBackground                                                        bool
	accent, contrast, muted, rule, selection, ink                         color.Color
	listTitleStyle, detailTitleStyle, helpStyle, helpKeyStyle, panelStyle lipgloss.Style
	statusStyles                                                          map[string]lipgloss.Style
)

func init() { setPalette(true) }

// Bubble Tea reports the terminal background asynchronously.
func setPalette(dark bool) {
	darkBackground = dark
	choose := lipgloss.LightDark(dark)
	tone := func(light, dark string) color.Color { return choose(lipgloss.Color(light), lipgloss.Color(dark)) }
	accent = tone("#5B36AE", "#C2ACFF")
	contrast = tone("#FFFFFF", "#1C1630")
	muted = tone("#57627A", "#A1AEC5")
	rule = tone("#B5BED0", "#485671")
	selection = tone("#EDE7FC", "#302A4B")
	ink = tone("#211933", "#F4F2FF")
	listTitleStyle = lipgloss.NewStyle().Foreground(accent).Bold(true)
	detailTitleStyle = lipgloss.NewStyle().Foreground(contrast).Background(accent).Bold(true).Padding(0, 1)
	helpStyle = lipgloss.NewStyle().Foreground(muted)
	helpKeyStyle = listTitleStyle
	panelStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(rule)
	statusStyles = map[string]lipgloss.Style{
		"todo":        lipgloss.NewStyle().Foreground(tone("#126897", "#83CCFF")),
		"in-progress": lipgloss.NewStyle().Foreground(tone("#985000", "#FFC773")),
		"completed":   lipgloss.NewStyle().Foreground(tone("#137057", "#6EDAB5")),
		"draft":       helpStyle, "scrapped": helpStyle, "": listTitleStyle,
	}
	shortcuts = newShortcuts()
}

func markdownStyle() ansi.StyleConfig {
	s := styles.LightStyleConfig
	highlight, text, subtle, tint := "#5B36AE", "#211933", "#57627A", "#EDE7FC"
	theme := "github"
	if darkBackground {
		s = styles.DarkStyleConfig
		highlight, text, subtle, tint = "#C2ACFF", "#F4F2FF", "#A1AEC5", "#302A4B"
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

// Nerd Fonts' Font Awesome glyphs: flag, bolt, star, bug and list-check.
// Only decorate display text; forms and filters keep the original type value.
var typeIcons = map[string]string{
	"milestone": "\uf024",
	"epic":      "\uf0e7",
	"feature":   "\uf005",
	"bug":       "\uf188",
	"task":      "\uf0ae",
}

func typeLabel(kind string, full bool) string {
	icon := typeIcons[kind]
	if icon == "" {
		if !full && kind != "" {
			return "?"
		}
		return kind
	}
	if full {
		return icon + " " + kind
	}
	return icon
}

func beanMetadata(b *bean.Bean, width int) string {
	parts := []string{statusStyles[b.Status].Bold(true).Render("● " + b.Status)}
	if b.Type != "" {
		// Reserve the status, priority, and their separators before choosing a label.
		available := width - lipgloss.Width(parts[0]) - 3
		if b.Priority != "" {
			available -= lipgloss.Width(b.Priority) + 3
		}
		parts = append(parts, ui.Bold.Render(typeLabel(b.Type, available >= lipgloss.Width(b.Type)+2)))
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
