package application

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"firetest-evidence-governance/internal/archive"
	"firetest-evidence-governance/internal/domain"
	"firetest-evidence-governance/internal/eventstore"
)

type Service struct {
	store           *eventstore.Store
	archiver        *archive.Archiver
	mailboxes       *mailboxManager
	readinessMu     sync.RWMutex
	readinessByCase map[string]domain.ReviewReadiness
}

func New(store *eventstore.Store, archiver *archive.Archiver) *Service {
	return &Service{
		store:           store,
		archiver:        archiver,
		mailboxes:       newMailboxManager(32, 30*time.Second),
		readinessByCase: make(map[string]domain.ReviewReadiness),
	}
}
func (s *Service) Close() { s.mailboxes.close() }

func fingerprint(operation string, payload []byte) string {
	framed := make([]byte, 0, len(operation)+1+len(payload))
	framed = append(framed, operation...)
	framed = append(framed, 0)
	framed = append(framed, payload...)
	sum := sha256.Sum256(framed)
	return hex.EncodeToString(sum[:])
}
func validateMeta(meta CommandMeta) error {
	if meta.RequestID == "" {
		return domain.Fail(domain.ErrInvalidInput, "request_id 必填")
	}
	if len(meta.RequestID) > 128 {
		return domain.Fail(domain.ErrInvalidInput, "request_id 过长")
	}
	return nil
}

func (s *Service) execute(ctx context.Context, caseID string, meta CommandMeta, operation string, statusCode int, mutate func(*domain.Aggregate) (domain.Event, error), message string) (CommandResult, error) {
	if err := validateMeta(meta); err != nil {
		return CommandResult{}, err
	}
	fp := fingerprint(operation, meta.RawPayload)
	return s.mailboxes.submit(ctx, caseID, func() (CommandResult, error) {
		old, err := s.store.Lookup(caseID, meta.RequestID, fp)
		if err != nil {
			return CommandResult{}, err
		}
		if old != nil {
			return CommandResult{StatusCode: old.StatusCode, Revision: old.Revision, Body: append([]byte(nil), old.Response...), Replayed: true}, nil
		}
		events, err := s.store.Load(caseID)
		if err != nil {
			return CommandResult{}, err
		}
		aggregate, err := domain.Replay(events)
		if err != nil {
			return CommandResult{}, err
		}
		if aggregate.Case.Revision != meta.ExpectedRevision {
			return CommandResult{}, domain.Fail(domain.ErrConflict, "expected_revision=%d，当前 revision=%d", meta.ExpectedRevision, aggregate.Case.Revision)
		}
		event, err := mutate(aggregate)
		if err != nil {
			return CommandResult{}, err
		}
		if err = aggregate.Apply(event); err != nil {
			return CommandResult{}, err
		}
		env := ResultEnvelope{CaseID: caseID, Status: aggregate.Case.Status, Revision: aggregate.Case.Revision, Message: message}
		body, _ := json.Marshal(env)
		idem := eventstore.IdempotencyRecord{RequestID: meta.RequestID, Fingerprint: fp, StatusCode: statusCode, Response: body, Revision: event.Revision, StoredAt: time.Now().UTC()}
		err = s.store.Commit(eventstore.Commit{CaseID: caseID, ExpectedRevision: meta.ExpectedRevision, Events: []domain.Event{event}, Idempotency: idem})
		if errors.Is(err, eventstore.ErrRevisionConflict) {
			return CommandResult{}, domain.Fail(domain.ErrConflict, "案件修订已变化")
		}
		if err != nil {
			return CommandResult{}, err
		}
		return CommandResult{StatusCode: statusCode, Revision: event.Revision, Body: body}, nil
	})
}

func (s *Service) Create(ctx context.Context, meta CommandMeta, c CreateCaseCommand) (CommandResult, error) {
	if err := validateMeta(meta); err != nil {
		return CommandResult{}, err
	}
	fp := fingerprint("case.create", meta.RawPayload)
	return s.mailboxes.submit(ctx, c.CaseID, func() (CommandResult, error) {
		old, err := s.store.Lookup(c.CaseID, meta.RequestID, fp)
		if err != nil {
			return CommandResult{}, err
		}
		if old != nil {
			return CommandResult{StatusCode: old.StatusCode, Revision: old.Revision, Body: old.Response, Replayed: true}, nil
		}
		if meta.ExpectedRevision != 0 {
			return CommandResult{}, domain.Fail(domain.ErrConflict, "创建案件的 expected_revision 必须为 0")
		}
		if _, err = s.store.Load(c.CaseID); err == nil {
			return CommandResult{}, domain.Fail(domain.ErrConflict, "案件已存在")
		}
		if !errors.Is(err, eventstore.ErrNotFound) {
			return CommandResult{}, err
		}
		event, err := domain.CreateCase(domain.CreateCaseInput{CaseID: c.CaseID, SpecimenID: c.SpecimenID, SpecimenSource: c.SpecimenSource, MethodVersion: c.MethodVersion, TargetRatingMinutes: c.TargetRatingMinutes, ExecutorID: c.ExecutorID, WitnessID: c.WitnessID, At: c.CreatedAt})
		if err != nil {
			return CommandResult{}, err
		}
		env := ResultEnvelope{CaseID: c.CaseID, Status: domain.StatusDraft, Revision: 1, Message: "案件已创建"}
		body, _ := json.Marshal(env)
		idem := eventstore.IdempotencyRecord{RequestID: meta.RequestID, Fingerprint: fp, StatusCode: 201, Response: body, Revision: 1, StoredAt: time.Now().UTC()}
		if err = s.store.Commit(eventstore.Commit{CaseID: c.CaseID, ExpectedRevision: 0, Events: []domain.Event{event}, Idempotency: idem}); err != nil {
			return CommandResult{}, fmt.Errorf("保存案件: %w", err)
		}
		return CommandResult{StatusCode: 201, Revision: 1, Body: body}, nil
	})
}
