package application

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"firetest-evidence-governance/internal/domain"
	"firetest-evidence-governance/internal/eventstore"
)

func (s *Service) Seal(ctx context.Context, caseID string, meta CommandMeta) (CommandResult, error) {
	if err := validateMeta(meta); err != nil {
		return CommandResult{}, err
	}
	fp := fingerprint("case.seal", meta.RawPayload)
	return s.mailboxes.submit(ctx, caseID, func() (CommandResult, error) {
		old, err := s.store.Lookup(caseID, meta.RequestID, fp)
		if err != nil {
			return CommandResult{}, err
		}
		if old != nil {
			return CommandResult{StatusCode: old.StatusCode, Revision: old.Revision, Body: old.Response, Replayed: true}, nil
		}
		events, err := s.store.Load(caseID)
		if err != nil {
			return CommandResult{}, err
		}
		a, err := domain.Replay(events)
		if err != nil {
			return CommandResult{}, err
		}
		if a.Case.Revision != meta.ExpectedRevision {
			return CommandResult{}, domain.Fail(domain.ErrConflict, "expected_revision=%d，当前 revision=%d", meta.ExpectedRevision, a.Case.Revision)
		}
		if a.Case.Status != domain.StatusApproved {
			return CommandResult{}, domain.Fail(domain.ErrInvalidState, "仅 APPROVED 案件可封存")
		}
		manifest, err := s.archiver.Generate(caseID)
		if err != nil {
			return CommandResult{}, err
		}
		verification, err := s.archiver.Verify(caseID)
		if err != nil {
			return CommandResult{}, err
		}
		if !verification.Valid {
			return CommandResult{}, domain.Fail(domain.ErrInvalidInput, "证据包回读验证失败")
		}
		event, err := a.Seal(manifest, time.Now().UTC())
		if err != nil {
			return CommandResult{}, err
		}
		if err = a.Apply(event); err != nil {
			return CommandResult{}, err
		}
		env := ResultEnvelope{CaseID: caseID, Status: a.Case.Status, Revision: a.Case.Revision, Message: "案件已封存", Manifest: &manifest}
		body, _ := json.Marshal(env)
		idem := eventstore.IdempotencyRecord{RequestID: meta.RequestID, Fingerprint: fp, StatusCode: 200, Response: body, Revision: event.Revision, StoredAt: time.Now().UTC()}
		err = s.store.Commit(eventstore.Commit{CaseID: caseID, ExpectedRevision: meta.ExpectedRevision, Events: []domain.Event{event}, Idempotency: idem})
		if errors.Is(err, eventstore.ErrRevisionConflict) {
			return CommandResult{}, domain.Fail(domain.ErrConflict, "案件修订已变化")
		}
		if err != nil {
			return CommandResult{}, err
		}
		return CommandResult{StatusCode: 200, Revision: event.Revision, Body: body}, nil
	})
}
