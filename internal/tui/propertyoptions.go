package tui

import (
	"fmt"
	"sort"

	"charm.land/huh/v2"
	"github.com/hamstah/beans/pkg/config"
)

type openStatusPickerMsg struct {
	beanIDs       []string
	beanTitle     string
	currentStatus string
}

type statusSelectedMsg struct {
	beanIDs []string
	status  string
}

type openTypePickerMsg struct {
	beanIDs     []string
	beanTitle   string
	currentType string
}

type typeSelectedMsg struct {
	beanIDs  []string
	beanType string
}

type openPriorityPickerMsg struct {
	beanIDs         []string
	beanTitle       string
	currentPriority string
}

type prioritySelectedMsg struct {
	beanIDs  []string
	priority string
}

type tagWithCount struct {
	tag   string
	count int
}

func propertyOption(name, description string) huh.Option[string] {
	return huh.NewOption(name+" — "+description, name)
}

func statusOptions() []huh.Option[string] {
	options := make([]huh.Option[string], len(config.DefaultStatuses))
	for i, status := range config.DefaultStatuses {
		options[i] = propertyOption(status.Name, status.Description)
	}
	return options
}

func typeOptions() []huh.Option[string] {
	options := make([]huh.Option[string], len(config.DefaultTypes))
	for i, t := range config.DefaultTypes {
		options[i] = huh.NewOption(typeLabel(t.Name, true)+" — "+t.Description, t.Name)
	}
	return options
}

func priorityOptions() []huh.Option[string] {
	options := make([]huh.Option[string], len(config.DefaultPriorities))
	for i, priority := range config.DefaultPriorities {
		options[i] = propertyOption(priority.Name, priority.Description)
	}
	return options
}

func tagOptions(tags []tagWithCount) []huh.Option[string] {
	sort.Slice(tags, func(i, j int) bool {
		if tags[i].count != tags[j].count {
			return tags[i].count > tags[j].count
		}
		return tags[i].tag < tags[j].tag
	})

	options := make([]huh.Option[string], len(tags))
	for i, t := range tags {
		options[i] = huh.NewOption(fmt.Sprintf("%s (%d)", t.tag, t.count), t.tag)
	}
	return options
}
