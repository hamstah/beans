package tui

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/hmans/beans/internal/ui"
	"github.com/hmans/beans/pkg/bean"
	"github.com/hmans/beans/pkg/beancore"
	"github.com/hmans/beans/pkg/beangraph"
	"github.com/hmans/beans/pkg/beangraph/model"
	"github.com/hmans/beans/pkg/config"
)

type viewState int

const (
	viewList viewState = iota
	viewDetail
	viewTagPicker
	viewParentPicker
	viewStatusPicker
	viewTypePicker
	viewBlockingPicker
	viewPriorityPicker
	viewForm
	viewHelpOverlay
	viewArchive
)

const (
	TwoColumnMinWidth = 120
	RightPaneMaxWidth = 80
)

type beansChangedMsg struct{}
type selectBeanMsg struct{ bean *bean.Bean }
type openTagPickerMsg struct{}
type tagSelectedMsg struct{ tag string }
type copyBeanIDMsg struct{ ids []string }
type openEditorMsg struct{ beanID, beanPath string }
type editorFinishedMsg struct{ err error }
type openParentPickerMsg struct {
	beanIDs       []string
	beanTitle     string
	beanTypes     []string
	currentParent string
}

// App owns a single planning selection shared by actions and the preview.
type App struct {
	state, previousState viewState
	list                 listModel
	detail               detailModel
	preview              previewModel
	tagPicker            tagPickerModel
	parentPicker         parentPickerModel
	statusPicker         statusPickerModel
	typePicker           typePickerModel
	blockingPicker       blockingPickerModel
	priorityPicker       priorityPickerModel
	form                 beanForm
	helpOverlay          helpOverlayModel
	archiveIDs           []string
	history              []detailModel
	core                 *beancore.Core
	resolver             *beangraph.CoreResolver
	config               *config.Config
	width, height        int
	pendingKey           string
	editingBeanID        string
	editingBeanModTime   time.Time
	saved                sessionState
}

func New(core *beancore.Core, cfg *config.Config) *App {
	r := &beangraph.CoreResolver{Core: core}
	return &App{core: core, resolver: r, config: cfg, list: newListModel(r, cfg)}
}

func (a *App) Init() tea.Cmd {
	a.refresh(a.saved.Selection[a.list.mode])
	return nil
}

func (a *App) notify(message string) {
	a.list.statusMessage = message
	a.detail.statusMessage = message
}

func (a *App) report(err error) {
	if err != nil {
		a.notify("Error: " + strings.ReplaceAll(err.Error(), "\n", "; "))
	}
}

func (a *App) refresh(id string) {
	if a.state == viewDetail {
		b, err := a.resolver.Bean(context.Background(), a.detail.bean.ID)
		if err != nil {
			a.report(err)
			return
		}
		if b == nil {
			a.state = viewList
			a.history = nil
		} else {
			old := a.detail
			a.detail = newDetailModel(b, a.resolver, a.config, a.width, a.height)
			a.detail.statusMessage = old.statusMessage
			a.detail.viewport.SetYOffset(old.viewport.YOffset)
		}
	}
	a.report(a.list.reload(id))
	a.syncPreview()
}

func (a *App) typing() bool {
	switch a.state {
	case viewList:
		return a.list.filter.Focused()
	case viewDetail:
		return a.detail.linksActive && a.detail.linkList.FilterState() == list.Filtering
	case viewTagPicker:
		return a.tagPicker.list.FilterState() == list.Filtering
	case viewParentPicker:
		return a.parentPicker.list.FilterState() == list.Filtering
	case viewStatusPicker:
		return a.statusPicker.list.FilterState() == list.Filtering
	case viewTypePicker:
		return a.typePicker.list.FilterState() == list.Filtering
	case viewPriorityPicker:
		return a.priorityPicker.list.FilterState() == list.Filtering
	case viewBlockingPicker:
		return a.blockingPicker.list.FilterState() == list.Filtering
	case viewForm:
		return true
	}
	return false
}

func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width, a.height = msg.Width, msg.Height
		a.list.filter.Width = max(1, a.width-a.previewWidth()-4)
		a.syncPreview()
		if a.state != viewDetail && a.previousState == viewDetail && a.detail.bean != nil {
			a.detail, _ = a.detail.Update(msg)
		}
	case tea.KeyMsg:
		a.notify("")
		key := msg.String()
		if key == "ctrl+c" {
			return a, tea.Quit
		}
		if a.width < 32 || a.height < 7 {
			if key == "q" && !a.typing() {
				return a, tea.Quit
			}
			return a, nil
		}
		if a.state == viewArchive {
			switch key {
			case "y", "Y":
				a.confirmArchive()
			case "esc", "n", "N", "q":
				a.state = a.previousState
				a.archiveIDs = nil
			}
			return a, nil
		}
		if !a.typing() {
			if key == "q" {
				return a, tea.Quit
			}
			if a.state == viewList || a.state == viewDetail {
				if key == "?" {
					a.pendingKey = ""
					a.previousState, a.state = a.state, viewHelpOverlay
					a.helpOverlay = newHelpOverlayModel(a.width, a.height)
					return a, a.helpOverlay.Init()
				}
				if a.state == viewList {
					cmd = a.planningKey(msg)
					a.syncPreview()
					return a, cmd
				}
				switch key {
				case "E":
					return a, a.openForm(a.detail.bean)
				case "a":
					a.requestArchive([]*bean.Bean{a.detail.bean})
					return a, nil
				}
			}
		}
	case beansChangedMsg:
		a.refresh(a.list.currentID())
		return a, nil
	case openTagPickerMsg:
		tags := a.collectTagsWithCounts()
		if len(tags) == 0 {
			a.notify("No tags")
			return a, nil
		}
		a.tagPicker = newTagPickerModel(tags, a.width, a.height)
		a.state = viewTagPicker
		return a, a.tagPicker.Init()
	case tagSelectedMsg:
		a.state = viewList
		a.list.tagFilter = msg.tag
		a.list.rebuild(a.list.currentID())
		a.syncPreview()
		return a, nil
	case openParentPickerMsg:
		for _, t := range msg.beanTypes {
			if beancore.ValidParentTypes(t) == nil {
				a.report(fmt.Errorf("%s cannot have a parent", t))
				return a, nil
			}
		}
		a.previousState, a.state = a.state, viewParentPicker
		a.parentPicker = newParentPickerModel(msg.beanIDs, msg.beanTitle, msg.beanTypes, msg.currentParent, a.resolver, a.config, a.width, a.height)
		return a, a.parentPicker.Init()
	case openStatusPickerMsg:
		a.previousState, a.state = a.state, viewStatusPicker
		a.statusPicker = newStatusPickerModel(msg.beanIDs, msg.beanTitle, msg.currentStatus, a.config, a.width, a.height)
		return a, a.statusPicker.Init()
	case openTypePickerMsg:
		a.previousState, a.state = a.state, viewTypePicker
		a.typePicker = newTypePickerModel(msg.beanIDs, msg.beanTitle, msg.currentType, a.config, a.width, a.height)
		return a, a.typePicker.Init()
	case openPriorityPickerMsg:
		a.previousState, a.state = a.state, viewPriorityPicker
		a.priorityPicker = newPriorityPickerModel(msg.beanIDs, msg.beanTitle, msg.currentPriority, a.config, a.width, a.height)
		return a, a.priorityPicker.Init()
	case openBlockingPickerMsg:
		a.previousState, a.state = a.state, viewBlockingPicker
		a.blockingPicker = newBlockingPickerModel(msg.beanID, msg.beanTitle, msg.currentBlocking, a.resolver, a.config, a.width, a.height)
		return a, a.blockingPicker.Init()
	case closeParentPickerMsg, closeStatusPickerMsg, closeTypePickerMsg, closePriorityPickerMsg, closeBlockingPickerMsg, closeFormMsg, closeHelpMsg:
		a.state = a.previousState
		if a.state == viewDetail {
			a.refresh(a.list.currentID())
		}
		return a, nil
	case statusSelectedMsg:
		a.apply(msg.beanIDs, model.UpdateBeanInput{Status: &msg.status})
		return a, nil
	case typeSelectedMsg:
		a.apply(msg.beanIDs, model.UpdateBeanInput{Type: &msg.beanType})
		return a, nil
	case prioritySelectedMsg:
		a.apply(msg.beanIDs, model.UpdateBeanInput{Priority: &msg.priority})
		return a, nil
	case parentSelectedMsg:
		a.apply(msg.beanIDs, model.UpdateBeanInput{Parent: &msg.parentID})
		return a, nil
	case blockingConfirmedMsg:
		a.apply([]string{msg.beanID}, model.UpdateBeanInput{AddBlocking: msg.toAdd, RemoveBlocking: msg.toRemove})
		return a, nil
	case saveFormMsg:
		b, err := a.form.save(a.resolver)
		if err != nil {
			a.form.err = err
			return a, nil
		}
		a.state = a.previousState
		a.refresh(b.ID)
		if a.state == viewList && a.list.currentID() != b.ID {
			a.notify("Saved " + b.ID + " outside the current view")
		}
		return a, nil
	case openEditorMsg:
		return a, a.openEditor(msg)
	case editorFinishedMsg:
		a.report(a.finishEditor(msg.err))
		a.refresh(a.list.currentID())
		return a, nil
	case copyBeanIDMsg:
		a.copyIDs(msg.ids)
		return a, nil
	case selectBeanMsg:
		if a.state == viewDetail {
			a.history = append(a.history, a.detail)
		}
		a.state = viewDetail
		a.detail = newDetailModel(msg.bean, a.resolver, a.config, a.width, a.height)
		return a, a.detail.Init()
	case backToListMsg:
		if len(a.history) > 0 {
			a.detail = a.history[len(a.history)-1]
			a.history = a.history[:len(a.history)-1]
			a.detail, cmd = a.detail.Update(tea.WindowSizeMsg{Width: a.width, Height: a.height})
			if b, _ := a.resolver.Bean(context.Background(), a.detail.bean.ID); b != a.detail.bean {
				a.refresh(a.list.currentID())
			}
		} else {
			a.state = viewList
		}
		return a, cmd
	}
	switch a.state {
	case viewList:
		if a.list.filter.Focused() {
			cmd = a.list.updateFilter(msg)
			a.syncPreview()
		}
	case viewDetail:
		a.detail, cmd = a.detail.Update(msg)
	case viewTagPicker:
		a.tagPicker, cmd = a.tagPicker.Update(msg)
	case viewParentPicker:
		a.parentPicker, cmd = a.parentPicker.Update(msg)
	case viewStatusPicker:
		a.statusPicker, cmd = a.statusPicker.Update(msg)
	case viewTypePicker:
		a.typePicker, cmd = a.typePicker.Update(msg)
	case viewPriorityPicker:
		a.priorityPicker, cmd = a.priorityPicker.Update(msg)
	case viewBlockingPicker:
		a.blockingPicker, cmd = a.blockingPicker.Update(msg)
	case viewForm:
		a.form, cmd = a.form.Update(msg)
	case viewHelpOverlay:
		a.helpOverlay, cmd = a.helpOverlay.Update(msg)
	}
	return a, cmd
}

func (a *App) collectTagsWithCounts() []tagWithCount {
	counts := make(map[string]int)
	for _, b := range a.list.all {
		if !a.list.showArchived && isArchived(b) {
			continue
		}
		for _, tag := range b.Tags {
			counts[tag]++
		}
	}
	tags := make([]tagWithCount, 0, len(counts))
	for tag, count := range counts {
		tags = append(tags, tagWithCount{tag: tag, count: count})
	}
	return tags
}

// The view heading and shortcut footer sit outside every bordered panel.
func (a *App) panelHeight() int { return a.height - 2 }

func (a *App) planningView() string {
	w := a.previewWidth()
	header, content := a.list.view(a.width-w, a.panelHeight())
	if w > 0 {
		content = lipgloss.JoinHorizontal(lipgloss.Top, content, a.preview.View())
	}
	help := "1–3 views  / filter  c create  E edit  e editor  a archive  ? help  q quit"
	if len(a.list.selectedBeans) > 0 {
		help = fmt.Sprintf("%d selected  s status  t type  P priority  p parent  a archive  esc clear", len(a.list.selectedBeans))
	} else if a.preview.focused {
		help = "j/k scroll  [/] resize  enter details  tab return  ? help"
	} else if a.list.filter.Focused() {
		help = "enter apply  esc cancel"
	} else if a.list.mode != treeMode {
		help = "h/l column  j/k navigate  H/L move  J/K reorder  / filter  ? help  q quit"
	}
	footer := helpStyle.Render(help)
	if s := a.list.statusMessage; s != "" {
		footer = ui.Success.Render(s)
		if strings.HasPrefix(s, "Error:") {
			footer = lipgloss.NewStyle().Foreground(ui.ColorWarning).Render(s)
		}
	}
	return header + "\n" + content + "\n" + ansi.Truncate(footer, a.width, "…")
}

func (a *App) View() string {
	if a.width < 32 || a.height < 7 {
		return "Enlarge terminal (32x7)"
	}
	switch a.state {
	case viewList:
		return a.planningView()
	case viewDetail:
		return a.detail.View()
	case viewTagPicker:
		return a.tagPicker.View()
	}
	var bg string
	if a.previousState == viewDetail {
		bg = a.detail.View()
	} else {
		bg = a.planningView()
	}
	switch a.state {
	case viewParentPicker:
		return a.parentPicker.ModalView(bg, a.width, a.height)
	case viewStatusPicker:
		return a.statusPicker.ModalView(bg, a.width, a.height)
	case viewTypePicker:
		return a.typePicker.ModalView(bg, a.width, a.height)
	case viewPriorityPicker:
		return a.priorityPicker.ModalView(bg, a.width, a.height)
	case viewBlockingPicker:
		return a.blockingPicker.ModalView(bg, a.width, a.height)
	case viewForm:
		return a.form.ModalView(bg, a.width, a.height)
	case viewHelpOverlay:
		return a.helpOverlay.ModalView(bg, a.width, a.height)
	case viewArchive:
		target := fmt.Sprintf("%d beans", len(a.archiveIDs))
		if len(a.archiveIDs) == 1 {
			target = a.archiveIDs[0]
		}
		prompt := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(ui.ColorWarning).Padding(0, 1).MaxWidth(a.width).Render("Archive " + target + "?\n" + helpStyle.Render("y confirm · n/esc cancel"))
		return overlayModal(bg, prompt, a.width, a.height)
	}
	return bg
}

func getEditor() string {
	if editor := os.Getenv("VISUAL"); editor != "" {
		return editor
	}
	if editor := os.Getenv("EDITOR"); editor != "" {
		return editor
	}
	if _, err := exec.LookPath("vi"); err == nil {
		return "vi"
	}
	return "nano"
}

// Run starts the TUI application with file watching.
func Run(core *beancore.Core, cfg *config.Config) error {
	app := New(core, cfg)
	path, err := statePath(core.Root())
	if err == nil {
		err = app.restore(path)
	}
	if err != nil {
		app.report(fmt.Errorf("restoring TUI state: %w", err))
	}
	p := tea.NewProgram(app, tea.WithAltScreen())
	if err := core.StartWatching(); err != nil {
		return err
	}
	defer core.Unwatch()
	events, unsubscribe := core.Subscribe()
	defer unsubscribe()
	go func() {
		for range events {
			p.Send(beansChangedMsg{})
		}
	}()
	if _, err := p.Run(); err != nil {
		return err
	}
	if path != "" {
		if err := app.save(path); err != nil {
			return fmt.Errorf("saving TUI state: %w", err)
		}
	}
	return nil
}
