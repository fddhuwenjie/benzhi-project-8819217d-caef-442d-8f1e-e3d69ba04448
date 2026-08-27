package store_close_still_usable

import (
	"testing"
	"time"

	"firetest-evidence-governance/internal/domain"
	"firetest-evidence-governance/internal/eventstore"
)

func TestClosedStoreRejectsFurtherOperations(t *testing.T) {
	const testName = "TestClosedStoreRejectsFurtherOperations"
	store, err := eventstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	event, err := domain.CreateCase(domain.CreateCaseInput{
		CaseID: "closed-store", SpecimenID: "specimen", SpecimenSource: "lab",
		MethodVersion: "v1", TargetRatingMinutes: 30, ExecutorID: "executor",
		WitnessID: "witness", At: time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Commit(eventstore.Commit{CaseID: "closed-store", Events: []domain.Event{event}}); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	if events, err := store.Load("closed-store"); err == nil {
		t.Fatalf("%s: Close 后 Load 仍成功返回 %d 个事件", testName, len(events))
	}
}
