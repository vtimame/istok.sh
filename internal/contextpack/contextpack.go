// Package contextpack combines project context and the knowledge catalog
// into the package a task claim records in its snapshot.
package contextpack

import (
	"encoding/hex"
	"encoding/json"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"

	projectcontext "github.com/vtimame/istok.sh/internal/context"
	"github.com/vtimame/istok.sh/internal/knowledge"
)

// SchemaVersion 6 dropped the retrieved code (retrieval) and its override.
const SchemaVersion = "6"

type Package struct {
	SchemaVersion string                              `json:"schema_version"`
	ProjectID     string                              `json:"project_id"`
	GeneratedAt   time.Time                           `json:"generated_at"`
	Records       []projectcontext.ContextPackageItem `json:"records"`
	Knowledge     []knowledge.BriefingItem            `json:"knowledge_catalog"`
	Metadata      Metadata                            `json:"metadata"`
}

type BuildOptions struct {
	ContextLimit          int
	ExplicitContextIDs    []string
	LegacyAllContext      bool
	ContextOverrideReason string
}

type Metadata struct {
	ContextOverrideReason string                          `json:"context_override_reason,omitempty"`
	Assembly              projectcontext.AssemblyMetadata `json:"assembly"`
	Knowledge             knowledge.BriefingMetadata      `json:"knowledge"`
}

func (v Metadata) Validate() error {
	contextReason := strings.TrimSpace(v.ContextOverrideReason)
	if v.ContextOverrideReason != contextReason {
		return projectcontext.NewError(projectcontext.CodeInvalid, "context_override_reason must be normalized")
	}
	if err := v.Assembly.Validate(contextReason != ""); err != nil {
		return err
	}

	return nil
}

func (v Package) Validate() error {
	projectID, err := uuid.Parse(v.ProjectID)
	if v.SchemaVersion != SchemaVersion || err != nil || projectID.Version() != 7 || projectID.String() != v.ProjectID || v.GeneratedAt.IsZero() {
		return projectcontext.NewError(projectcontext.CodeInvalid, "context package is invalid")
	}
	if err := v.Metadata.Validate(); err != nil {
		return err
	}
	if v.Metadata.Assembly.SelectedCount != len(v.Records) {
		return projectcontext.NewError(projectcontext.CodeInvalid, "context assembly selected count does not match records")
	}
	emptyKnowledgeMetadata := len(v.Knowledge) == 0 && v.Metadata.Knowledge == (knowledge.BriefingMetadata{})
	usedKnowledgeBytes := 0
	seenKnowledge := make(map[string]bool, len(v.Knowledge))
	for _, item := range v.Knowledge {
		if !projectcontext.IsUUIDv7(item.ID) || seenKnowledge[item.ID] || item.Revision < 1 || !item.Kind.Valid() || strings.TrimSpace(item.Title) == "" || strings.TrimSpace(item.Summary) == "" || len(item.Title) > knowledge.MaxTitleBytes || len(item.Summary) > knowledge.MaxSummaryBytes || len(item.ContentHash) != 64 {
			return projectcontext.NewError(projectcontext.CodeInvalid, "knowledge briefing item is invalid")
		}
		seenKnowledge[item.ID] = true
		if _, err := hex.DecodeString(item.ContentHash); err != nil {
			return projectcontext.NewError(projectcontext.CodeInvalid, "knowledge briefing hash is invalid")
		}
		encoded, _ := json.Marshal(item)
		usedKnowledgeBytes += len(encoded)
	}
	knowledgeMetadata := v.Metadata.Knowledge
	if !emptyKnowledgeMetadata && (knowledgeMetadata.SelectedCount != len(v.Knowledge) || knowledgeMetadata.CandidateCount < knowledgeMetadata.SelectedCount || knowledgeMetadata.SelectedCount > knowledge.BriefingLimit || knowledgeMetadata.BudgetBytes != knowledge.BriefingBudgetBytes || knowledgeMetadata.UsedBytes != usedKnowledgeBytes || knowledgeMetadata.UsedBytes > knowledgeMetadata.BudgetBytes || knowledgeMetadata.Truncated != (knowledgeMetadata.CandidateCount > knowledgeMetadata.SelectedCount)) {
		return projectcontext.NewError(projectcontext.CodeInvalid, "knowledge briefing metadata is invalid")
	}
	for _, record := range v.Records {
		if !record.Delivery.Valid() || math.IsNaN(record.Score) || math.IsInf(record.Score, 0) {
			return projectcontext.NewError(projectcontext.CodeInvalid, "context record selection metadata is invalid")
		}
		if record.Lane != projectcontext.LaneAlways && record.Lane != projectcontext.LaneExplicit && record.Lane != projectcontext.LaneRanked {
			return projectcontext.NewError(projectcontext.CodeInvalid, "context record inclusion lane is invalid")
		}
		if (record.Lane == projectcontext.LaneAlways && record.Delivery != projectcontext.DeliveryAlways) || (record.Lane == projectcontext.LaneRanked && record.Delivery != projectcontext.DeliveryRanked) {
			return projectcontext.NewError(projectcontext.CodeInvalid, "context record delivery does not match its inclusion lane")
		}
		if record.MatchedTerms == nil || record.Reasons == nil {
			return projectcontext.NewError(projectcontext.CodeInvalid, "context record selection metadata must be arrays")
		}
		for _, values := range [][]string{record.MatchedTerms, record.Reasons} {
			for _, value := range values {
				if strings.TrimSpace(value) == "" {
					return projectcontext.NewError(projectcontext.CodeInvalid, "context record selection metadata must not contain blank values")
				}
			}
		}
	}

	return nil
}
