package tui

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
	"github.com/hamstah/beans/pkg/bean"
	"github.com/hamstah/beans/pkg/beancore"
	"github.com/hamstah/beans/pkg/beangraph"
	"github.com/hamstah/beans/pkg/beangraph/model"
	"github.com/hamstah/beans/pkg/config"
)

type viewState int

const (
	viewList viewState = iota
	viewDetail
	viewPicker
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
	undo, editorUndo     *undoRecord
	dialog               *textPrompt
	state, previousState viewState
	list                 listModel
	detail               detailModel
	preview              previewModel
	picker               choicePicker
	form                 *beanForm
	draft                *beanForm
	finder               *finder
	archive              *huh.Confirm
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
	return tea.RequestBackgroundColor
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
	if err := a.list.reload(id); err != nil {
		a.report(err)
		return
	}
	if a.state == viewDetail {
		b := a.list.byID[a.detail.bean.ID]
		if b == nil {
			a.state = viewList
			a.history = nil
		} else {
			old := a.detail
			a.detail = newDetailModel(b, &a.list, a.width, a.height)
			a.detail.statusMessage = old.statusMessage
			a.detail.viewport.SetYOffset(old.viewport.YOffset())
		}
	}
	a.syncLayout()
}

func (a *App) typing() bool {
	switch a.state {
	case viewList:
		return a.list.filter.Focused()
	case viewDetail:
		return a.detail.linksActive && a.detail.linkList.FilterState() == list.Filtering
	case viewPicker:
		return a.picker.field.GetFiltering()
	case viewForm:
		return true
	}
	return false
}

func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if bg, ok := msg.(tea.BackgroundColorMsg); ok {
		if dark := bg.IsDark(); dark != darkBackground {
			id := a.list.currentID()
			setPalette(dark)
			styleFilter(&a.list.filter)
			a.list.lanes = nil
			a.preview = previewModel{}
			a.refresh(id)
		}
		return a, nil
	}
	if a.finder != nil || a.dialog != nil {
		switch m := msg.(type) {
		case tea.WindowSizeMsg:
			if a.finder != nil {
				a.finder.resize(m.Width, m.Height)
			}
		case beansChangedMsg:
			// Keep the underlying selection current.
		default:
			if k, ok := msg.(tea.KeyPressMsg); ok && k.String() == "ctrl+c" {
				return a, tea.Quit
			}
			if a.dialog != nil {
				return a, a.updatePrompt(msg)
			}
			return a, a.updateFinder(msg)
		}
	}
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width, a.height = msg.Width, msg.Height
		a.syncLayout()
		if a.state != viewDetail && a.previousState == viewDetail && a.detail.bean != nil {
			a.detail, _ = a.detail.Update(msg)
		}
	case tea.KeyPressMsg:
		a.notify("")
		quit := key.Matches(msg, quitKey)
		showHelp := key.Matches(msg, helpKey)
		key := msg.String()
		if key == "ctrl+c" {
			return a, tea.Quit
		}
		if a.width < 32 || a.height < 7 {
			if quit && !a.typing() {
				return a, tea.Quit
			}
			return a, nil
		}
		if a.state == viewArchive {
			a.updateArchive(msg)
			return a, nil
		}
		if !a.typing() {
			if quit {
				return a, tea.Quit
			}
			if a.state == viewList || a.state == viewDetail {
				if showHelp {
					a.pendingKey = ""
					a.previousState, a.state = a.state, viewHelpOverlay
					a.helpOverlay = newHelpOverlayModel(a.width, a.height)
					return a, nil
				}
				if a.state == viewList {
					cmd = a.planningKey(msg)
					a.syncLayout()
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
		return a, a.pickOne("Filter by tag", "", a.list.tagFilter, tagOptions(tags), func(tag string) tea.Msg {
			return tagSelectedMsg{tag}
		})
	case tagSelectedMsg:
		a.state = viewList
		a.list.tagFilter = msg.tag
		a.list.rebuild(a.list.currentID())
		a.syncLayout()
		return a, nil
	case openParentPickerMsg:
		for _, t := range msg.beanTypes {
			if beancore.ValidParentTypes(t) == nil {
				a.report(fmt.Errorf("%s cannot have a parent", t))
				return a, nil
			}
		}
		all, err := a.resolver.Beans(context.Background(), nil)
		if err != nil {
			a.report(err)
			return a, nil
		}
		options := parentOptions(all, a.config, msg.beanIDs, msg.beanTypes)
		return a, a.pickOne("Parent", msg.beanTitle, msg.currentParent, options, func(id string) tea.Msg {
			return parentSelectedMsg{msg.beanIDs, id}
		})
	case openStatusPickerMsg:
		return a, a.pickOne("Status", msg.beanTitle, msg.currentStatus, statusOptions(), func(status string) tea.Msg {
			return statusSelectedMsg{msg.beanIDs, status}
		})
	case openTypePickerMsg:
		return a, a.pickOne("Type", msg.beanTitle, msg.currentType, typeOptions(), func(kind string) tea.Msg {
			return typeSelectedMsg{msg.beanIDs, kind}
		})
	case openPriorityPickerMsg:
		return a, a.pickOne("Priority", msg.beanTitle, msg.currentPriority, priorityOptions(), func(priority string) tea.Msg {
			return prioritySelectedMsg{msg.beanIDs, priority}
		})
	case openBlockingPickerMsg:
		return a, a.pickBlocking(msg)
	case closeFormMsg, closeHelpMsg:
		if f := a.form; f != nil && f.id == "" && !f.discard && (f.title != "" || f.body != "" || f.tags != "" || f.parent != "") {
			a.draft = f
			a.notify("Draft kept · c resume · ctrl+d discard in form")
		}
		a.form = nil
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
		if a.state != viewForm {
			return a, nil
		}
		var record *undoRecord
		if a.form.id != "" {
			record = a.beginUndo([]string{a.form.id})
		}
		b, err := a.form.save(a.resolver, msg)
		if err != nil {
			a.form.err = err
			return a, nil
		}
		f := a.form
		if f.id == "" {
			a.createdUndo(b.ID)
		} else {
			a.finishUndo(record)
		}
		a.form = nil
		a.state = a.previousState
		a.refresh(b.ID)
		if msg.again && f.id == "" {
			return a, a.newDraft(b.Type, b.Status, b.Priority, b.Parent, f.tags)
		}
		if a.state == viewList && a.list.currentID() != b.ID {
			a.notify("Saved " + b.ID + " outside the current view")
		}
		return a, nil
	case descriptionEditedMsg:
		if a.form != nil && a.form == msg.form {
			return a, a.form.applyDescription(msg)
		}
		return a, nil
	case openEditorMsg:
		return a, a.openEditor(msg)
	case editorFinishedMsg:
		err := a.finishEditor(msg.err)
		if err == nil && a.editorUndo != nil {
			a.finishUndo(a.editorUndo)
		}
		a.editorUndo = nil
		a.report(err)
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
		a.detail = newDetailModel(msg.bean, &a.list, a.width, a.height)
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
			a.syncLayout()
		}
	case viewDetail:
		a.detail, cmd = a.detail.Update(msg)
	case viewPicker:
		return a.updatePicker(msg)
	case viewForm:
		if k, ok := msg.(tea.KeyPressMsg); ok {
			switch {
			case key.Matches(k, highlightedParentKey) && a.form.id == "":
				a.form.toggleParent(a.core)
				return a, nil
			case key.Matches(k, findParentKey):
				return a, a.searchParent()
			case key.Matches(k, descriptionEditorKey):
				return a, a.form.editDescription()
			case k.String() == "tab" && a.completeTag():
				return a, nil
			}
		}
		cmd = a.form.Update(msg)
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
	header, content := a.list.view(a.planningWidth(), a.panelHeight(), !a.preview.focused)
	if w > 0 {
		content = lipgloss.JoinHorizontal(lipgloss.Top, content, " ", a.preview.View())
	}
	return header + "\n" + content + "\n" + a.planningHelp()
}

func (a *App) View() tea.View {
	view := tea.NewView(a.content())
	view.AltScreen = true
	return view
}

func (a *App) content() string {
	if a.dialog != nil {
		return a.dialog.view(a.width, a.height)
	}
	if a.finder != nil {
		return a.finder.view(a.width, a.height)
	}
	if a.width < 32 || a.height < 7 {
		return "Enlarge terminal (32x7)"
	}
	switch a.state {
	case viewList:
		return a.planningView()
	case viewDetail:
		return a.detail.View()
	}
	var bg string
	if a.previousState == viewDetail {
		bg = a.detail.View()
	} else {
		bg = a.planningView()
	}
	switch a.state {
	case viewPicker:
		return a.picker.view(bg, a.width, a.height)
	case viewForm:
		return a.form.ModalView(bg, a.width, a.height)
	case viewHelpOverlay:
		return a.helpOverlay.ModalView(bg, a.width, a.height)
	case viewArchive:
		return a.archiveView(bg)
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
	p := tea.NewProgram(app)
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
