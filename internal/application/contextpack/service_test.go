package contextpack

import (
	"context"
	"strings"
	"testing"
	"time"

	contextapp "github.com/vtimame/istok.sh/internal/application/context"
	contextmodel "github.com/vtimame/istok.sh/internal/context"
	contextpack "github.com/vtimame/istok.sh/internal/contextpack"
	"github.com/vtimame/istok.sh/internal/task"
)

type contextRepository struct {
	values []contextmodel.ProjectContextRecord
}

func (r *contextRepository) Create(context.Context, contextmodel.CreateInput, contextmodel.ActorSnapshot) (contextmodel.ProjectContextRecord, error) {
	return contextmodel.ProjectContextRecord{}, nil
}
func (r *contextRepository) Get(context.Context, string, bool) (contextmodel.ProjectContextRecord, error) {
	return contextmodel.ProjectContextRecord{}, nil
}
func (r *contextRepository) Update(context.Context, string, int64, contextmodel.Patch, contextmodel.ActorSnapshot) (contextmodel.ProjectContextRecord, error) {
	return contextmodel.ProjectContextRecord{}, nil
}
func (r *contextRepository) Archive(context.Context, string, int64, contextmodel.ActorSnapshot) (contextmodel.ProjectContextRecord, error) {
	return contextmodel.ProjectContextRecord{}, nil
}
func (r *contextRepository) Restore(context.Context, string, int64, contextmodel.ActorSnapshot) (contextmodel.ProjectContextRecord, error) {
	return contextmodel.ProjectContextRecord{}, nil
}
func (r *contextRepository) List(context.Context, string, contextmodel.ListOptions) ([]contextmodel.ProjectContextRecord, error) {
	return r.values, nil
}
func (r *contextRepository) Search(context.Context, string, contextmodel.SearchOptions) ([]contextmodel.ProjectContextRecord, error) {
	return nil, nil
}
func (r *contextRepository) Events(context.Context, string) ([]contextmodel.ContextEvent, error) {
	return nil, nil
}

func TestBuildForTaskSelectsContextWithoutCode(t *testing.T) {
	projectID := testID(t)
	contexts := contextapp.NewService(&contextRepository{values: []contextmodel.ProjectContextRecord{{ID: testID(t), ProjectID: projectID, Revision: 1, Kind: contextmodel.KindNote, Title: "note", Source: contextmodel.SourceUser, Visibility: contextmodel.VisibilityShared, Sensitivity: contextmodel.SensitivityNormal}}})
	service := NewService(contexts, nil)
	now := time.Date(2026, 8, 17, 12, 0, 0, 0, time.FixedZone("x", 3600))
	service.now = func() time.Time { return now }
	value := task.Task{ID: testID(t), ProjectID: projectID, Title: "note", Description: "Description"}

	got, err := service.BuildForTask(context.Background(), value, contextpack.BuildOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Records) != 1 || got.Metadata.Assembly.Usage.TotalBytes != got.Metadata.Assembly.Usage.DurableBytes {
		t.Fatalf("package = %#v", got)
	}
	if !got.GeneratedAt.Equal(now.UTC()) {
		t.Fatalf("generated_at = %s", got.GeneratedAt)
	}
}

func TestBuildForTaskAuditedAllContextSupportsLegacyOversizePackage(t *testing.T) {
	projectID := testID(t)
	values := make([]contextmodel.ProjectContextRecord, 0, 6)
	for index := 0; index < 6; index++ {
		values = append(values, contextmodel.ProjectContextRecord{
			ID: testID(t), ProjectID: projectID, Revision: 1, Kind: contextmodel.KindNote,
			Title: "legacy record", Body: strings.Repeat("x", 10*1024), Tags: []string{},
			Source: contextmodel.SourceUser, Visibility: contextmodel.VisibilityShared,
			Sensitivity: contextmodel.SensitivityNormal, Delivery: contextmodel.DeliveryManual,
		})
	}
	service := NewService(
		contextapp.NewService(&contextRepository{values: values}),
		nil,
	)

	got, err := service.BuildForTask(context.Background(), task.Task{ID: testID(t), ProjectID: projectID}, contextpack.BuildOptions{
		LegacyAllContext: true, ContextOverrideReason: "migration audit",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Records) != len(values) || got.Metadata.Assembly.Usage.TotalBytes <= contextmodel.DefaultTotalBudgetBytes || got.Metadata.ContextOverrideReason != "migration audit" {
		t.Fatalf("legacy all-context package = %#v", got)
	}
}

func testID(t *testing.T) string {
	t.Helper()
	value, err := contextmodel.NewID()
	if err != nil {
		t.Fatal(err)
	}
	return value
}
