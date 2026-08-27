package orphan_idempotency_replay

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"firetest-evidence-governance/internal/application"
	"firetest-evidence-governance/internal/archive"
	"firetest-evidence-governance/internal/eventstore"
)

func TestOrphanIdempotencyRecordCannotReplaySuccess(t *testing.T) {
	const testName = "TestOrphanIdempotencyRecordCannotReplaySuccess"
	root := t.TempDir()
	store, err := eventstore.Open(filepath.Join(root, "store"))
	if err != nil {
		t.Fatal(err)
	}
	archiver, err := archive.New(filepath.Join(root, "archives"), store)
	if err != nil {
		t.Fatal(err)
	}
	service := application.New(store, archiver)
	defer service.Close()
	meta := application.CommandMeta{RequestID: "request-1", ExpectedRevision: 0, RawPayload: []byte(`{"case_id":"orphan-cache"}`)}
	command := application.CreateCaseCommand{
		CaseID: "orphan-cache", SpecimenID: "specimen", SpecimenSource: "lab",
		MethodVersion: "v1", TargetRatingMinutes: 30, ExecutorID: "executor", WitnessID: "witness",
	}
	if _, err := service.Create(context.Background(), meta, command); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(store.Root(), "events", "orphan-cache.log")); err != nil {
		t.Fatal(err)
	}
	result, retryErr := service.Create(context.Background(), meta, command)
	if retryErr == nil && result.Replayed {
		_, getErr := service.Get("orphan-cache")
		if errors.Is(getErr, eventstore.ErrNotFound) {
			t.Fatalf("%s: 事件源已丢失，但派生幂等索引仍回放了成功响应", testName)
		}
	}
}
