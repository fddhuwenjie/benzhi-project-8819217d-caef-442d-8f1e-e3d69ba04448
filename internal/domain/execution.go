package domain

import (
	"sort"
	"strings"
	"time"
)

type StartTestInput struct {
	ExecutionID, OperatorID string
	StartedAt               time.Time
}
type CompleteTestInput struct {
	ExecutionID, ExecutionKind                                                                      string
	StartedAt, EndedAt                                                                              time.Time
	TemperatureCurveDigest, IntegrityResult, InsulationResult, LoadbearingResult, RawEvidenceDigest string
	DeviationCodes                                                                                  []string
	DeviationImpacts                                                                                map[string][]string
	OperatorID                                                                                      string
	RemediationID                                                                                   string
}

func (a *Aggregate) StartTest(in StartTestInput) (Event, error) {
	if err := a.ensureMutable(); err != nil {
		return Event{}, err
	}
	if a.Case.Status != StatusReady {
		return Event{}, Fail(ErrInvalidState, "仅 READY 案件可启动试验")
	}
	in.ExecutionID, in.OperatorID = strings.TrimSpace(in.ExecutionID), strings.TrimSpace(in.OperatorID)
	if in.ExecutionID == "" || in.OperatorID == "" || in.StartedAt.IsZero() {
		return Event{}, Fail(ErrInvalidInput, "execution_id、operator_id 和 started_at 必填")
	}
	if a.UsedExecutionIDs[in.ExecutionID] {
		return Event{}, Fail(ErrDuplicateID, "execution_id 在案件内已使用")
	}
	if in.OperatorID != a.Case.ExecutorID {
		return Event{}, Fail(ErrInvalidInput, "试验操作者必须是登记的执行人员")
	}
	started := in.StartedAt.UTC()
	return NewEvent(a.Case.CaseID, a.Case.Revision+1, EventTestStarted, started, TestStartedData{ExecutionID: in.ExecutionID, OperatorID: in.OperatorID, StartedAt: started})
}

func validateResult(v string) bool { return v == "PASS" || v == "FAIL" || v == "NOT_APPLICABLE" }

func normalizeDeviations(values []string) ([]string, error) {
	seen := map[string]bool{}
	out := make([]string, 0, len(values))
	for _, raw := range values {
		v := strings.TrimSpace(raw)
		if v == "" {
			return nil, Fail(ErrInvalidInput, "deviation_codes 不得包含空值")
		}
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	sort.Strings(out)
	return out, nil
}

func (a *Aggregate) CompleteTest(in CompleteTestInput) (Event, error) {
	if err := a.ensureMutable(); err != nil {
		return Event{}, err
	}
	if a.Case.Status != StatusRunning || a.ActiveSession == nil {
		return Event{}, Fail(ErrInvalidState, "仅存在活动会话的 RUNNING 案件可完成正式试验")
	}
	if strings.TrimSpace(in.ExecutionID) != a.ActiveSession.ExecutionID {
		return Event{}, Fail(ErrSessionMismatch, "execution_id 与活动试验会话不一致")
	}
	if strings.TrimSpace(in.OperatorID) != a.ActiveSession.OperatorID {
		return Event{}, Fail(ErrSessionMismatch, "operator_id 与活动试验会话不一致")
	}
	if !in.StartedAt.UTC().Equal(a.ActiveSession.StartedAt) {
		return Event{}, Fail(ErrSessionMismatch, "started_at 与活动试验会话不一致")
	}
	if !in.EndedAt.After(a.ActiveSession.StartedAt) {
		return Event{}, Fail(ErrInvalidInput, "试验结束时间必须晚于开始时间")
	}
	if in.EndedAt.Sub(a.ActiveSession.StartedAt) < time.Duration(a.Case.TargetRatingMinutes)*time.Minute {
		return Event{}, Fail(ErrDurationTooShort, "试验持续时间短于目标耐火等级 %d 分钟", a.Case.TargetRatingMinutes)
	}
	in.StartedAt = a.ActiveSession.StartedAt
	return a.completeExecution(in, EventTestCompleted, "FULL")
}

func criteriaFromExecution(in CompleteTestInput, onlyFailed bool) []string {
	pairs := []struct{ name, value string }{{"integrity", in.IntegrityResult}, {"insulation", in.InsulationResult}, {"loadbearing", in.LoadbearingResult}}
	out := []string{}
	for _, p := range pairs {
		if p.value != "NOT_APPLICABLE" && (!onlyFailed || p.value == "FAIL") {
			out = append(out, p.name)
		}
	}
	return out
}

func normalizeCriteria(values []string, allowed map[string]bool) ([]string, error) {
	seen, out := map[string]bool{}, []string{}
	for _, raw := range values {
		v := strings.TrimSpace(raw)
		if !allowed[v] {
			return nil, Fail(ErrRetestScope, "判据 %s 不在允许影响范围", v)
		}
		if seen[v] {
			return nil, Fail(ErrRetestScope, "影响判据不可重复: %s", v)
		}
		seen[v] = true
		out = append(out, v)
	}
	if len(out) == 0 {
		return nil, Fail(ErrRetestScope, "影响判据不能为空")
	}
	sort.Strings(out)
	return out, nil
}

func (a *Aggregate) completeExecution(in CompleteTestInput, typ, kind string) (Event, error) {
	in.ExecutionID, in.OperatorID = strings.TrimSpace(in.ExecutionID), strings.TrimSpace(in.OperatorID)
	if in.ExecutionID == "" || in.OperatorID == "" || strings.TrimSpace(in.TemperatureCurveDigest) == "" || strings.TrimSpace(in.RawEvidenceDigest) == "" {
		return Event{}, Fail(ErrInvalidInput, "执行标识、操作者和证据摘要必填")
	}
	if typ == EventRetestCompleted && a.UsedExecutionIDs[in.ExecutionID] {
		return Event{}, Fail(ErrDuplicateID, "execution_id 在案件内已使用")
	}
	if !in.EndedAt.After(in.StartedAt) {
		return Event{}, Fail(ErrInvalidInput, "试验结束时间必须晚于开始时间")
	}
	in.IntegrityResult, in.InsulationResult, in.LoadbearingResult = strings.TrimSpace(in.IntegrityResult), strings.TrimSpace(in.InsulationResult), strings.TrimSpace(in.LoadbearingResult)
	if !validateResult(in.IntegrityResult) || !validateResult(in.InsulationResult) || !validateResult(in.LoadbearingResult) {
		return Event{}, Fail(ErrInvalidInput, "判据结果必须为 PASS、FAIL 或 NOT_APPLICABLE")
	}
	deviations, err := normalizeDeviations(in.DeviationCodes)
	if err != nil {
		return Event{}, err
	}
	impacts := make(map[string][]string, len(deviations))
	allowed := map[string]bool{}
	for _, c := range criteriaFromExecution(in, false) {
		allowed[c] = true
	}
	defaults := criteriaFromExecution(in, true)
	if len(defaults) == 0 {
		defaults = criteriaFromExecution(in, false)
	}
	for _, code := range deviations {
		values := in.DeviationImpacts[code]
		if len(values) == 0 {
			values = defaults
		}
		normalized, err := normalizeCriteria(values, allowed)
		if err != nil {
			return Event{}, err
		}
		impacts[code] = normalized
	}
	for code := range in.DeviationImpacts {
		found := false
		for _, d := range deviations {
			if code == d {
				found = true
				break
			}
		}
		if !found {
			return Event{}, Fail(ErrInvalidInput, "偏差影响引用了未登记代码 %s", code)
		}
	}
	e := TestExecution{ExecutionID: in.ExecutionID, CaseID: a.Case.CaseID, ExecutionKind: kind, StartedAt: in.StartedAt.UTC(), EndedAt: in.EndedAt.UTC(), TemperatureCurveDigest: strings.TrimSpace(in.TemperatureCurveDigest), IntegrityResult: in.IntegrityResult, InsulationResult: in.InsulationResult, LoadbearingResult: in.LoadbearingResult, RawEvidenceDigest: strings.TrimSpace(in.RawEvidenceDigest), DeviationCodes: deviations, DeviationImpacts: impacts, OperatorID: in.OperatorID, RemediationID: in.RemediationID}
	return NewEvent(a.Case.CaseID, a.Case.Revision+1, typ, e.EndedAt, TestCompletedData{Execution: e})
}
