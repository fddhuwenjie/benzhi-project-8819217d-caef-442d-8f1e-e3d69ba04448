package domain

import "fmt"

type QualificationAssessment struct {
	Eligible         bool              `json:"eligible"`
	RatingMinutes    int               `json:"rating_minutes"`
	EffectiveResults map[string]string `json:"effective_results"`
	Reasons          []string          `json:"reasons"`
}

func (a *Aggregate) AssessQualification() QualificationAssessment {
	assessment := QualificationAssessment{Eligible: true, RatingMinutes: a.Case.TargetRatingMinutes, EffectiveResults: map[string]string{}, Reasons: []string{}}
	criteria := []string{"integrity", "insulation", "loadbearing"}
	for _, execution := range a.Executions {
		for _, criterion := range criteria {
			result := resultFor(execution, criterion)
			if result != "" && result != "NOT_APPLICABLE" {
				assessment.EffectiveResults[criterion] = result
			}
		}
	}
	for _, criterion := range criteria {
		result, ok := assessment.EffectiveResults[criterion]
		if !ok {
			assessment.Eligible = false
			assessment.Reasons = append(assessment.Reasons, fmt.Sprintf("缺少 %s 的有效判据结果", criterion))
			continue
		}
		if result != "PASS" {
			assessment.Eligible = false
			assessment.Reasons = append(assessment.Reasons, fmt.Sprintf("%s 的最终结果不是 PASS", criterion))
		}
	}
	if len(a.PendingDeviations) > 0 {
		assessment.Eligible = false
		assessment.Reasons = append(assessment.Reasons, "仍有未闭环偏差")
	}
	if a.Gate == nil || len(a.Gate.GateFailures) > 0 {
		assessment.Eligible = false
		assessment.Reasons = append(assessment.Reasons, "调湿与校准门禁未通过")
	}
	return assessment
}
