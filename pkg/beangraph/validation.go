package beangraph

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/hamstah/beans/pkg/bean"
	"github.com/hamstah/beans/pkg/beangraph/model"
	"github.com/hamstah/beans/pkg/config"
)

const (
	maxTitleRunes = 1000
	maxBodyBytes  = 1 << 20
)

// A final hyphen can separate the prefix from the generated ID. Double
// hyphens are reserved for the separator between the ID and the slug.
var prefixPattern = regexp.MustCompile(`^[A-Za-z0-9]+(-[A-Za-z0-9]+)*-?$`)

func validateCreate(input model.CreateBeanInput) error {
	if input.Prefix != nil && *input.Prefix != "" && !prefixPattern.MatchString(*input.Prefix) {
		return fmt.Errorf("invalid prefix: use ASCII letters and digits separated by single hyphens, with an optional trailing hyphen")
	}
	return validateFields(&input.Title, input.Status, input.Type, input.Priority, input.Body, input.Tags)
}

func validateUpdate(input model.UpdateBeanInput) error {
	return validateFields(input.Title, input.Status, input.Type, input.Priority, input.Body, input.Tags, input.AddTags, input.RemoveTags)
}

// Check only supplied fields so legacy values don't prevent unrelated edits.
func validateFields(title, status, beanType, priority, body *string, tagLists ...[]string) error {
	if title != nil {
		if strings.TrimSpace(*title) == "" {
			return fmt.Errorf("title cannot be blank")
		}
		if utf8.RuneCountInString(*title) > maxTitleRunes {
			return fmt.Errorf("title must be at most %d characters", maxTitleRunes)
		}
	}

	// The allowed values are built into config, independent of project defaults.
	var cfg config.Config
	if status != nil && !cfg.IsValidStatus(*status) {
		return fmt.Errorf("invalid status %q (must be %s)", *status, cfg.StatusList())
	}
	if beanType != nil && !cfg.IsValidType(*beanType) {
		return fmt.Errorf("invalid type %q (must be %s)", *beanType, cfg.TypeList())
	}
	if priority != nil && !cfg.IsValidPriority(*priority) {
		return fmt.Errorf("invalid priority %q (must be %s)", *priority, cfg.PriorityList())
	}
	for _, tags := range tagLists {
		for _, tag := range tags {
			if err := bean.ValidateTag(tag); err != nil {
				return err
			}
		}
	}
	if body != nil {
		return validateBody(*body)
	}
	return nil
}

// The byte limit applies to the final Markdown, including append separators.
func validateBody(body string) error {
	if len(body) > maxBodyBytes {
		return fmt.Errorf("body must be at most 1 MiB")
	}
	return nil
}
