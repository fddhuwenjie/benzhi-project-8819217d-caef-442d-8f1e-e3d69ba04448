package application

import (
	"firetest-evidence-governance/internal/domain"
	"firetest-evidence-governance/internal/eventstore"
)

func (s *Service) Get(caseID string) (CaseView, error) {
	events, err := s.store.Load(caseID)
	if err != nil {
		return CaseView{}, err
	}
	a, err := domain.Replay(events)
	if err != nil {
		return CaseView{}, err
	}
	var last *domain.TestExecution
	if len(a.Executions) > 0 {
		execution := a.Executions[len(a.Executions)-1]
		last = &execution
	}
	return CaseView{Case: a.Case, Gate: a.Gate, Executions: a.Executions, Remediations: a.Remediations, Review: a.Review, Manifest: a.Manifest, PendingDeviations: a.PendingList(), DeviationImpacts: a.DeviationImpacts, BaselineCorrections: a.BaselineCorrections, GateHistory: a.GateHistory, ActiveSession: a.ActiveSession, LastCompletedExecution: last, Deviations: a.DeviationClosures()}, nil
}
func (s *Service) ReviewReadiness(caseID, reviewerID string) (domain.ReviewReadiness, error) {
	events, err := s.store.Load(caseID)
	if err != nil {
		return domain.ReviewReadiness{}, err
	}
	a, err := domain.Replay(events)
	if err != nil {
		return domain.ReviewReadiness{}, err
	}
	s.readinessMu.RLock()
	cached, ok := s.readinessByCase[caseID]
	s.readinessMu.RUnlock()
	if ok && cached.Revision == a.Case.Revision {
		return cached, nil
	}
	readiness, err := a.ReviewReadiness(reviewerID)
	if err != nil {
		return domain.ReviewReadiness{}, err
	}
	s.readinessMu.Lock()
	s.readinessByCase[caseID] = readiness
	s.readinessMu.Unlock()
	return readiness, nil
}
func (s *Service) Timeline(caseID string) ([]eventstore.TimelineItem, error) {
	return s.store.Timeline(caseID)
}
func (s *Service) Verify(caseID string) (archiveVerification, error) {
	v, err := s.archiver.Verify(caseID)
	if err != nil {
		return archiveVerification{}, err
	}
	return archiveVerification{CaseID: v.CaseID, Valid: v.Valid, CanonicalDigest: v.CanonicalDigest, Differences: v.Differences}, nil
}

type archiveVerification struct {
	CaseID          string   `json:"case_id"`
	Valid           bool     `json:"valid"`
	CanonicalDigest string   `json:"canonical_digest"`
	Differences     []string `json:"differences"`
}
