package domain

import (
	"reflect"
	"testing"
	"time"
)

func readyAggregate(t *testing.T, caseID string, now time.Time) *Aggregate {
	t.Helper()
	created, err := CreateCase(CreateCaseInput{CaseID: caseID, SpecimenID: "spec", SpecimenSource: "lab", MethodVersion: "GB-T-9978.1-2026", TargetRatingMinutes: 60, ExecutorID: "exec", WitnessID: "witness", At: now})
	if err != nil {
		t.Fatal(err)
	}
	a := NewAggregate()
	mustApply(t, a, created)
	frozen, err := a.FreezeBaseline(now.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	mustApply(t, a, frozen)
	cal := CalibrationEvidence{CalibrationID: "cal", ValidFrom: now.Add(-time.Hour), ValidUntil: now.Add(72 * time.Hour), EvidenceDigest: "digest"}
	gate, err := a.EvaluateGate(GateInput{ConditioningStartedAt: now, ConditioningEndedAt: now.Add(48 * time.Hour), PlannedTestAt: now.Add(50 * time.Hour), TemperatureCelsius: 22, RelativeHumidityPercent: 50, FurnaceCalibration: &cal, SensorCalibrations: []SensorCalibration{{SensorID: "f", Category: "furnace_temperature", CalibrationEvidence: cal}, {SensorID: "p", Category: "pressure", CalibrationEvidence: cal}, {SensorID: "s", Category: "specimen_temperature", CalibrationEvidence: cal}}, EvidenceDigest: "conditioning", EvaluatedAt: now.Add(49 * time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	mustApply(t, a, gate)
	return a
}

func TestStructuredGateCanFailAndPassOnNextRevision(t *testing.T) {
	now := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	created, _ := CreateCase(CreateCaseInput{CaseID: "gate", SpecimenID: "s", SpecimenSource: "lab", MethodVersion: "v1", TargetRatingMinutes: 60, ExecutorID: "e", WitnessID: "w", At: now})
	a := NewAggregate()
	mustApply(t, a, created)
	frozen, _ := a.FreezeBaseline(now)
	mustApply(t, a, frozen)
	expired := CalibrationEvidence{CalibrationID: "f", ValidFrom: now.Add(-time.Hour), ValidUntil: now.Add(49 * time.Hour), EvidenceDigest: "f"}
	sensor := CalibrationEvidence{CalibrationID: "s", ValidFrom: now.Add(-time.Hour), ValidUntil: now.Add(60 * time.Hour), EvidenceDigest: "s"}
	failed, err := a.EvaluateGate(GateInput{ConditioningStartedAt: now, ConditioningEndedAt: now.Add(48 * time.Hour), PlannedTestAt: now.Add(50 * time.Hour), TemperatureCelsius: 22, RelativeHumidityPercent: 50, FurnaceCalibration: &expired, SensorCalibrations: []SensorCalibration{{SensorID: "same", Category: "furnace_temperature", CalibrationEvidence: sensor}, {SensorID: "same", Category: "furnace_temperature", CalibrationEvidence: sensor}}, EvidenceDigest: "d"})
	if err != nil {
		t.Fatal(err)
	}
	mustApply(t, a, failed)
	if a.Case.Status != StatusBaselined || len(a.Gate.GateFailures) < 3 {
		t.Fatalf("失败门禁结果异常: %#v", a.Gate)
	}
	valid := expired
	valid.ValidUntil = now.Add(60 * time.Hour)
	passed, err := a.EvaluateGate(GateInput{ConditioningStartedAt: now, ConditioningEndedAt: now.Add(48 * time.Hour), PlannedTestAt: now.Add(50 * time.Hour), TemperatureCelsius: 22, RelativeHumidityPercent: 50, FurnaceCalibration: &valid, SensorCalibrations: []SensorCalibration{{SensorID: "f", Category: "furnace_temperature", CalibrationEvidence: sensor}, {SensorID: "p", Category: "pressure", CalibrationEvidence: sensor}, {SensorID: "s", Category: "specimen_temperature", CalibrationEvidence: sensor}}, EvidenceDigest: "d"})
	if err != nil {
		t.Fatal(err)
	}
	mustApply(t, a, passed)
	if a.Case.Status != StatusReady || len(a.GateHistory) != 2 {
		t.Fatalf("门禁重评异常: %#v", a)
	}
}

func TestTestSessionMustMatchAndMeetRating(t *testing.T) {
	now := time.Date(2026, 3, 2, 0, 0, 0, 0, time.UTC)
	a := readyAggregate(t, "session", now)
	startedAt := now.Add(50 * time.Hour)
	started, err := a.StartTest(StartTestInput{ExecutionID: "run-1", OperatorID: "exec", StartedAt: startedAt})
	if err != nil {
		t.Fatal(err)
	}
	mustApply(t, a, started)
	base := CompleteTestInput{ExecutionID: "other", OperatorID: "exec", StartedAt: startedAt, EndedAt: startedAt.Add(61 * time.Minute), TemperatureCurveDigest: "curve", IntegrityResult: "PASS", InsulationResult: "PASS", LoadbearingResult: "PASS", RawEvidenceDigest: "raw"}
	revision := a.Case.Revision
	if _, err := a.CompleteTest(base); ErrorCode(err) != ErrSessionMismatch {
		t.Fatalf("want session mismatch, got %v", err)
	}
	base.ExecutionID = "run-1"
	base.EndedAt = startedAt.Add(59 * time.Minute)
	if _, err := a.CompleteTest(base); ErrorCode(err) != ErrDurationTooShort {
		t.Fatalf("want duration error, got %v", err)
	}
	if a.Case.Revision != revision || a.ActiveSession == nil {
		t.Fatal("失败完成不应结束活动会话")
	}
	base.EndedAt = startedAt.Add(61 * time.Minute)
	completed, err := a.CompleteTest(base)
	if err != nil {
		t.Fatal(err)
	}
	mustApply(t, a, completed)
	if a.Case.Status != StatusTested || a.ActiveSession != nil {
		t.Fatal("正确完成未闭合会话")
	}
}

func TestBaselineCorrectionAfterReviewReturn(t *testing.T) {
	now := time.Date(2026, 3, 3, 0, 0, 0, 0, time.UTC)
	a := readyAggregate(t, "correction", now)
	startedAt := now.Add(50 * time.Hour)
	started, _ := a.StartTest(StartTestInput{ExecutionID: "run", OperatorID: "exec", StartedAt: startedAt})
	mustApply(t, a, started)
	completed, err := a.CompleteTest(CompleteTestInput{ExecutionID: "run", OperatorID: "exec", StartedAt: startedAt, EndedAt: startedAt.Add(61 * time.Minute), TemperatureCurveDigest: "curve", IntegrityResult: "PASS", InsulationResult: "PASS", LoadbearingResult: "PASS", RawEvidenceDigest: "raw"})
	if err != nil {
		t.Fatal(err)
	}
	mustApply(t, a, completed)
	returned, err := a.ReviewCase(ReviewInput{ReviewerID: "reviewer", Decision: "RETURN", ReturnStage: "BASELINE", ReviewedAt: now.Add(52 * time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	mustApply(t, a, returned)
	method := "GB-T-9978.1-2026-A"
	correction, err := a.CorrectBaseline(CorrectBaselineInput{MethodVersion: &method, Reason: "方法版本登记错误", OperatorID: "review-admin", At: now.Add(53 * time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	mustApply(t, a, correction)
	if a.Case.MethodVersion != method || a.Gate != nil || len(a.Executions) != 0 || a.Review != nil || len(a.BaselineCorrections) != 1 {
		t.Fatalf("基线更正重建异常: %#v", a)
	}
	refrozen, err := a.FreezeBaseline(now.Add(54 * time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	mustApply(t, a, refrozen)
	if a.Case.Status != StatusBaselined {
		t.Fatal("更正后未能重新冻结")
	}
}

func TestReviewReadinessIsDeterministicAndReadOnly(t *testing.T) {
	now := time.Date(2026, 3, 4, 0, 0, 0, 0, time.UTC)
	a := readyAggregate(t, "readiness", now)
	before := a.Case.Revision
	first, err := a.ReviewReadiness("exec")
	if err != nil {
		t.Fatal(err)
	}
	second, err := a.ReviewReadiness("exec")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(first, second) || a.Case.Revision != before {
		t.Fatal("就绪度查询必须确定且只读")
	}
	if len(first.PersonnelConflicts) != 1 || first.Approvable {
		t.Fatalf("人员冲突未识别: %#v", first)
	}
}

func TestTwoDeviationsCloseOnlyThroughTheirRemediations(t *testing.T) {
	now := time.Date(2026, 3, 5, 0, 0, 0, 0, time.UTC)
	a := readyAggregate(t, "matrix", now)
	startedAt := now.Add(50 * time.Hour)
	started, _ := a.StartTest(StartTestInput{ExecutionID: "full", OperatorID: "exec", StartedAt: startedAt})
	mustApply(t, a, started)
	completed, err := a.CompleteTest(CompleteTestInput{ExecutionID: "full", OperatorID: "exec", StartedAt: startedAt, EndedAt: startedAt.Add(61 * time.Minute), TemperatureCurveDigest: "curve", IntegrityResult: "FAIL", InsulationResult: "FAIL", LoadbearingResult: "FAIL", RawEvidenceDigest: "raw", DeviationCodes: []string{"D2", "D1"}, DeviationImpacts: map[string][]string{"D1": {"integrity"}, "D2": {"loadbearing", "insulation"}}})
	if err != nil {
		t.Fatal(err)
	}
	mustApply(t, a, completed)
	rem1, err := a.SubmitRemediation(RemediationInput{RemediationID: "R1", DeviationCode: "D1", ImpactAssessment: "impact", RootCause: "cause", CorrectiveAction: "fix", RetestCriteria: []string{"integrity"}, EvidenceDigest: "e1", SubmittedBy: "exec"})
	if err != nil {
		t.Fatal(err)
	}
	mustApply(t, a, rem1)
	retest1, err := a.CompleteRetest(CompleteTestInput{ExecutionID: "retest-1", RemediationID: "R1", OperatorID: "exec", StartedAt: now.Add(52 * time.Hour), EndedAt: now.Add(53 * time.Hour), TemperatureCurveDigest: "c1", IntegrityResult: "PASS", InsulationResult: "NOT_APPLICABLE", LoadbearingResult: "NOT_APPLICABLE", RawEvidenceDigest: "r1"})
	if err != nil {
		t.Fatal(err)
	}
	mustApply(t, a, retest1)
	if a.Case.Status != StatusSuspended || a.PendingDeviations["D1"] || !a.PendingDeviations["D2"] {
		t.Fatalf("首个偏差闭环异常: %#v", a.PendingDeviations)
	}
	rem2, err := a.SubmitRemediation(RemediationInput{RemediationID: "R2", DeviationCode: "D2", ImpactAssessment: "impact", RootCause: "cause", CorrectiveAction: "fix", RetestCriteria: []string{"insulation", "loadbearing"}, EvidenceDigest: "e2", SubmittedBy: "exec"})
	if err != nil {
		t.Fatal(err)
	}
	mustApply(t, a, rem2)
	retest2, err := a.CompleteRetest(CompleteTestInput{ExecutionID: "retest-2", RemediationID: "R2", OperatorID: "exec", StartedAt: now.Add(54 * time.Hour), EndedAt: now.Add(55 * time.Hour), TemperatureCurveDigest: "c2", IntegrityResult: "NOT_APPLICABLE", InsulationResult: "PASS", LoadbearingResult: "PASS", RawEvidenceDigest: "r2"})
	if err != nil {
		t.Fatal(err)
	}
	mustApply(t, a, retest2)
	if a.Case.Status != StatusTested || len(a.PendingDeviations) != 0 {
		t.Fatalf("全部偏差闭环异常: %#v", a.PendingDeviations)
	}
}
