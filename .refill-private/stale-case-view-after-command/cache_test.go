package stalecaseviewaftercommand

import (
	"context"
	"testing"
	"time"

	"firetest-evidence-governance/internal/application"
	"firetest-evidence-governance/internal/archive"
	"firetest-evidence-governance/internal/domain"
	"firetest-evidence-governance/internal/eventstore"
)

func TestCaseViewRefreshesAfterSuccessfulCommand(t *testing.T) {
	root := t.TempDir()
	store, err := eventstore.Open(root + "/store")
	if err != nil {
		t.Fatal(err)
	}
	archiver, err := archive.New(root+"/archive", store)
	if err != nil {
		t.Fatal(err)
	}
	service := application.New(store, archiver)
	defer service.Close()

	_, err = service.Create(context.Background(), application.CommandMeta{
		RequestID:        "create-request",
		ExpectedRevision: 0,
		RawPayload:       []byte(`{"case_id":"case-query-cache"}`),
	}, application.CreateCaseCommand{
		CaseID:              "case-query-cache",
		SpecimenID:          "specimen-1",
		SpecimenSource:      "见证取样",
		MethodVersion:       "GB-T-9978.1-2008",
		TargetRatingMinutes: 60,
		ExecutorID:          "executor-1",
		WitnessID:           "witness-1",
		CreatedAt:           time.Date(2026, 8, 27, 9, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatal(err)
	}

	before, err := service.Get("case-query-cache")
	if err != nil {
		t.Fatal(err)
	}
	if before.Case.Revision != 1 || before.Case.Status != domain.StatusDraft {
		t.Fatalf("unexpected initial view: revision=%d status=%s", before.Case.Revision, before.Case.Status)
	}

	_, err = service.FreezeBaseline(context.Background(), "case-query-cache", application.CommandMeta{
		RequestID:        "freeze-request",
		ExpectedRevision: 1,
		RawPayload:       []byte(`{}`),
	})
	if err != nil {
		t.Fatal(err)
	}

	after, err := service.Get("case-query-cache")
	if err != nil {
		t.Fatal(err)
	}
	if after.Case.Revision != 2 || after.Case.Status != domain.StatusBaselined {
		t.Fatalf("successful command must refresh case view: revision=%d status=%s", after.Case.Revision, after.Case.Status)
	}
}
