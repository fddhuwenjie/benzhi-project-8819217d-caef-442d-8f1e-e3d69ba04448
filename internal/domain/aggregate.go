package domain

import (
	"encoding/json"
	"fmt"
	"sort"
	"time"
)

type Aggregate struct {
	Case                         TestCase               `json:"case"`
	Gate                         *ConditioningGate      `json:"gate,omitempty"`
	Executions                   []TestExecution        `json:"executions"`
	Remediations                 []DeviationRemediation `json:"remediations"`
	Review                       *Review                `json:"review,omitempty"`
	Manifest                     *SealManifest          `json:"manifest,omitempty"`
	PendingDeviations            map[string]bool        `json:"pending_deviations"`
	DeviationImpacts             map[string][]string    `json:"deviation_impacts"`
	BaselineCorrections          []BaselineCorrection   `json:"baseline_corrections"`
	GateHistory                  []ConditioningGate     `json:"gate_history"`
	ActiveSession                *ActiveTestSession     `json:"active_session,omitempty"`
	UsedExecutionIDs             map[string]bool        `json:"used_execution_ids"`
	UsedRemediationIDs           map[string]bool        `json:"used_remediation_ids"`
	EvidenceRevisions            map[string][]uint64    `json:"evidence_revisions"`
	BaselineCorrectionAuthorized bool                   `json:"baseline_correction_authorized"`
}

func NewAggregate() *Aggregate {
	return &Aggregate{PendingDeviations: make(map[string]bool), DeviationImpacts: make(map[string][]string), UsedExecutionIDs: make(map[string]bool), UsedRemediationIDs: make(map[string]bool), EvidenceRevisions: make(map[string][]uint64)}
}

func Replay(events []Event) (*Aggregate, error) {
	a := NewAggregate()
	for i := range events {
		if events[i].Revision != uint64(i+1) {
			return nil, fmt.Errorf("事件修订不连续: want %d got %d", i+1, events[i].Revision)
		}
		if err := a.Apply(events[i]); err != nil {
			return nil, err
		}
	}
	return a, nil
}

func (a *Aggregate) Apply(e Event) error {
	if a.PendingDeviations == nil {
		a.PendingDeviations = make(map[string]bool)
	}
	if a.DeviationImpacts == nil {
		a.DeviationImpacts = make(map[string][]string)
	}
	if a.UsedExecutionIDs == nil {
		a.UsedExecutionIDs = make(map[string]bool)
	}
	if a.UsedRemediationIDs == nil {
		a.UsedRemediationIDs = make(map[string]bool)
	}
	if a.EvidenceRevisions == nil {
		a.EvidenceRevisions = make(map[string][]uint64)
	}
	switch e.Type {
	case EventCaseCreated:
		var d CaseCreatedData
		if err := json.Unmarshal(e.Data, &d); err != nil {
			return err
		}
		a.Case = TestCase{CaseID: e.CaseID, SpecimenID: d.SpecimenID, SpecimenSource: d.SpecimenSource, MethodVersion: d.MethodVersion, TargetRatingMinutes: d.TargetRatingMinutes, ExecutorID: d.ExecutorID, WitnessID: d.WitnessID, Status: StatusDraft, CreatedAt: e.OccurredAt}
	case EventBaselineFrozen:
		a.Case.Status = StatusBaselined
		a.BaselineCorrectionAuthorized = false
		a.EvidenceRevisions["baseline"] = append(a.EvidenceRevisions["baseline"], e.Revision)
	case EventBaselineCorrected:
		var d BaselineCorrectedData
		if err := json.Unmarshal(e.Data, &d); err != nil {
			return err
		}
		for _, change := range d.Changes {
			switch change.Field {
			case "specimen_source":
				a.Case.SpecimenSource, _ = change.NewValue.(string)
			case "method_version":
				a.Case.MethodVersion, _ = change.NewValue.(string)
			case "target_rating_minutes":
				if n, ok := change.NewValue.(float64); ok {
					a.Case.TargetRatingMinutes = int(n)
				}
			}
		}
		a.BaselineCorrections = append(a.BaselineCorrections, BaselineCorrection{Changes: d.Changes, Reason: d.Reason, OperatorID: d.OperatorID, CorrectedAt: e.OccurredAt, Revision: e.Revision})
		a.Gate = nil
		a.GateHistory = nil
		a.Executions = nil
		a.Remediations = nil
		a.Review = nil
		a.ActiveSession = nil
		a.PendingDeviations = make(map[string]bool)
		a.DeviationImpacts = make(map[string][]string)
		a.EvidenceRevisions = map[string][]uint64{"baseline_correction": {e.Revision}}
		a.Case.Status = StatusDraft
	case EventGateEvaluated:
		var d GateEvaluatedData
		if err := json.Unmarshal(e.Data, &d); err != nil {
			return err
		}
		a.Gate = &d.Gate
		a.GateHistory = append(a.GateHistory, d.Gate)
		a.EvidenceRevisions["calibration"] = append(a.EvidenceRevisions["calibration"], e.Revision)
		if len(d.Gate.GateFailures) == 0 {
			a.Case.Status = StatusReady
		}
	case EventTestStarted:
		var d TestStartedData
		if err := json.Unmarshal(e.Data, &d); err != nil {
			return err
		}
		a.ActiveSession = &ActiveTestSession{ExecutionID: d.ExecutionID, OperatorID: d.OperatorID, StartedAt: d.StartedAt.UTC()}
		a.UsedExecutionIDs[d.ExecutionID] = true
		a.Case.Status = StatusRunning
	case EventTestCompleted, EventRetestCompleted:
		var d TestCompletedData
		if err := json.Unmarshal(e.Data, &d); err != nil {
			return err
		}
		a.Executions = append(a.Executions, d.Execution)
		a.UsedExecutionIDs[d.Execution.ExecutionID] = true
		if e.Type == EventTestCompleted {
			a.ActiveSession = nil
			a.EvidenceRevisions["test"] = append(a.EvidenceRevisions["test"], e.Revision)
			for _, code := range d.Execution.DeviationCodes {
				a.PendingDeviations[code] = true
				a.DeviationImpacts[code] = append([]string(nil), d.Execution.DeviationImpacts[code]...)
			}
		}
		if e.Type == EventRetestCompleted {
			a.EvidenceRevisions["retest"] = append(a.EvidenceRevisions["retest"], e.Revision)
			newDeviation := len(d.Execution.DeviationCodes) > 0
			for _, code := range d.Execution.DeviationCodes {
				a.PendingDeviations[code] = true
				a.DeviationImpacts[code] = append([]string(nil), d.Execution.DeviationImpacts[code]...)
			}
			for i := range a.Remediations {
				remediation := &a.Remediations[i]
				if !remediation.Active || remediation.RemediationID != d.Execution.RemediationID || !a.PendingDeviations[remediation.DeviationCode] || newDeviation {
					continue
				}
				covered := true
				for _, criterion := range remediation.RetestCriteria {
					if resultFor(d.Execution, criterion) != "PASS" {
						covered = false
						break
					}
				}
				if covered {
					delete(a.PendingDeviations, remediation.DeviationCode)
					verified := e.OccurredAt
					remediation.VerifiedAt = &verified
				}
			}
		}
		if len(a.PendingDeviations) > 0 {
			a.Case.Status = StatusSuspended
		} else {
			a.Case.Status = StatusTested
		}
	case EventRemediationSubmitted:
		var d RemediationSubmittedData
		if err := json.Unmarshal(e.Data, &d); err != nil {
			return err
		}
		if d.ReplacedRemediationID != "" {
			for i := range a.Remediations {
				if a.Remediations[i].RemediationID == d.ReplacedRemediationID {
					a.Remediations[i].Active = false
				}
			}
		}
		d.Remediation.Active = true
		a.Remediations = append(a.Remediations, d.Remediation)
		a.UsedRemediationIDs[d.Remediation.RemediationID] = true
		a.EvidenceRevisions["remediation"] = append(a.EvidenceRevisions["remediation"], e.Revision)
	case EventReviewReturned:
		var d ReviewData
		if err := json.Unmarshal(e.Data, &d); err != nil {
			return err
		}
		a.Review = &d.Review
		switch d.Review.ReturnStage {
		case "BASELINE":
			a.Case.Status = StatusDraft
			a.BaselineCorrectionAuthorized = true
		case "CALIBRATION":
			a.Case.Status = StatusBaselined
		case "TEST":
			a.Case.Status = StatusReady
		case "REMEDIATION":
			for _, remediation := range a.Remediations {
				a.PendingDeviations[remediation.DeviationCode] = true
			}
			a.Case.Status = StatusSuspended
		default:
			a.Case.Status = StatusTested
		}
	case EventReviewApproved:
		var d ReviewData
		if err := json.Unmarshal(e.Data, &d); err != nil {
			return err
		}
		a.Review = &d.Review
		a.Case.ReviewerID = d.Review.ReviewerID
		a.Case.Status = StatusApproved
	case EventCaseSealed:
		var d SealData
		if err := json.Unmarshal(e.Data, &d); err != nil {
			return err
		}
		a.Manifest = &d.Manifest
		a.Case.Status = StatusSealed
		a.Case.SealedAt = &d.SealedAt
	default:
		return fmt.Errorf("未知事件类型 %q", e.Type)
	}
	a.Case.Revision = e.Revision
	return nil
}

func resultFor(e TestExecution, criterion string) string {
	switch criterion {
	case "integrity":
		return e.IntegrityResult
	case "insulation":
		return e.InsulationResult
	case "loadbearing":
		return e.LoadbearingResult
	}
	return ""
}

func (a *Aggregate) Snapshot() Aggregate {
	c := *a
	c.Executions = append([]TestExecution(nil), a.Executions...)
	c.Remediations = append([]DeviationRemediation(nil), a.Remediations...)
	c.PendingDeviations = map[string]bool{}
	for k, v := range a.PendingDeviations {
		c.PendingDeviations[k] = v
	}
	c.DeviationImpacts = make(map[string][]string, len(a.DeviationImpacts))
	for k, v := range a.DeviationImpacts {
		c.DeviationImpacts[k] = append([]string(nil), v...)
	}
	c.UsedExecutionIDs = make(map[string]bool, len(a.UsedExecutionIDs))
	for k, v := range a.UsedExecutionIDs {
		c.UsedExecutionIDs[k] = v
	}
	c.UsedRemediationIDs = make(map[string]bool, len(a.UsedRemediationIDs))
	for k, v := range a.UsedRemediationIDs {
		c.UsedRemediationIDs[k] = v
	}
	c.EvidenceRevisions = make(map[string][]uint64, len(a.EvidenceRevisions))
	for k, v := range a.EvidenceRevisions {
		c.EvidenceRevisions[k] = append([]uint64(nil), v...)
	}
	return c
}

func (a *Aggregate) PendingList() []string {
	out := make([]string, 0, len(a.PendingDeviations))
	for k := range a.PendingDeviations {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func (a *Aggregate) DeviationClosures() []DeviationClosure {
	codes := map[string]bool{}
	for code := range a.DeviationImpacts {
		codes[code] = true
	}
	for code := range a.PendingDeviations {
		codes[code] = true
	}
	for _, remediation := range a.Remediations {
		codes[remediation.DeviationCode] = true
	}
	ordered := make([]string, 0, len(codes))
	for code := range codes {
		ordered = append(ordered, code)
	}
	sort.Strings(ordered)
	out := make([]DeviationClosure, 0, len(ordered))
	for _, code := range ordered {
		item := DeviationClosure{DeviationCode: code, AffectedCriteria: append([]string(nil), a.DeviationImpacts[code]...), RemediationHistory: []DeviationRemediation{}, MissingCriteria: []string{}}
		for i := range a.Remediations {
			if a.Remediations[i].DeviationCode != code {
				continue
			}
			item.RemediationHistory = append(item.RemediationHistory, a.Remediations[i])
			if a.Remediations[i].Active {
				current := a.Remediations[i]
				item.CurrentRemediation = &current
				item.VerifiedAt = current.VerifiedAt
			}
		}
		if a.PendingDeviations[code] {
			if item.CurrentRemediation != nil {
				item.MissingCriteria = append(item.MissingCriteria, item.CurrentRemediation.RetestCriteria...)
			} else {
				item.MissingCriteria = append(item.MissingCriteria, item.AffectedCriteria...)
			}
		}
		out = append(out, item)
	}
	return out
}

func (a *Aggregate) ensureMutable() error {
	if a.Case.Status == StatusSealed {
		return Fail(ErrSealed, "案件已封存，不允许修改")
	}
	return nil
}

func atOrNow(t time.Time) time.Time {
	if t.IsZero() {
		return time.Now().UTC()
	}
	return t.UTC()
}
