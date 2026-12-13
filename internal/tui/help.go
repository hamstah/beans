package tui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/hamstah/beans/internal/ui"
)

var shortcuts help.Model

func newShortcuts() help.Model {
	h := help.New()
	h.Styles.ShortKey, h.Styles.FullKey = helpKeyStyle, helpKeyStyle
	h.Styles.ShortDesc, h.Styles.FullDesc = helpStyle, lipgloss.NewStyle()
	h.Styles.ShortSeparator = lipgloss.NewStyle().Foreground(rule)
	h.ShortSeparator = " · "
	return h
}

func shortHelp(width int, keys []key.Binding) string {
	h := shortcuts
	h.SetWidth(width)
	return ansi.Truncate(h.ShortHelpView(keys), width, "…")
}

func notice(width int, msg string) string {
	style := ui.Success
	if strings.HasPrefix(msg, "Error:") || strings.HasPrefix(msg, "Failed") {
		style = ui.Danger
	}
	return style.Bold(true).Render(ansi.Truncate(detailLine(msg), width, "…"))
}

func (a *App) planningHelp() string {
	if a.list.statusMessage != "" {
		return notice(a.width, a.list.statusMessage)
	}
	switch {
	case a.list.filter.Focused():
		return shortHelp(a.width, filterHints)
	case a.preview.focused:
		return shortHelp(a.width, previewHints)
	case len(a.list.selectedBeans) > 0:
		count := listTitleStyle.Render(fmt.Sprintf("%d selected  ", len(a.list.selectedBeans)))
		return count + shortHelp(a.width-lipgloss.Width(count), markedHints)
	case a.list.mode == backlogMode:
		return shortHelp(a.width, backlogHints)
	case a.list.mode == boardMode:
		return shortHelp(a.width, boardHints)
	default:
		return shortHelp(a.width, treeHints)
	}
}

type closeHelpMsg struct{}

type helpOverlayModel struct{ body viewport.Model }

func newHelpOverlayModel(width, height int) helpOverlayModel {
	m := helpOverlayModel{body: viewport.New(viewport.WithWidth(1), viewport.WithHeight(1))}
	m.resize(width, height)
	return m
}

func (m *helpOverlayModel) resize(width, height int) {
	m.body.SetWidth(max(1, min(79, width-6)))
	groups := [][]key.Binding{
		{viewsKey, paletteKey, jumpKey, subtreeKey, parentJumpKey, moveKey, branchKey, foldKey, unfoldKey, collapseKey, columnKey, pageKey, endsKey, openKey, filterKey, tagKey, clearKey, previewKey, focusKey, resizeKey, scrollKey, linksKey, followKey},
		{quitKey, createKey, editKey, saveKey, todoKey, highlightedParentKey, editorKey, markKey, shiftKey, reorderKey, statusKey, typeKey, priorityKey, parentKey, blockingKey, copyKey, undoKey, duplicateKey, tagsKey, filtersKey, dependencyKey, checklistKey, archiveKey, archiveAllKey, archivesKey},
	}
	var content string
	if m.body.Width() >= 74 {
		content = shortcuts.FullHelpView(groups)
	} else {
		content = shortcuts.FullHelpView(groups[:1]) + "\n\n" + shortcuts.FullHelpView(groups[1:])
	}
	content = ansi.Wrap(content, m.body.Width(), "")
	m.body.SetHeight(max(1, min(height-5, lipgloss.Height(content))))
	m.body.SetContent(content)
	m.body.SetYOffset(m.body.YOffset())
}

func (m helpOverlayModel) Update(msg tea.Msg) (helpOverlayModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.resize(msg.Width, msg.Height)
		return m, nil
	case tea.KeyPressMsg:
		if key.Matches(msg, helpKey, cancelKey) {
			return m, func() tea.Msg { return closeHelpMsg{} }
		}
	}
	var cmd tea.Cmd
	m.body, cmd = m.body.Update(msg)
	return m, cmd
}

func (m helpOverlayModel) ModalView(bg string, width, height int) string {
	hints := closeHints
	if m.body.TotalLineCount() <= m.body.Height() {
		hints = hints[:1]
	}
	content := detailTitleStyle.Render("Keyboard shortcuts") + "\n\n" + m.body.View() + "\n" + shortHelp(m.body.Width(), hints)
	modal := panelFrame(true).Padding(0, 2).Width(m.body.Width() + 6).Render(content)
	return overlayModal(bg, modal, width, height)
}
