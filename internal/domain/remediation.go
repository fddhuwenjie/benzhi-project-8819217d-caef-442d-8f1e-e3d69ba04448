package domain

import (
	"sort"
	"strings"
	"time"
)

type RemediationInput struct {
	RemediationID, DeviationCode, ImpactAssessment, RootCause, CorrectiveAction string
	RetestCriteria                                                              []string
	EvidenceDigest, SubmittedBy                                                 string
	ReplacesRemediationID, ChangeReason                                         string
	At                                                                          time.Time
}

func (a *Aggregate) SubmitRemediation(in RemediationInput) (Event, error) {
	if err := a.ensureMutable(); err != nil {
		return Event{}, err
	}
	if a.Case.Status != StatusSuspended {
		return Event{}, Fail(ErrInvalidState, "仅 SUSPENDED 案件可提交整改")
	}
	in.RemediationID, in.DeviationCode = strings.TrimSpace(in.RemediationID), strings.TrimSpace(in.DeviationCode)
	if !a.PendingDeviations[in.DeviationCode] {
		return Event{}, Fail(ErrInvalidInput, "偏差代码不在当前影响范围内")
	}
	if in.RemediationID == "" || strings.TrimSpace(in.ImpactAssessment) == "" || strings.TrimSpace(in.RootCause) == "" || strings.TrimSpace(in.CorrectiveAction) == "" || strings.TrimSpace(in.EvidenceDigest) == "" || strings.TrimSpace(in.SubmittedBy) == "" {
		return Event{}, Fail(ErrInvalidInput, "整改资料不完整")
	}
	if a.UsedRemediationIDs[in.RemediationID] {
		return Event{}, Fail(ErrDuplicateID, "remediation_id 在案件内已使用")
	}
	allowed := map[string]bool{}
	for _, c := range a.DeviationImpacts[in.DeviationCode] {
		allowed[c] = true
	}
	if len(allowed) == 0 {
		allowed = map[string]bool{"integrity": true, "insulation": true, "loadbearing": true}
	}
	criteria, err := normalizeCriteria(in.RetestCriteria, allowed)
	if err != nil {
		return Event{}, err
	}
	var current *DeviationRemediation
	for i := range a.Remediations {
		if a.Remediations[i].DeviationCode == in.DeviationCode && a.Remediations[i].Active {
			current = &a.Remediations[i]
		}
	}
	if current != nil {
		if strings.TrimSpace(in.ReplacesRemediationID) != current.RemediationID {
			return Event{}, Fail(ErrInvalidInput, "替换整改必须引用当前有效 remediation_id")
		}
		if strings.TrimSpace(in.ChangeReason) == "" {
			return Event{}, Fail(ErrInvalidInput, "替换整改必须填写 change_reason")
		}
	} else if strings.TrimSpace(in.ReplacesRemediationID) != "" {
		return Event{}, Fail(ErrInvalidInput, "不存在可替换的当前整改")
	}
	at := atOrNow(in.At)
	r := DeviationRemediation{RemediationID: in.RemediationID, CaseID: a.Case.CaseID, DeviationCode: in.DeviationCode, ImpactAssessment: strings.TrimSpace(in.ImpactAssessment), RootCause: strings.TrimSpace(in.RootCause), CorrectiveAction: strings.TrimSpace(in.CorrectiveAction), RetestCriteria: criteria, EvidenceDigest: strings.TrimSpace(in.EvidenceDigest), SubmittedBy: strings.TrimSpace(in.SubmittedBy), Active: true, ReplacesRemediationID: strings.TrimSpace(in.ReplacesRemediationID), ChangeReason: strings.TrimSpace(in.ChangeReason), SubmittedAt: at}
	return NewEvent(a.Case.CaseID, a.Case.Revision+1, EventRemediationSubmitted, at, RemediationSubmittedData{Remediation: r, ReplacedRemediationID: r.ReplacesRemediationID})
}

func (a *Aggregate) CompleteRetest(in CompleteTestInput) (Event, error) {
	if err := a.ensureMutable(); err != nil {
		return Event{}, err
	}
	if a.Case.Status != StatusSuspended {
		return Event{}, Fail(ErrInvalidState, "仅 SUSPENDED 案件可执行定向复验")
	}
	if strings.TrimSpace(in.RemediationID) == "" {
		return Event{}, Fail(ErrInvalidInput, "remediation_id 必填")
	}
	var remediation *DeviationRemediation
	for i := range a.Remediations {
		if a.Remediations[i].RemediationID == in.RemediationID && a.Remediations[i].Active {
			remediation = &a.Remediations[i]
			break
		}
	}
	if remediation == nil {
		return Event{}, Fail(ErrRetestScope, "未知或已失效的 remediation_id")
	}
	if !a.PendingDeviations[remediation.DeviationCode] {
		return Event{}, Fail(ErrRetestScope, "整改对应偏差已闭环")
	}
	allowed := map[string]bool{}
	for _, c := range remediation.RetestCriteria {
		allowed[c] = true
	}
	results := map[string]string{"integrity": in.IntegrityResult, "insulation": in.InsulationResult, "loadbearing": in.LoadbearingResult}
	for _, c := range []string{"integrity", "insulation", "loadbearing"} {
		v := strings.TrimSpace(results[c])
		if allowed[c] && v == "NOT_APPLICABLE" {
			return Event{}, Fail(ErrRetestScope, "整改影响判据 %s 必须提交复验结果", c)
		}
		if !allowed[c] && v != "NOT_APPLICABLE" {
			return Event{}, Fail(ErrRetestScope, "%s 不在该整改允许复验范围", c)
		}
	}
	if strings.TrimSpace(in.RawEvidenceDigest) == "" {
		return Event{}, Fail(ErrInvalidInput, "复验证据摘要必填")
	}
	in.RemediationID = remediation.RemediationID
	if len(in.DeviationCodes) > 0 {
		// 新偏差的影响范围必须保持确定顺序，供后续整改引用。
		for code, criteria := range in.DeviationImpacts {
			sort.Strings(criteria)
			in.DeviationImpacts[code] = criteria
		}
	}
	return a.completeExecution(in, EventRetestCompleted, "TARGETED_RETEST")
}
