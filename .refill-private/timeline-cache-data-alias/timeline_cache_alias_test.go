package timeline_cache_alias_test

import (
	"bytes"
	"testing"
	"time"

	"firetest-evidence-governance/internal/domain"
	"firetest-evidence-governance/internal/eventstore"
)

func TestTimelineCacheDoesNotExposeEventData(t *testing.T) {
	store, err := eventstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	event, err := domain.CreateCase(domain.CreateCaseInput{
		CaseID: "timeline-alias-case", SpecimenID: "specimen-1",
		SpecimenSource: "lab", MethodVersion: "v1", TargetRatingMinutes: 30,
		ExecutorID: "executor", WitnessID: "witness", At: time.Unix(1700000000, 0),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Commit(eventstore.Commit{CaseID: event.CaseID, Events: []domain.Event{event}}); err != nil {
		t.Fatal(err)
	}

	first, err := store.Timeline(event.CaseID)
	if err != nil {
		t.Fatal(err)
	}
	original := append([]byte(nil), first[0].Data...)
	for i := range first[0].Data {
		first[0].Data[i] = 'x'
	}

	second, err := store.Timeline(event.CaseID)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(second[0].Data, original) {
		t.Fatalf("cached timeline data was changed through caller-owned result: got %q want %q", second[0].Data, original)
	}
}
