package application

import (
	"encoding/json"
	"time"

	"firetest-evidence-governance/internal/domain"
)

type CommandMeta struct {
	RequestID        string
	ExpectedRevision uint64
	RawPayload       []byte
}
type CommandResult struct {
	StatusCode int
	Revision   uint64
	Body       json.RawMessage
	Replayed   bool
}
type CaseView struct {
	Case                   domain.TestCase               `json:"case"`
	Gate                   *domain.ConditioningGate      `json:"gate,omitempty"`
	Executions             []domain.TestExecution        `json:"executions"`
	Remediations           []domain.DeviationRemediation `json:"remediations"`
	Review                 *domain.Review                `json:"review,omitempty"`
	Manifest               *domain.SealManifest          `json:"manifest,omitempty"`
	PendingDeviations      []string                      `json:"pending_deviations"`
	DeviationImpacts       map[string][]string           `json:"deviation_impacts"`
	BaselineCorrections    []domain.BaselineCorrection   `json:"baseline_corrections"`
	GateHistory            []domain.ConditioningGate     `json:"gate_history"`
	ActiveSession          *domain.ActiveTestSession     `json:"active_session,omitempty"`
	LastCompletedExecution *domain.TestExecution         `json:"last_completed_execution,omitempty"`
	Deviations             []domain.DeviationClosure     `json:"deviations"`
}
type CorrectBaselineCommand struct {
	SpecimenSource      *string   `json:"specimen_source,omitempty"`
	MethodVersion       *string   `json:"method_version,omitempty"`
	TargetRatingMinutes *int      `json:"target_rating_minutes,omitempty"`
	CorrectionReason    string    `json:"correction_reason"`
	OperatorID          string    `json:"operator_id"`
	CorrectedAt         time.Time `json:"corrected_at,omitempty"`
}
type ResultEnvelope struct {
	CaseID   string               `json:"case_id"`
	Status   domain.CaseStatus    `json:"status"`
	Revision uint64               `json:"revision"`
	Message  string               `json:"message"`
	Manifest *domain.SealManifest `json:"manifest,omitempty"`
}

type CreateCaseCommand struct {
	CaseID              string    `json:"case_id"`
	SpecimenID          string    `json:"specimen_id"`
	SpecimenSource      string    `json:"specimen_source"`
	MethodVersion       string    `json:"method_version"`
	TargetRatingMinutes int       `json:"target_rating_minutes"`
	ExecutorID          string    `json:"executor_id"`
	WitnessID           string    `json:"witness_id"`
	CreatedAt           time.Time `json:"created_at,omitempty"`
}
type GateCommand struct {
	ConditioningStartedAt   time.Time                   `json:"conditioning_started_at"`
	ConditioningEndedAt     time.Time                   `json:"conditioning_ended_at"`
	TemperatureCelsius      float64                     `json:"temperature_celsius"`
	RelativeHumidityPercent float64                     `json:"relative_humidity_percent"`
	FurnaceCalibrationID    string                      `json:"furnace_calibration_id"`
	SensorCalibrationIDs    []string                    `json:"sensor_calibration_ids"`
	PlannedTestAt           time.Time                   `json:"planned_test_at,omitempty"`
	FurnaceCalibration      *domain.CalibrationEvidence `json:"furnace_calibration,omitempty"`
	SensorCalibrations      []domain.SensorCalibration  `json:"sensor_calibrations,omitempty"`
	EvidenceDigest          string                      `json:"evidence_digest"`
	EvaluatedAt             time.Time                   `json:"evaluated_at,omitempty"`
}
type StartCommand struct {
	ExecutionID string    `json:"execution_id"`
	OperatorID  string    `json:"operator_id"`
	StartedAt   time.Time `json:"started_at"`
}
type CompleteCommand struct {
	ExecutionID            string              `json:"execution_id"`
	ExecutionKind          string              `json:"execution_kind,omitempty"`
	StartedAt              time.Time           `json:"started_at"`
	EndedAt                time.Time           `json:"ended_at"`
	TemperatureCurveDigest string              `json:"temperature_curve_digest"`
	IntegrityResult        string              `json:"integrity_result"`
	InsulationResult       string              `json:"insulation_result"`
	LoadbearingResult      string              `json:"loadbearing_result"`
	RawEvidenceDigest      string              `json:"raw_evidence_digest"`
	DeviationCodes         []string            `json:"deviation_codes"`
	OperatorID             string              `json:"operator_id"`
	RemediationID          string              `json:"remediation_id,omitempty"`
	DeviationImpacts       map[string][]string `json:"deviation_impacts,omitempty"`
}
type RemediationCommand struct {
	RemediationID         string    `json:"remediation_id"`
	DeviationCode         string    `json:"deviation_code"`
	ImpactAssessment      string    `json:"impact_assessment"`
	RootCause             string    `json:"root_cause"`
	CorrectiveAction      string    `json:"corrective_action"`
	RetestCriteria        []string  `json:"retest_criteria"`
	AffectedCriteria      []string  `json:"affected_criteria,omitempty"`
	EvidenceDigest        string    `json:"evidence_digest"`
	SubmittedBy           string    `json:"submitted_by"`
	SubmittedAt           time.Time `json:"submitted_at,omitempty"`
	ReplacesRemediationID string    `json:"replaces_remediation_id,omitempty"`
	ChangeReason          string    `json:"change_reason,omitempty"`
}
type ReviewCommand struct {
	ReviewerID          string    `json:"reviewer_id"`
	BaselineVerified    bool      `json:"baseline_verified"`
	CalibrationVerified bool      `json:"calibration_verified"`
	TestVerified        bool      `json:"test_verified"`
	RemediationVerified bool      `json:"remediation_verified"`
	Decision            string    `json:"decision"`
	ReturnStage         string    `json:"return_stage,omitempty"`
	Qualification       string    `json:"qualification,omitempty"`
	Notes               string    `json:"notes,omitempty"`
	ReviewedAt          time.Time `json:"reviewed_at,omitempty"`
}
