package eventstore

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"firetest-evidence-governance/internal/domain"
)

func TestCommitReloadAndIdempotency(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	event, err := domain.CreateCase(domain.CreateCaseInput{CaseID: "case-1", SpecimenID: "s", SpecimenSource: "lab", MethodVersion: "v1", TargetRatingMinutes: 30, ExecutorID: "e", WitnessID: "w", At: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	response := json.RawMessage(`{"revision":1}`)
	record := IdempotencyRecord{RequestID: "req-1", Fingerprint: "fp", StatusCode: 201, Response: response, Revision: 1}
	if err := s.Commit(Commit{CaseID: "case-1", ExpectedRevision: 0, Events: []domain.Event{event}, Idempotency: record}); err != nil {
		t.Fatal(err)
	}
	events, err := s.Load("case-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].Digest == "" {
		t.Fatalf("bad events: %#v", events)
	}
	found, err := s.Lookup("case-1", "req-1", "fp")
	if err != nil || found == nil {
		t.Fatalf("lookup: %#v %v", found, err)
	}
	if _, err = s.Lookup("case-1", "req-1", "different"); err != ErrIdempotencyConflict {
		t.Fatalf("want idempotency conflict, got %v", err)
	}
}

func TestDetectsTruncatedTail(t *testing.T) {
	root := t.TempDir()
	s, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	event, _ := domain.CreateCase(domain.CreateCaseInput{CaseID: "case-x", SpecimenID: "s", SpecimenSource: "lab", MethodVersion: "v", TargetRatingMinutes: 30, ExecutorID: "e", WitnessID: "w", At: time.Now()})
	if err = s.Commit(Commit{CaseID: "case-x", Events: []domain.Event{event}}); err != nil {
		t.Fatal(err)
	}
	path := s.eventPath("case-x")
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.Write([]byte("00000020:")); err != nil {
		t.Fatal(err)
	}
	f.Close()
	if _, err = s.Load("case-x"); err == nil {
		t.Fatal("expected truncated record error")
	}
}
