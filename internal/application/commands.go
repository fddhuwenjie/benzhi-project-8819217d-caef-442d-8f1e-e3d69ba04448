package application

import (
	"context"
	"time"

	"firetest-evidence-governance/internal/domain"
)

func (s *Service) FreezeBaseline(ctx context.Context, id string, m CommandMeta) (CommandResult, error) {
	return s.execute(ctx, id, m, "baseline.freeze", 200, func(a *domain.Aggregate) (domain.Event, error) { return a.FreezeBaseline(time.Time{}) }, "试样基线已冻结")
}
func (s *Service) CorrectBaseline(ctx context.Context, id string, m CommandMeta, c CorrectBaselineCommand) (CommandResult, error) {
	return s.execute(ctx, id, m, "baseline.correct", 200, func(a *domain.Aggregate) (domain.Event, error) {
		return a.CorrectBaseline(domain.CorrectBaselineInput{SpecimenSource: c.SpecimenSource, MethodVersion: c.MethodVersion, TargetRatingMinutes: c.TargetRatingMinutes, Reason: c.CorrectionReason, OperatorID: c.OperatorID, At: c.CorrectedAt})
	}, "试样基线已受控更正")
}
func (s *Service) EvaluateGate(ctx context.Context, id string, m CommandMeta, c GateCommand) (CommandResult, error) {
	return s.execute(ctx, id, m, "gate.evaluate", 200, func(a *domain.Aggregate) (domain.Event, error) {
		return a.EvaluateGate(domain.GateInput{ConditioningStartedAt: c.ConditioningStartedAt, ConditioningEndedAt: c.ConditioningEndedAt, TemperatureCelsius: c.TemperatureCelsius, RelativeHumidityPercent: c.RelativeHumidityPercent, FurnaceCalibrationID: c.FurnaceCalibrationID, SensorCalibrationIDs: c.SensorCalibrationIDs, PlannedTestAt: c.PlannedTestAt, FurnaceCalibration: c.FurnaceCalibration, SensorCalibrations: c.SensorCalibrations, EvidenceDigest: c.EvidenceDigest, EvaluatedAt: c.EvaluatedAt})
	}, "调湿与校准门禁已评估")
}
func (s *Service) StartTest(ctx context.Context, id string, m CommandMeta, c StartCommand) (CommandResult, error) {
	return s.execute(ctx, id, m, "test.start", 200, func(a *domain.Aggregate) (domain.Event, error) {
		return a.StartTest(domain.StartTestInput{ExecutionID: c.ExecutionID, OperatorID: c.OperatorID, StartedAt: c.StartedAt})
	}, "受控试验已启动")
}
func executionInput(c CompleteCommand) domain.CompleteTestInput {
	return domain.CompleteTestInput{ExecutionID: c.ExecutionID, ExecutionKind: c.ExecutionKind, StartedAt: c.StartedAt, EndedAt: c.EndedAt, TemperatureCurveDigest: c.TemperatureCurveDigest, IntegrityResult: c.IntegrityResult, InsulationResult: c.InsulationResult, LoadbearingResult: c.LoadbearingResult, RawEvidenceDigest: c.RawEvidenceDigest, DeviationCodes: c.DeviationCodes, DeviationImpacts: c.DeviationImpacts, OperatorID: c.OperatorID, RemediationID: c.RemediationID}
}
func (s *Service) CompleteTest(ctx context.Context, id string, m CommandMeta, c CompleteCommand) (CommandResult, error) {
	return s.execute(ctx, id, m, "test.complete", 200, func(a *domain.Aggregate) (domain.Event, error) { return a.CompleteTest(executionInput(c)) }, "试验结果已登记")
}
func (s *Service) SubmitRemediation(ctx context.Context, id string, m CommandMeta, c RemediationCommand) (CommandResult, error) {
	criteria := c.AffectedCriteria
	if len(criteria) == 0 {
		criteria = c.RetestCriteria
	}
	return s.execute(ctx, id, m, "remediation.submit", 200, func(a *domain.Aggregate) (domain.Event, error) {
		return a.SubmitRemediation(domain.RemediationInput{RemediationID: c.RemediationID, DeviationCode: c.DeviationCode, ImpactAssessment: c.ImpactAssessment, RootCause: c.RootCause, CorrectiveAction: c.CorrectiveAction, RetestCriteria: criteria, EvidenceDigest: c.EvidenceDigest, SubmittedBy: c.SubmittedBy, ReplacesRemediationID: c.ReplacesRemediationID, ChangeReason: c.ChangeReason, At: c.SubmittedAt})
	}, "偏差整改已登记")
}
func (s *Service) CompleteRetest(ctx context.Context, id string, m CommandMeta, c CompleteCommand) (CommandResult, error) {
	return s.execute(ctx, id, m, "retest.complete", 200, func(a *domain.Aggregate) (domain.Event, error) { return a.CompleteRetest(executionInput(c)) }, "定向复验已登记")
}
func (s *Service) Review(ctx context.Context, id string, m CommandMeta, c ReviewCommand) (CommandResult, error) {
	return s.execute(ctx, id, m, "review.submit", 200, func(a *domain.Aggregate) (domain.Event, error) {
		return a.ReviewCase(domain.ReviewInput{ReviewerID: c.ReviewerID, BaselineVerified: c.BaselineVerified, CalibrationVerified: c.CalibrationVerified, TestVerified: c.TestVerified, RemediationVerified: c.RemediationVerified, Decision: c.Decision, ReturnStage: c.ReturnStage, Qualification: c.Qualification, Notes: c.Notes, ReviewedAt: c.ReviewedAt})
	}, "独立复核已完成")
}
