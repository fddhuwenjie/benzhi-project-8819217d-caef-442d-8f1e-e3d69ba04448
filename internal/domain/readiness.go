package domain

import (
	"sort"
	"strings"
)

func check(category string, revisions []uint64, reasons ...string) ReviewCheck {
	if reasons == nil {
		reasons = []string{}
	}
	return ReviewCheck{Category: category, Passed: len(reasons) == 0, EventRevisions: append([]uint64(nil), revisions...), Reasons: reasons}
}

func (a *Aggregate) ReviewReadiness(candidateReviewerID string) (ReviewReadiness, error) {
	candidateReviewerID = strings.TrimSpace(candidateReviewerID)
	if candidateReviewerID == "" {
		return ReviewReadiness{}, Fail(ErrInvalidInput, "reviewer_id 查询参数必填")
	}
	checks := make([]ReviewCheck, 0, 5)
	baselineReasons := []string{}
	if len(a.EvidenceRevisions["baseline"]) == 0 || a.Case.SpecimenSource == "" || a.Case.MethodVersion == "" {
		baselineReasons = append(baselineReasons, "基线尚未冻结或资料不完整")
	}
	checks = append(checks, check("BASELINE", a.EvidenceRevisions["baseline"], baselineReasons...))
	calibrationReasons := []string{}
	if a.Gate == nil {
		calibrationReasons = append(calibrationReasons, "缺少调湿与校准门禁评估")
	} else {
		calibrationReasons = append(calibrationReasons, a.Gate.GateFailures...)
	}
	checks = append(checks, check("CALIBRATION", a.EvidenceRevisions["calibration"], calibrationReasons...))
	formalReasons := []string{}
	formalFound := false
	for _, execution := range a.Executions {
		if execution.ExecutionKind == "FULL" {
			formalFound = true
			break
		}
	}
	if !formalFound {
		formalReasons = append(formalReasons, "缺少正式试验完成证据")
	}
	if a.ActiveSession != nil {
		formalReasons = append(formalReasons, "正式试验会话尚未闭合")
	}
	checks = append(checks, check("TEST", a.EvidenceRevisions["test"], formalReasons...))
	remediationReasons := []string{}
	for _, code := range a.PendingList() {
		missing := append([]string(nil), a.DeviationImpacts[code]...)
		for _, r := range a.Remediations {
			if r.DeviationCode == code && r.Active {
				if r.VerifiedAt != nil {
					missing = nil
				} else {
					missing = append([]string(nil), r.RetestCriteria...)
				}
			}
		}
		if len(missing) == 0 {
			remediationReasons = append(remediationReasons, "偏差 "+code+" 尚未取得有效整改")
		} else {
			remediationReasons = append(remediationReasons, "偏差 "+code+" 尚缺判据: "+strings.Join(missing, ","))
		}
	}
	checks = append(checks, check("REMEDIATION", a.EvidenceRevisions["remediation"], remediationReasons...))
	retestReasons := []string{}
	if len(a.Remediations) > 0 {
		if len(a.EvidenceRevisions["retest"]) == 0 {
			retestReasons = append(retestReasons, "缺少定向复验完成证据")
		}
		for _, r := range a.Remediations {
			if r.Active && r.VerifiedAt == nil {
				retestReasons = append(retestReasons, "整改 "+r.RemediationID+" 尚未验证")
			}
		}
	}
	checks = append(checks, check("TARGETED_RETEST", a.EvidenceRevisions["retest"], retestReasons...))

	roleSet := map[string]bool{}
	if candidateReviewerID == a.Case.ExecutorID {
		roleSet["EXECUTOR"] = true
	}
	if candidateReviewerID == a.Case.WitnessID {
		roleSet["WITNESS"] = true
	}
	if a.ActiveSession != nil && candidateReviewerID == a.ActiveSession.OperatorID {
		roleSet["TEST_OPERATOR"] = true
	}
	for _, execution := range a.Executions {
		if candidateReviewerID == execution.OperatorID {
			roleSet["TEST_OPERATOR"] = true
		}
	}
	roles := make([]string, 0, len(roleSet))
	for role := range roleSet {
		roles = append(roles, role)
	}
	sort.Strings(roles)
	conflicts := []PersonnelConflict{}
	if len(roles) > 0 {
		conflicts = append(conflicts, PersonnelConflict{PersonID: candidateReviewerID, Roles: roles})
	}
	qualification := a.AssessQualification()
	approvable := a.Case.Status == StatusTested && qualification.Eligible && len(conflicts) == 0
	stage := ""
	for i, c := range checks {
		if !c.Passed {
			approvable = false
			switch i {
			case 0:
				stage = "BASELINE"
			case 1:
				stage = "CALIBRATION"
			case 2:
				stage = "TEST"
			default:
				stage = "REMEDIATION"
			}
			break
		}
	}
	return ReviewReadiness{CaseID: a.Case.CaseID, Revision: a.Case.Revision, Checks: checks, PersonnelConflicts: conflicts, Approvable: approvable, SuggestedReturnStage: stage, Qualification: qualification}, nil
}
