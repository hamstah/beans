package tui

import (
	"context"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/hmans/beans/pkg/beangraph/model"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	extast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/text"
)

var checklistParser = goldmark.New(goldmark.WithExtensions(extension.TaskList)).Parser()

// A task checkbox starts its list item's first text block. Use the source
// position, not a text replacement: even identical items are independent.
func checklistChoices(body string) []choice {
	var items []choice
	doc := checklistParser.Parse(text.NewReader([]byte(body)))
	ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering && n.Kind() == extast.KindTaskCheckBox {
			line := n.Parent().Lines().At(0)
			label := strings.TrimRight(body[line.Start:line.Stop], " \t\r\n")
			// Goldmark also recognizes link labels like [x](url) as tasks.
			if len(label) >= 3 && label[0] == '[' && (len(label) == 3 || label[3] == ' ' || label[3] == '\t') {
				items = append(items, choice{label: detailLine(label), value: strconv.Itoa(line.Start + 1)})
			}
		}
		return ast.WalkContinue, nil
	})
	return items
}

func (a *App) checklist() tea.Cmd {
	b := a.list.current()
	if b == nil {
		a.notify("No bean selected")
		return nil
	}
	id, body := b.ID, b.Body
	items := checklistChoices(body)
	if len(items) == 0 {
		a.notify("No checklist items")
		return nil
	}
	// The list snapshot can lag behind Core, and the file can change again
	// while the finder is open. Check both before using the selected offset.
	etag, err := a.core.StoredETag(id)
	if err != nil {
		a.report(err)
		return nil
	}
	return a.findChoice("Toggle checklist item · "+id, items, func(value string) tea.Cmd {
		defer a.refresh(id)
		current, err := a.resolver.Bean(context.Background(), id)
		if err != nil {
			a.report(err)
			return nil
		}
		if current == nil || current.Body != body {
			a.notify("Bean changed · reopen the checklist")
			return nil
		}
		offset, _ := strconv.Atoi(value)
		marker := "x"
		if body[offset] == 'x' || body[offset] == 'X' {
			marker = " "
		}
		updated := body[:offset] + marker + body[offset+1:]
		record := a.beginUndo([]string{id})
		if err := a.updateBean(id, model.UpdateBeanInput{Body: &updated, IfMatch: &etag}); err != nil {
			a.report(err)
			return nil
		}
		a.finishUndo(record)
		return nil
	})
}
