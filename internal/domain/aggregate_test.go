package domain

import (
	"testing"
	"time"
)

func TestFullDomainFlowWithRemediation(t *testing.T) {
	now := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	created, err := CreateCase(CreateCaseInput{CaseID: "case-1", SpecimenID: "spec-1", SpecimenSource: "lab", MethodVersion: "v1", TargetRatingMinutes: 60, ExecutorID: "exec", WitnessID: "witness", At: now})
	if err != nil {
		t.Fatal(err)
	}
	a := NewAggregate()
	mustApply(t, a, created)
	baseline, err := a.FreezeBaseline(now.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	mustApply(t, a, baseline)
	gate, err := a.EvaluateGate(GateInput{ConditioningStartedAt: now, ConditioningEndedAt: now.Add(48 * time.Hour), TemperatureCelsius: 22, RelativeHumidityPercent: 50, FurnaceCalibrationID: "f", SensorCalibrationIDs: []string{"s"}, EvidenceDigest: "d", EvaluatedAt: now.Add(49 * time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	mustApply(t, a, gate)
	if a.Case.Status != StatusReady {
		t.Fatalf("want READY got %s", a.Case.Status)
	}
	started, err := a.StartTest(StartTestInput{ExecutionID: "e1", OperatorID: "exec", StartedAt: now.Add(50 * time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	mustApply(t, a, started)
	complete := CompleteTestInput{ExecutionID: "e1", StartedAt: now.Add(50 * time.Hour), EndedAt: now.Add(51 * time.Hour), TemperatureCurveDigest: "curve", IntegrityResult: "FAIL", InsulationResult: "PASS", LoadbearingResult: "PASS", RawEvidenceDigest: "raw", DeviationCodes: []string{"integrity"}, OperatorID: "exec"}
	event, err := a.CompleteTest(complete)
	if err != nil {
		t.Fatal(err)
	}
	mustApply(t, a, event)
	if a.Case.Status != StatusSuspended {
		t.Fatalf("want SUSPENDED got %s", a.Case.Status)
	}
	rem, err := a.SubmitRemediation(RemediationInput{RemediationID: "r1", DeviationCode: "integrity", ImpactAssessment: "impact", RootCause: "cause", CorrectiveAction: "fix", RetestCriteria: []string{"integrity"}, EvidenceDigest: "rem", SubmittedBy: "exec", At: now.Add(52 * time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	mustApply(t, a, rem)
	retest := CompleteTestInput{ExecutionID: "e2", RemediationID: "r1", StartedAt: now.Add(53 * time.Hour), EndedAt: now.Add(54 * time.Hour), TemperatureCurveDigest: "curve2", IntegrityResult: "PASS", InsulationResult: "NOT_APPLICABLE", LoadbearingResult: "NOT_APPLICABLE", RawEvidenceDigest: "raw2", OperatorID: "exec"}
	event, err = a.CompleteRetest(retest)
	if err != nil {
		t.Fatal(err)
	}
	mustApply(t, a, event)
	if a.Case.Status != StatusTested {
		t.Fatalf("want TESTED got %s", a.Case.Status)
	}
	review, err := a.ReviewCase(ReviewInput{ReviewerID: "reviewer", BaselineVerified: true, CalibrationVerified: true, TestVerified: true, RemediationVerified: true, Decision: "APPROVE", Qualification: "QUALIFIED", ReviewedAt: now.Add(55 * time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	mustApply(t, a, review)
	if a.Case.Status != StatusApproved {
		t.Fatalf("want APPROVED got %s", a.Case.Status)
	}
}

func mustApply(t *testing.T, a *Aggregate, e Event) {
	t.Helper()
	if err := a.Apply(e); err != nil {
		t.Fatal(err)
	}
}

func TestGateReportsAllFailures(t *testing.T) {
	now := time.Now().UTC()
	created, _ := CreateCase(CreateCaseInput{CaseID: "case-2", SpecimenID: "s", SpecimenSource: "x", MethodVersion: "v", TargetRatingMinutes: 30, ExecutorID: "e", WitnessID: "w", At: now})
	a := NewAggregate()
	mustApply(t, a, created)
	e, _ := a.FreezeBaseline(now)
	mustApply(t, a, e)
	gateEvent, err := a.EvaluateGate(GateInput{ConditioningStartedAt: now, ConditioningEndedAt: now.Add(time.Hour), TemperatureCelsius: 35, RelativeHumidityPercent: 10})
	if err != nil {
		t.Fatal(err)
	}
	mustApply(t, a, gateEvent)
	if a.Gate == nil || len(a.Gate.GateFailures) < 5 {
		t.Fatalf("expected all failures, got %#v", a.Gate)
	}
	if a.Case.Status != StatusBaselined {
		t.Fatalf("failed gate changed status to %s", a.Case.Status)
	}
}
