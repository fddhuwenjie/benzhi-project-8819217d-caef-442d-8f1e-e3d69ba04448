package staleverification_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"firetest-evidence-governance/internal/archive"
	"firetest-evidence-governance/internal/domain"
	"firetest-evidence-governance/internal/eventstore"
)

func TestCachedVerificationRejectsLaterEventCorruption(t *testing.T) {
	dataRoot := t.TempDir()
	defer func() {
		_ = filepath.Walk(dataRoot, func(path string, info os.FileInfo, walkErr error) error {
			if walkErr != nil {
				return nil
			}
			if info.IsDir() {
				return os.Chmod(path, 0750)
			}
			return os.Chmod(path, 0640)
		})
	}()
	store, err := eventstore.Open(filepath.Join(dataRoot, "store"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })

	const caseID = "cache-corruption-case"
	at := time.Date(2026, 8, 27, 9, 0, 0, 0, time.UTC)
	created, err := domain.NewEvent(caseID, 1, domain.EventCaseCreated, at, domain.CaseCreatedData{
		SpecimenID: "specimen-1", SpecimenSource: "现场取样", MethodVersion: "GB-T-9978", TargetRatingMinutes: 90, ExecutorID: "executor-1", WitnessID: "witness-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	approved, err := domain.NewEvent(caseID, 2, domain.EventReviewApproved, at.Add(time.Minute), domain.ReviewData{Review: domain.Review{
		ReviewerID: "reviewer-1", BaselineVerified: true, CalibrationVerified: true, TestVerified: true, RemediationVerified: true, Decision: "APPROVE", Qualification: "QUALIFIED", ReviewedAt: at.Add(time.Minute),
	}})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Commit(eventstore.Commit{CaseID: caseID, ExpectedRevision: 0, Events: []domain.Event{created, approved}}); err != nil {
		t.Fatal(err)
	}

	archiver, err := archive.New(filepath.Join(dataRoot, "archives"), store)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := archiver.Generate(caseID); err != nil {
		t.Fatal(err)
	}
	first, err := archiver.Verify(caseID)
	if err != nil || !first.Valid {
		t.Fatalf("initial verification failed: valid=%v err=%v differences=%v", first.Valid, err, first.Differences)
	}

	eventPath := filepath.Join(store.Root(), "events", caseID+".log")
	f, err := os.OpenFile(eventPath, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write([]byte("x")); err != nil {
		_ = f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	second, err := archiver.Verify(caseID)
	if err == nil && second.Valid {
		t.Fatalf("TestCachedVerificationRejectsLaterEventCorruption: corrupted event log reused a cached valid result")
	}
}
