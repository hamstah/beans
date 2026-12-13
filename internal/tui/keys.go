package tui

import "charm.land/bubbles/v2/key"

func binding(keys, desc string, aliases ...string) key.Binding {
	if len(aliases) == 0 {
		aliases = []string{keys}
	}
	return key.NewBinding(key.WithKeys(aliases...), key.WithHelp(keys, desc))
}

var (
	findParentKey        = binding("ctrl+p", "find parent")
	descriptionEditorKey = binding("ctrl+e", "editor")

	viewsKey             = binding("1/2/3", "tree / backlog / board", "1", "2", "3")
	moveKey              = binding("j/k", "navigate", "j", "k", "down", "up")
	columnKey            = binding("h/l", "column", "h", "l", "left", "right")
	branchKey            = binding("h/l", "collapse / expand", "h", "l", "left", "right")
	foldKey              = binding("z", "toggle branch")
	pageKey              = binding("pgup/dn", "page", "pgup", "pgdown", "ctrl+f", "ctrl+b")
	endsKey              = binding("gg/G", "first / last", "g", "G", "home", "end")
	shiftKey             = binding("H/L", "move column", "H", "L")
	reorderKey           = binding("J/K", "reorder", "J", "K")
	filterKey            = binding("/", "filter")
	tagKey               = binding("g t", "choose tag")
	openKey              = binding("enter", "open")
	createKey            = binding("c/C", "create/child", "c", "C")
	editKey              = binding("E", "form")
	saveKey              = binding("ctrl+s", "save form")
	todoKey              = binding("ctrl+t", "create todo")
	highlightedParentKey = binding("alt+p", "use highlighted parent")
	editorKey            = binding("e", "editor")
	markKey              = binding("space", "mark")
	statusKey            = binding("s", "status")
	typeKey              = binding("t", "type")
	priorityKey          = binding("P", "priority")
	parentKey            = binding("p", "parent")
	blockingKey          = binding("b", "blocking")
	copyKey              = binding("y", "copy ID")
	archiveKey           = binding("a", "archive")
	archiveAllKey        = binding("ctrl+a", "archive matching completed or scrapped")
	archivesKey          = binding("A", "toggle archive")
	previewKey           = binding("v", "preview")
	resizeKey            = binding("[ ]", "resize preview", "[", "]")
	focusKey             = binding("tab", "focus preview")
	scrollKey            = binding("j/k", "scroll", "j", "k", "up", "down")
	linksKey             = binding("tab", "links / description")
	followKey            = binding("enter", "follow link")
	backKey              = binding("esc", "back", "esc", "backspace")
	clearKey             = binding("esc", "clear", "esc", "backspace")
	cancelKey            = binding("esc", "cancel")
	applyKey             = binding("enter", "apply")
	helpKey              = binding("?", "help")
	quitKey              = binding("q", "quit")

	treeHints       = []key.Binding{branchKey, openKey, filterKey, helpKey, createKey, editKey, editorKey, markKey, archiveKey, previewKey, quitKey}
	backlogHints    = []key.Binding{columnKey, foldKey, helpKey, shiftKey, reorderKey, filterKey, openKey, createKey, editKey, quitKey}
	boardHints      = []key.Binding{columnKey, moveKey, helpKey, shiftKey, reorderKey, filterKey, openKey, createKey, editKey, quitKey}
	markedHints     = []key.Binding{clearKey, statusKey, typeKey, priorityKey, parentKey, tagsKey, archiveKey, copyKey, helpKey}
	previewHints    = []key.Binding{scrollKey, backKey, checklistKey, resizeKey, openKey, helpKey}
	filterHints     = []key.Binding{applyKey, cancelKey}
	createHints     = []key.Binding{binding("ctrl+s", "save"), binding("ctrl+t", "todo"), binding("alt+p", "parent"), binding("ctrl+n", "another"), findParentKey, descriptionEditorKey, binding("esc", "keep draft")}
	formHints       = []key.Binding{binding("ctrl+s", "save"), cancelKey, binding("tab", "next"), binding("shift+tab", "back"), binding("←/→", "choose")}
	pickerHints     = []key.Binding{binding("enter", "select"), filterKey, cancelKey, moveKey}
	blockingHints   = []key.Binding{binding("space", "toggle"), applyKey, filterKey, cancelKey, moveKey}
	archiveHints    = []key.Binding{binding("y", "archive"), binding("n/esc", "cancel"), binding("←/→", "choose"), applyKey}
	linkHints       = []key.Binding{backKey, linksKey, followKey, filterKey, editKey, archiveKey, helpKey, editorKey, blockingKey, parentKey, priorityKey, statusKey, typeKey, copyKey, quitKey}
	bodyHints       = []key.Binding{backKey, scrollKey, editKey, archiveKey, helpKey, editorKey, blockingKey, parentKey, priorityKey, statusKey, typeKey, copyKey, quitKey}
	linkedBodyHints = append([]key.Binding{linksKey}, bodyHints...)
	closeHints      = []key.Binding{binding("?/esc", "close", "?", "esc"), scrollKey}
)
