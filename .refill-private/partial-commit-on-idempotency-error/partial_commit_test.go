package partial_commit_on_idempotency_error

import (
	"encoding/json"
	"testing"
	"time"

	"firetest-evidence-governance/internal/domain"
	"firetest-evidence-governance/internal/eventstore"
)

func TestFailedBatchCommitLeavesNoEvents(t *testing.T) {
	const testName = "TestFailedBatchCommitLeavesNoEvents"
	store, err := eventstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	created, err := domain.CreateCase(domain.CreateCaseInput{
		CaseID: "partial-batch", SpecimenID: "specimen", SpecimenSource: "lab",
		MethodVersion: "v1", TargetRatingMinutes: 30, ExecutorID: "executor", WitnessID: "witness", At: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	a := domain.NewAggregate()
	if err := a.Apply(created); err != nil {
		t.Fatal(err)
	}
	frozen, err := a.FreezeBaseline(now.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	commitErr := store.Commit(eventstore.Commit{
		CaseID: "partial-batch", Events: []domain.Event{created, frozen},
		Idempotency: eventstore.IdempotencyRecord{
			RequestID: "request-1", Fingerprint: "fingerprint", StatusCode: 200,
			Response: json.RawMessage(`{"unterminated"`), Revision: 2,
		},
	})
	if commitErr == nil {
		t.Fatalf("%s: 非法幂等响应应使批提交失败", testName)
	}
	events, loadErr := store.Load("partial-batch")
	if loadErr == nil && len(events) != 0 {
		t.Fatalf("%s: Commit 返回错误后仍留下 %d 个可见事件", testName, len(events))
	}
	if loadErr != nil && !errorsIsNotFound(loadErr) {
		t.Fatal(loadErr)
	}
}

func errorsIsNotFound(err error) bool { return err == eventstore.ErrNotFound }
