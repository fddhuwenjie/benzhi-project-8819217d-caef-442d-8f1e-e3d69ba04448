package domain

import (
	"fmt"
	"strings"
	"time"
)

var validRatings = map[int]bool{30: true, 60: true, 90: true, 120: true, 180: true, 240: true}

type CreateCaseInput struct {
	CaseID, SpecimenID, SpecimenSource, MethodVersion string
	TargetRatingMinutes                               int
	ExecutorID, WitnessID                             string
	At                                                time.Time
}

func CreateCase(in CreateCaseInput) (Event, error) {
	if strings.TrimSpace(in.CaseID) == "" || strings.TrimSpace(in.SpecimenID) == "" || strings.TrimSpace(in.SpecimenSource) == "" {
		return Event{}, Fail(ErrInvalidInput, "case_id、specimen_id 和 specimen_source 必填")
	}
	if in.TargetRatingMinutes <= 0 {
		return Event{}, Fail(ErrInvalidInput, "target_rating_minutes 必须大于零")
	}
	if in.MethodVersion == "" {
		return Event{}, Fail(ErrInvalidInput, "method_version 必填")
	}
	if in.ExecutorID == "" || in.WitnessID == "" || in.ExecutorID == in.WitnessID {
		return Event{}, Fail(ErrInvalidInput, "执行人员与见证人员必须填写且相互独立")
	}
	d := CaseCreatedData{SpecimenID: in.SpecimenID, SpecimenSource: in.SpecimenSource, MethodVersion: in.MethodVersion, TargetRatingMinutes: in.TargetRatingMinutes, ExecutorID: in.ExecutorID, WitnessID: in.WitnessID}
	return NewEvent(in.CaseID, 1, EventCaseCreated, atOrNow(in.At), d)
}

func (a *Aggregate) FreezeBaseline(at time.Time) (Event, error) {
	if err := a.ensureMutable(); err != nil {
		return Event{}, err
	}
	if a.Case.Status != StatusDraft {
		return Event{}, Fail(ErrInvalidState, "仅 DRAFT 案件可冻结基线")
	}
	if a.Case.SpecimenID == "" || a.Case.SpecimenSource == "" || a.Case.MethodVersion == "" {
		return Event{}, Fail(ErrInvalidInput, "试样基线资料不完整")
	}
	return NewEvent(a.Case.CaseID, a.Case.Revision+1, EventBaselineFrozen, atOrNow(at), BaselineFrozenData{})
}

type CorrectBaselineInput struct {
	SpecimenSource      *string
	MethodVersion       *string
	TargetRatingMinutes *int
	Reason              string
	OperatorID          string
	At                  time.Time
}

func (a *Aggregate) CorrectBaseline(in CorrectBaselineInput) (Event, error) {
	if err := a.ensureMutable(); err != nil {
		return Event{}, err
	}
	if a.Case.Status != StatusDraft || !a.BaselineCorrectionAuthorized {
		return Event{}, Fail(ErrInvalidState, "仅复核退回 BASELINE 后的 DRAFT 案件可更正基线")
	}
	reason, operator := strings.TrimSpace(in.Reason), strings.TrimSpace(in.OperatorID)
	if reason == "" || operator == "" {
		return Event{}, Fail(ErrInvalidInput, "correction_reason 和 operator_id 必填")
	}
	changes := make([]BaselineFieldChange, 0, 3)
	if in.SpecimenSource != nil {
		v := strings.TrimSpace(*in.SpecimenSource)
		if v == "" {
			return Event{}, Fail(ErrInvalidInput, "specimen_source 不能为空")
		}
		if v != a.Case.SpecimenSource {
			changes = append(changes, BaselineFieldChange{Field: "specimen_source", OldValue: a.Case.SpecimenSource, NewValue: v})
		}
	}
	if in.MethodVersion != nil {
		v := strings.TrimSpace(*in.MethodVersion)
		if v == "" {
			return Event{}, Fail(ErrInvalidInput, "method_version 不能为空")
		}
		if v != a.Case.MethodVersion {
			changes = append(changes, BaselineFieldChange{Field: "method_version", OldValue: a.Case.MethodVersion, NewValue: v})
		}
	}
	if in.TargetRatingMinutes != nil {
		v := *in.TargetRatingMinutes
		if !validRatings[v] {
			return Event{}, Fail(ErrInvalidInput, "target_rating_minutes 无效，允许值为 30、60、90、120、180、240")
		}
		if v != a.Case.TargetRatingMinutes {
			changes = append(changes, BaselineFieldChange{Field: "target_rating_minutes", OldValue: a.Case.TargetRatingMinutes, NewValue: v})
		}
	}
	if len(changes) == 0 {
		return Event{}, Fail(ErrNoChanges, "基线更正未包含发生变化的字段")
	}
	for _, c := range changes {
		if fmt.Sprint(c.OldValue) == fmt.Sprint(c.NewValue) {
			return Event{}, Fail(ErrNoChanges, "基线字段没有变化")
		}
	}
	return NewEvent(a.Case.CaseID, a.Case.Revision+1, EventBaselineCorrected, atOrNow(in.At), BaselineCorrectedData{Changes: changes, Reason: reason, OperatorID: operator})
}
