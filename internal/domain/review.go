package domain

import "time"

type ReviewInput struct {
	ReviewerID                                                               string
	BaselineVerified, CalibrationVerified, TestVerified, RemediationVerified bool
	Decision, ReturnStage, Qualification, Notes                              string
	ReviewedAt                                                               time.Time
}

func (a *Aggregate) ReviewCase(in ReviewInput) (Event, error) {
	if err := a.ensureMutable(); err != nil {
		return Event{}, err
	}
	if a.Case.Status != StatusTested {
		return Event{}, Fail(ErrInvalidState, "仅 TESTED 案件可复核")
	}
	conflict := in.ReviewerID == "" || in.ReviewerID == a.Case.ExecutorID || in.ReviewerID == a.Case.WitnessID
	for _, execution := range a.Executions {
		if execution.OperatorID == in.ReviewerID {
			conflict = true
		}
	}
	if conflict {
		return Event{}, Fail(ErrReviewerConflict, "复核人员必须与执行和见证人员不同")
	}
	if in.Decision != "APPROVE" && in.Decision != "RETURN" {
		return Event{}, Fail(ErrInvalidInput, "decision 必须为 APPROVE 或 RETURN")
	}
	if in.Decision == "APPROVE" && (!in.BaselineVerified || !in.CalibrationVerified || !in.TestVerified || (len(a.Remediations) > 0 && !in.RemediationVerified)) {
		return Event{}, Fail(ErrInvalidInput, "批准前必须逐项核验全部适用证据")
	}
	if in.Decision == "APPROVE" && in.Qualification == "" {
		return Event{}, Fail(ErrInvalidInput, "批准时 qualification 必填")
	}
	if in.Decision == "APPROVE" {
		assessment := a.AssessQualification()
		if !assessment.Eligible {
			return Event{}, Fail(ErrInvalidInput, "案件不满足资格判据: %v", assessment.Reasons)
		}
	}
	if in.Decision == "RETURN" {
		valid := map[string]bool{"BASELINE": true, "CALIBRATION": true, "TEST": true, "REMEDIATION": true}
		if !valid[in.ReturnStage] {
			return Event{}, Fail(ErrInvalidInput, "退回阶段无效")
		}
		if in.ReturnStage == "REMEDIATION" && len(a.Remediations) == 0 {
			return Event{}, Fail(ErrInvalidInput, "案件没有可退回的整改记录")
		}
	}
	r := Review{ReviewerID: in.ReviewerID, BaselineVerified: in.BaselineVerified, CalibrationVerified: in.CalibrationVerified, TestVerified: in.TestVerified, RemediationVerified: in.RemediationVerified, Decision: in.Decision, ReturnStage: in.ReturnStage, Qualification: in.Qualification, Notes: in.Notes, ReviewedAt: atOrNow(in.ReviewedAt)}
	typ := EventReviewReturned
	if in.Decision == "APPROVE" {
		typ = EventReviewApproved
	}
	return NewEvent(a.Case.CaseID, a.Case.Revision+1, typ, r.ReviewedAt, ReviewData{Review: r})
}
