package contextpack

import (
	"context"
	"strings"
	"time"

	contextapp "github.com/vtimame/istok.sh/internal/application/context"
	contextdomain "github.com/vtimame/istok.sh/internal/context"
	contextpack "github.com/vtimame/istok.sh/internal/contextpack"
	"github.com/vtimame/istok.sh/internal/knowledge"
	"github.com/vtimame/istok.sh/internal/task"
)

type KnowledgeCatalog interface {
	Catalog(context.Context, string, knowledge.CatalogOptions) ([]knowledge.CatalogItem, error)
}

// Service builds the context package of a task: project context selected for
// the task and the catalog of current knowledge.
type Service struct {
	contexts  *contextapp.Service
	knowledge KnowledgeCatalog
	now       func() time.Time
}

func NewService(contexts *contextapp.Service, catalog KnowledgeCatalog) *Service {
	return &Service{contexts: contexts, knowledge: catalog, now: time.Now}
}

func (s *Service) BuildForTask(ctx context.Context, value task.Task, options contextpack.BuildOptions) (contextpack.Package, error) {
	options.ContextOverrideReason = strings.TrimSpace(options.ContextOverrideReason)
	if options.ContextLimit < 0 {
		return contextpack.Package{}, contextdomain.NewError(contextdomain.CodeInvalid, "context limit must be non-negative")
	}
	if !options.LegacyAllContext && options.ContextLimit > contextdomain.DefaultAbsoluteDurableItems {
		return contextpack.Package{}, contextdomain.NewError(contextdomain.CodeInvalid, "context limit must not exceed the absolute durable item limit of %d", contextdomain.DefaultAbsoluteDurableItems)
	}
	if options.LegacyAllContext != (options.ContextOverrideReason != "") {
		return contextpack.Package{}, contextdomain.NewError(contextdomain.CodeInvalid, "all_context and context_override_reason must be set together")
	}

	selectionOptions := contextdomain.DefaultSelectionOptions()
	if options.ContextLimit > 0 {
		selectionOptions.MaxDurableItems = options.ContextLimit
		selectionOptions.ExpandAlwaysItems = false
		selectionOptions.ItemBudgetReason = contextdomain.ItemBudgetReasonExplicit
	}
	if options.LegacyAllContext {
		const practicallyUnlimited = int(^uint(0) >> 2)
		selectionOptions.MaxDurableBytes = practicallyUnlimited
		selectionOptions.MaxDurableItems = practicallyUnlimited
		selectionOptions.AbsoluteMaxItems = practicallyUnlimited
		selectionOptions.MaxRecordBytes = practicallyUnlimited
		selectionOptions.ExpandAlwaysItems = false
		selectionOptions.ItemBudgetReason = contextdomain.ItemBudgetReasonLegacyAll
		selectionOptions.IncludeAll = true
	}
	records, assembly, err := s.contexts.BuildTaskPackage(ctx, value.ProjectID, contextdomain.TaskContextQuery{
		Title:              value.Title,
		Description:        value.Description,
		AcceptanceCriteria: value.AcceptanceCriteria,
		Notes:              value.Notes,
		ExplicitRecordIDs:  append([]string{}, options.ExplicitContextIDs...),
	}, selectionOptions)
	if err != nil {
		return contextpack.Package{}, err
	}
	if options.LegacyAllContext {
		assembly.TotalBudgetBytes = int(^uint(0) >> 2)
		assembly.Warnings = append(assembly.Warnings, "bounded durable context disabled by audited legacy all-context override")
	}
	result := contextpack.Package{SchemaVersion: contextpack.SchemaVersion, ProjectID: value.ProjectID, Records: append([]contextdomain.ContextPackageItem{}, records.Records...), Knowledge: []knowledge.BriefingItem{}, Metadata: contextpack.Metadata{ContextOverrideReason: options.ContextOverrideReason, Assembly: assembly}}
	if s.knowledge != nil {
		catalog, err := s.knowledge.Catalog(ctx, value.ProjectID, knowledge.CatalogOptions{Statuses: []knowledge.Status{knowledge.StatusCurrent}, Limit: knowledge.MaxCatalogLimit})
		if err != nil {
			return contextpack.Package{}, err
		}
		result.Knowledge, result.Metadata.Knowledge = knowledge.BuildBriefing(catalog)
	} else {
		_, result.Metadata.Knowledge = knowledge.BuildBriefing(nil)
	}
	result.GeneratedAt = s.now().UTC()

	return result, result.Validate()
}
