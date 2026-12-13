package beangraph

import (
	"context"
	"fmt"
	"strings"

	"github.com/hamstah/beans/pkg/bean"
	"github.com/hamstah/beans/pkg/beancore"
	"github.com/hamstah/beans/pkg/beangraph/model"
)

// CreateBean creates a new bean from the given input.
func (r *CoreResolver) CreateBean(ctx context.Context, input model.CreateBeanInput) (*bean.Bean, error) {
	if err := validateCreate(input); err != nil {
		return nil, err
	}
	b := &bean.Bean{
		Slug: bean.Slugify(input.Title), Title: input.Title,
		Type: "task", Status: "todo", Priority: "normal", Tags: input.Tags,
	}
	if input.Type != nil {
		b.Type = *input.Type
	}
	if input.Status != nil {
		b.Status = *input.Status
	}
	if input.Priority != nil {
		b.Priority = *input.Priority
	}
	if input.Body != nil {
		b.Body = *input.Body
	}
	if input.Prefix != nil && *input.Prefix != "" {
		length := 4
		if cfg := r.Core.Config(); cfg != nil && cfg.Beans.IDLength > 0 {
			length = cfg.Beans.IDLength
		}
		id, err := bean.NewID(*input.Prefix, length)
		if err != nil {
			return nil, fmt.Errorf("generating bean ID: %w", err)
		}
		b.ID = id
	}
	links := beancore.LinkChanges{Parent: input.Parent, AddBlocking: input.Blocking, AddBlockedBy: input.BlockedBy}
	if err := r.Core.Create(b, beancore.WithLinks(links)); err != nil {
		return nil, err
	}
	return b, nil
}

// ClaimBean starts a ready bean. Only an omitted ID requests queue selection.
func (r *CoreResolver) ClaimBean(ctx context.Context, id, ifMatch *string) (*bean.Bean, error) {
	if id != nil && strings.TrimSpace(*id) == "" {
		return nil, fmt.Errorf("bean ID cannot be blank")
	}
	return r.Core.Claim(ctx, id, ifMatch)
}

// UpdateBean applies scalar fields, body edits and relationships as one mutation.
func (r *CoreResolver) UpdateBean(ctx context.Context, id string, input model.UpdateBeanInput, opts ...beancore.UpdateOption) (*bean.Bean, error) {
	if input.Body != nil && input.BodyMod != nil {
		return nil, fmt.Errorf("cannot specify both body and bodyMod")
	}
	if input.Tags != nil && (input.AddTags != nil || input.RemoveTags != nil) {
		return nil, fmt.Errorf("cannot specify both tags and addTags/removeTags")
	}
	if err := validateUpdate(input); err != nil {
		return nil, err
	}
	links := beancore.LinkChanges{
		Parent:      input.Parent,
		AddBlocking: input.AddBlocking, RemoveBlocking: input.RemoveBlocking,
		AddBlockedBy: input.AddBlockedBy, RemoveBlockedBy: input.RemoveBlockedBy,
	}
	opts = append(opts, beancore.WithLinks(links))
	return r.Core.Edit(id, input.IfMatch, func(b *bean.Bean) error {
		if input.Title != nil {
			b.Title = *input.Title
		}
		if input.Status != nil {
			b.Status = *input.Status
		}
		if input.Type != nil {
			b.Type = *input.Type
		}
		if input.Priority != nil {
			b.Priority = *input.Priority
		}
		if input.Order != nil {
			b.Order = *input.Order
		}
		if input.Tags != nil {
			b.Tags = input.Tags
		}
		for _, tag := range input.AddTags {
			if err := b.AddTag(tag); err != nil {
				return err
			}
		}
		for _, tag := range input.RemoveTags {
			b.RemoveTag(tag)
		}
		if input.Body != nil {
			b.Body = *input.Body
		}
		if mod := input.BodyMod; mod != nil {
			for i, op := range mod.Replace {
				body, err := bean.ReplaceOnce(b.Body, op.Old, op.New)
				if err != nil {
					return fmt.Errorf("replacement %d failed: %w", i, err)
				}
				b.Body = body
			}
			if mod.Append != nil && *mod.Append != "" {
				b.Body = bean.AppendWithSeparator(b.Body, *mod.Append)
			}
			return validateBody(b.Body)
		}
		return nil
	}, opts...)
}

// DeleteBean removes a bean and its incoming links.
func (r *CoreResolver) DeleteBean(ctx context.Context, id string) (bool, error) {
	err := r.Core.DeleteWithLinks(id)
	return err == nil, err
}

// SetParent sets or clears the parent of a bean.
func (r *CoreResolver) SetParent(ctx context.Context, id string, parentID *string, ifMatch *string) (*bean.Bean, error) {
	if parentID == nil {
		parentID = new(string)
	}
	return r.UpdateBean(ctx, id, model.UpdateBeanInput{Parent: parentID, IfMatch: ifMatch})
}

// AddBlocking adds a blocking relationship.
func (r *CoreResolver) AddBlocking(ctx context.Context, id string, targetID string, ifMatch *string) (*bean.Bean, error) {
	return r.UpdateBean(ctx, id, model.UpdateBeanInput{AddBlocking: []string{targetID}, IfMatch: ifMatch})
}

// RemoveBlocking removes a blocking relationship.
func (r *CoreResolver) RemoveBlocking(ctx context.Context, id string, targetID string, ifMatch *string) (*bean.Bean, error) {
	return r.UpdateBean(ctx, id, model.UpdateBeanInput{RemoveBlocking: []string{targetID}, IfMatch: ifMatch})
}

// AddBlockedBy adds a blocked-by relationship.
func (r *CoreResolver) AddBlockedBy(ctx context.Context, id string, targetID string, ifMatch *string) (*bean.Bean, error) {
	return r.UpdateBean(ctx, id, model.UpdateBeanInput{AddBlockedBy: []string{targetID}, IfMatch: ifMatch})
}

// RemoveBlockedBy removes a blocked-by relationship.
func (r *CoreResolver) RemoveBlockedBy(ctx context.Context, id string, targetID string, ifMatch *string) (*bean.Bean, error) {
	return r.UpdateBean(ctx, id, model.UpdateBeanInput{RemoveBlockedBy: []string{targetID}, IfMatch: ifMatch})
}

// ArchiveBean archives a bean.
func (r *CoreResolver) ArchiveBean(ctx context.Context, id string) (bool, error) {
	err := r.Core.Archive(id)
	return err == nil, err
}
