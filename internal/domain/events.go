package domain

import (
	"encoding/json"
	"time"
)

const (
	EventCaseCreated          = "case.created"
	EventBaselineFrozen       = "baseline.frozen"
	EventBaselineCorrected    = "baseline.corrected"
	EventGateEvaluated        = "gate.evaluated"
	EventTestStarted          = "test.started"
	EventTestCompleted        = "test.completed"
	EventRemediationSubmitted = "remediation.submitted"
	EventRetestCompleted      = "retest.completed"
	EventReviewReturned       = "review.returned"
	EventReviewApproved       = "review.approved"
	EventCaseSealed           = "case.sealed"
)

type Event struct {
	CaseID         string          `json:"case_id"`
	Revision       uint64          `json:"revision"`
	Type           string          `json:"type"`
	OccurredAt     time.Time       `json:"occurred_at"`
	Data           json.RawMessage `json:"data"`
	PreviousDigest string          `json:"previous_digest"`
	Digest         string          `json:"digest"`
}

func NewEvent(caseID string, revision uint64, typ string, at time.Time, data any) (Event, error) {
	b, err := json.Marshal(data)
	if err != nil {
		return Event{}, err
	}
	return Event{CaseID: caseID, Revision: revision, Type: typ, OccurredAt: at.UTC(), Data: b}, nil
}

type CaseCreatedData struct {
	SpecimenID, SpecimenSource, MethodVersion string
	TargetRatingMinutes                       int
	ExecutorID, WitnessID                     string
}
type BaselineFrozenData struct{}
type BaselineCorrectedData struct {
	Changes    []BaselineFieldChange `json:"changes"`
	Reason     string                `json:"reason"`
	OperatorID string                `json:"operator_id"`
}
type GateEvaluatedData struct {
	Gate ConditioningGate `json:"gate"`
}
type TestStartedData struct {
	ExecutionID, OperatorID string
	StartedAt               time.Time
}
type TestCompletedData struct {
	Execution TestExecution `json:"execution"`
}
type RemediationSubmittedData struct {
	Remediation           DeviationRemediation `json:"remediation"`
	ReplacedRemediationID string               `json:"replaced_remediation_id,omitempty"`
}
type ReviewData struct {
	Review Review `json:"review"`
}
type SealData struct {
	Manifest SealManifest `json:"manifest"`
	SealedAt time.Time    `json:"sealed_at"`
}
