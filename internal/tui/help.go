package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/hmans/beans/internal/ui"
)

type closeHelpMsg struct{}

type helpOverlayModel struct{ width, height, offset int }

var shortcuts = [][2]string{
	{"1 2 3", "Tree · Backlog · Board"},
	{"j/k ↑/↓", "Next / previous bean"},
	{"h/l ←/→", "Switch columns"},
	{"J/K", "Reorder down / up (unfiltered)"},
	{"H/L", "Move to previous / next column"},
	{"gg / G", "First / last bean"},
	{"/", "Filter by title, ID, status, type or tag"},
	{"g t", "Choose a tag"},
	{"space", "Mark for batch actions"},
	{"esc", "Clear marks, filter or go back"},
	{"a", "Archive current or marked beans"},
	{"ctrl+a", "Archive all matching completed beans"},
	{"A", "Show / hide archived beans"},
	{"c / E", "Create / edit form · ctrl+s saves"},
	{"e", "Open external editor"},
	{"s t P p", "Status · type · priority · parent"},
	{"b / y", "Manage blocking / copy ID(s)"},
	{"v  [ ]", "Toggle / shrink / grow preview"},
	{"tab", "Focus preview · j/k scroll"},
	{"enter", "Open details or follow selected link"},
	{"tab", "In details: switch links / description"},
	{"q", "Quit"},
}

func newHelpOverlayModel(width, height int) helpOverlayModel {
	return helpOverlayModel{width: width, height: height}
}

func (m helpOverlayModel) Init() tea.Cmd { return nil }

func (m helpOverlayModel) Update(msg tea.Msg) (helpOverlayModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyMsg:
		switch msg.String() {
		case "?", "esc":
			return m, func() tea.Msg { return closeHelpMsg{} }
		case "down", "j":
			m.offset++
		case "up", "k":
			m.offset--
		case "pgdown":
			m.offset += m.height - 4
		case "pgup":
			m.offset -= m.height - 4
		}
	}
	m.offset = max(0, min(m.offset, len(shortcuts)-max(1, m.height-4)))
	return m, nil
}

func (m helpOverlayModel) ModalView(bg string, width, height int) string {
	inner := min(width-4, 56)
	lines := []string{listTitleStyle.Render("Keyboard shortcuts")}
	for _, s := range shortcuts[m.offset:min(len(shortcuts), m.offset+height-4)] {
		lines = append(lines, ansi.Truncate(helpKeyStyle.Width(11).Render(s[0])+s[1], inner, "…"))
	}
	lines = append(lines, helpStyle.Render("j/k scroll · ?/esc close"))
	modal := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(ui.ColorPrimary).Width(inner+2).Padding(0, 1).Render(strings.Join(lines, "\n"))
	return overlayModal(bg, modal, width, height)
}
