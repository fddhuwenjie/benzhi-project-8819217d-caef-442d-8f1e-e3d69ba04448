package canceledqueuedcommand_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"firetest-evidence-governance/internal/application"
	"firetest-evidence-governance/internal/archive"
	"firetest-evidence-governance/internal/eventstore"
)

type blockingErrContext struct {
	context.Context
	entered chan struct{}
	release chan struct{}
	once    sync.Once
}

func (c *blockingErrContext) Err() error {
	c.once.Do(func() { close(c.entered) })
	<-c.release
	return nil
}

type queuedCancelContext struct {
	context.Context
	firstDone chan struct{}
	canceled  chan struct{}
	mu        sync.Mutex
	calls     int
}

func (c *queuedCancelContext) Done() <-chan struct{} {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.calls++
	if c.calls == 1 {
		close(c.firstDone)
		return nil
	}
	return c.canceled
}

func (c *queuedCancelContext) Err() error {
	select {
	case <-c.canceled:
		return context.Canceled
	default:
		return nil
	}
}

func TestCanceledQueuedCommandDoesNotCommit(t *testing.T) {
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

	firstCtx := &blockingErrContext{
		Context: context.Background(),
		entered: make(chan struct{}),
		release: make(chan struct{}),
	}
	createDone := make(chan error, 1)
	go func() {
		_, createErr := service.Create(firstCtx,
			application.CommandMeta{RequestID: "create-1", ExpectedRevision: 0, RawPayload: []byte(`{"case_id":"case-context"}`)},
			application.CreateCaseCommand{
				CaseID: "case-context", SpecimenID: "specimen-1", SpecimenSource: "lab",
				MethodVersion: "v1", TargetRatingMinutes: 60, ExecutorID: "executor-1",
				WitnessID: "witness-1", CreatedAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
			})
		createDone <- createErr
	}()
	<-firstCtx.entered

	queuedCtx := &queuedCancelContext{
		Context:   context.Background(),
		firstDone: make(chan struct{}),
		canceled:  make(chan struct{}),
	}
	freezeDone := make(chan error, 1)
	go func() {
		_, freezeErr := service.FreezeBaseline(queuedCtx, "case-context",
			application.CommandMeta{RequestID: "freeze-canceled", ExpectedRevision: 1, RawPayload: []byte(`{}`)})
		freezeDone <- freezeErr
	}()
	<-queuedCtx.firstDone
	close(queuedCtx.canceled)
	if err := <-freezeDone; !errors.Is(err, context.Canceled) {
		t.Fatalf("取消后的调用应返回 context.Canceled，实际为 %v", err)
	}

	close(firstCtx.release)
	if err := <-createDone; err != nil {
		t.Fatalf("首条命令失败: %v", err)
	}
	_, _ = service.FreezeBaseline(context.Background(), "case-context",
		application.CommandMeta{RequestID: "ordering-barrier", ExpectedRevision: 2, RawPayload: []byte(`{}`)})

	view, err := service.Get("case-context")
	if err != nil {
		t.Fatal(err)
	}
	if view.Case.Revision != 1 {
		t.Fatalf("TestCanceledQueuedCommandDoesNotCommit: 调用方已收到取消，但队列命令仍提交，revision=%d status=%s", view.Case.Revision, view.Case.Status)
	}
}
