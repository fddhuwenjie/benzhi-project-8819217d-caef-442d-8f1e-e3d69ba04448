package domain

import "time"

type TestCase struct {
	CaseID              string     `json:"case_id"`
	SpecimenID          string     `json:"specimen_id"`
	SpecimenSource      string     `json:"specimen_source"`
	MethodVersion       string     `json:"method_version"`
	TargetRatingMinutes int        `json:"target_rating_minutes"`
	ExecutorID          string     `json:"executor_id"`
	WitnessID           string     `json:"witness_id"`
	ReviewerID          string     `json:"reviewer_id,omitempty"`
	Status              CaseStatus `json:"status"`
	Revision            uint64     `json:"revision"`
	CreatedAt           time.Time  `json:"created_at"`
	SealedAt            *time.Time `json:"sealed_at,omitempty"`
}

type ConditioningGate struct {
	CaseID                  string               `json:"case_id"`
	ConditioningStartedAt   time.Time            `json:"conditioning_started_at"`
	ConditioningEndedAt     time.Time            `json:"conditioning_ended_at"`
	TemperatureCelsius      float64              `json:"temperature_celsius"`
	RelativeHumidityPercent float64              `json:"relative_humidity_percent"`
	FurnaceCalibrationID    string               `json:"furnace_calibration_id"`
	SensorCalibrationIDs    []string             `json:"sensor_calibration_ids"`
	PlannedTestAt           time.Time            `json:"planned_test_at,omitempty"`
	FurnaceCalibration      *CalibrationEvidence `json:"furnace_calibration,omitempty"`
	SensorCalibrations      []SensorCalibration  `json:"sensor_calibrations,omitempty"`
	CalibrationValid        bool                 `json:"calibration_valid"`
	SensorCoverageValid     bool                 `json:"sensor_coverage_valid"`
	EvidenceDigest          string               `json:"evidence_digest"`
	GateFailures            []string             `json:"gate_failures"`
	EvaluatedAt             time.Time            `json:"evaluated_at"`
}

type CalibrationEvidence struct {
	CalibrationID  string    `json:"calibration_id"`
	ValidFrom      time.Time `json:"valid_from"`
	ValidUntil     time.Time `json:"valid_until"`
	EvidenceDigest string    `json:"evidence_digest"`
}

type SensorCalibration struct {
	SensorID string `json:"sensor_id"`
	Category string `json:"category"`
	CalibrationEvidence
}

type BaselineFieldChange struct {
	Field    string `json:"field"`
	OldValue any    `json:"old_value"`
	NewValue any    `json:"new_value"`
}

type BaselineCorrection struct {
	Changes     []BaselineFieldChange `json:"changes"`
	Reason      string                `json:"reason"`
	OperatorID  string                `json:"operator_id"`
	CorrectedAt time.Time             `json:"corrected_at"`
	Revision    uint64                `json:"revision"`
}

type ActiveTestSession struct {
	ExecutionID string    `json:"execution_id"`
	OperatorID  string    `json:"operator_id"`
	StartedAt   time.Time `json:"started_at"`
}

type TestExecution struct {
	ExecutionID            string              `json:"execution_id"`
	CaseID                 string              `json:"case_id"`
	ExecutionKind          string              `json:"execution_kind"`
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

type DeviationRemediation struct {
	RemediationID         string     `json:"remediation_id"`
	CaseID                string     `json:"case_id"`
	DeviationCode         string     `json:"deviation_code"`
	ImpactAssessment      string     `json:"impact_assessment"`
	RootCause             string     `json:"root_cause"`
	CorrectiveAction      string     `json:"corrective_action"`
	RetestCriteria        []string   `json:"retest_criteria"`
	EvidenceDigest        string     `json:"evidence_digest"`
	SubmittedBy           string     `json:"submitted_by"`
	VerifiedAt            *time.Time `json:"verified_at,omitempty"`
	Active                bool       `json:"active"`
	ReplacesRemediationID string     `json:"replaces_remediation_id,omitempty"`
	ChangeReason          string     `json:"change_reason,omitempty"`
	SubmittedAt           time.Time  `json:"submitted_at"`
}

type DeviationClosure struct {
	DeviationCode      string                 `json:"deviation_code"`
	AffectedCriteria   []string               `json:"affected_criteria"`
	CurrentRemediation *DeviationRemediation  `json:"current_remediation,omitempty"`
	RemediationHistory []DeviationRemediation `json:"remediation_history"`
	MissingCriteria    []string               `json:"missing_criteria"`
	VerifiedAt         *time.Time             `json:"verified_at,omitempty"`
}

type ReviewCheck struct {
	Category       string   `json:"category"`
	Passed         bool     `json:"passed"`
	EventRevisions []uint64 `json:"event_revisions"`
	Reasons        []string `json:"reasons"`
}

type PersonnelConflict struct {
	PersonID string   `json:"person_id"`
	Roles    []string `json:"roles"`
}

type ReviewReadiness struct {
	CaseID               string                  `json:"case_id"`
	Revision             uint64                  `json:"revision"`
	Checks               []ReviewCheck           `json:"checks"`
	PersonnelConflicts   []PersonnelConflict     `json:"personnel_conflicts"`
	Approvable           bool                    `json:"approvable"`
	SuggestedReturnStage string                  `json:"suggested_return_stage,omitempty"`
	Qualification        QualificationAssessment `json:"qualification_assessment"`
}

type Review struct {
	ReviewerID          string    `json:"reviewer_id"`
	BaselineVerified    bool      `json:"baseline_verified"`
	CalibrationVerified bool      `json:"calibration_verified"`
	TestVerified        bool      `json:"test_verified"`
	RemediationVerified bool      `json:"remediation_verified"`
	Decision            string    `json:"decision"`
	ReturnStage         string    `json:"return_stage,omitempty"`
	Qualification       string    `json:"qualification,omitempty"`
	Notes               string    `json:"notes,omitempty"`
	ReviewedAt          time.Time `json:"reviewed_at"`
}

type SealManifest struct {
	CaseID          string            `json:"case_id"`
	FinalRevision   uint64            `json:"final_revision"`
	Qualification   string            `json:"qualification"`
	ApprovedBy      string            `json:"approved_by"`
	EventChainHead  string            `json:"event_chain_head"`
	MemberDigests   map[string]string `json:"member_digests"`
	CanonicalDigest string            `json:"canonical_digest"`
	GeneratedAt     time.Time         `json:"generated_at"`
}
