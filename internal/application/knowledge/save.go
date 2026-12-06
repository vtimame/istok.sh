package knowledgeapp

import (
	"context"
	"fmt"
	"strings"

	contextmodel "github.com/vtimame/istok.sh/internal/context"
	"github.com/vtimame/istok.sh/internal/knowledge"
)

// SaveInput is knowledge an agent verified and publishes in one step.
type SaveInput struct {
	knowledge.CreateInput

	// Replaces is the current item this one supersedes, empty for new
	// knowledge.
	Replaces string

	// ReviewNote says what the content was checked against; it is recorded
	// as the review.
	ReviewNote string
}

// SaveResult is the published item and the item it replaced, if any.
type SaveResult struct {
	Item       knowledge.Item
	Superseded *knowledge.Item
}

// Save publishes knowledge the way the full lifecycle does, in one call:
// a draft with provenance, the review with its note, promotion to current
// and, with Replaces, superseding the old item. A replacement keeps the old
// item's visibility and sensitivity, and its kind and tags unless given, and
// names the old item in its provenance.
//
// The steps are separate writes. If a later one fails, the error names the
// draft so it can be finished with the lifecycle tools.
func (s *Service) Save(ctx context.Context, input SaveInput, actor contextmodel.ActorSnapshot) (SaveResult, error) {
	if strings.TrimSpace(input.ReviewNote) == "" {
		return SaveResult{}, knowledge.NewError(knowledge.CodeInvalid, "review_note must say what the knowledge was checked against")
	}

	create := input.CreateInput
	var old knowledge.Item
	if input.Replaces != "" {
		var err error
		old, err = s.repository.Get(ctx, input.Replaces)
		if err != nil {
			return SaveResult{}, err
		}
		if old.ProjectID != create.ProjectID {
			return SaveResult{}, knowledge.NewError(knowledge.CodeNotFound, "knowledge item was not found")
		}
		if old.Status != knowledge.StatusCurrent {
			return SaveResult{}, knowledge.NewError(knowledge.CodeInvalid, "only current knowledge can be replaced")
		}

		create.Visibility, create.Sensitivity = old.Visibility, old.Sensitivity
		if create.Kind == "" {
			create.Kind = old.Kind
		}
		if create.Tags == nil {
			create.Tags = old.Tags
		}
		create.Provenance = append(create.Provenance, knowledge.Provenance{Type: knowledge.ProvenanceKnowledge, ID: old.ID, Revision: old.Revision})
	}

	draft, err := s.Distill(ctx, create, actor)
	if err != nil {
		return SaveResult{}, err
	}

	reviewed, err := s.Review(ctx, draft.ID, draft.Revision, input.ReviewNote, actor)
	if err != nil {
		return SaveResult{}, unfinished(draft.ID, "review", err)
	}
	current, err := s.Promote(ctx, reviewed.ID, reviewed.Revision, actor)
	if err != nil {
		return SaveResult{}, unfinished(draft.ID, "promote", err)
	}
	if input.Replaces == "" {
		return SaveResult{Item: current}, nil
	}

	superseded, replacement, err := s.Supersede(ctx, old.ID, old.Revision, current.ID, actor)
	if err != nil {
		return SaveResult{}, unfinished(current.ID, "supersede the replaced item", err)
	}

	return SaveResult{Item: replacement, Superseded: &superseded}, nil
}

func unfinished(id, step string, err error) error {
	return fmt.Errorf("knowledge %s was saved but could not %s: %w", id, step, err)
}
