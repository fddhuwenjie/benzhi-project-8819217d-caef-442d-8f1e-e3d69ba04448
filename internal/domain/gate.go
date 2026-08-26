package domain

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

type GateInput struct {
	ConditioningStartedAt, ConditioningEndedAt  time.Time
	TemperatureCelsius, RelativeHumidityPercent float64
	FurnaceCalibrationID                        string
	SensorCalibrationIDs                        []string
	PlannedTestAt                               time.Time
	FurnaceCalibration                          *CalibrationEvidence
	SensorCalibrations                          []SensorCalibration
	EvidenceDigest                              string
	EvaluatedAt                                 time.Time
}

func requiredSensorCategories(methodVersion string) []string {
	// 当前支持的方法版本共享耐火试验关键测点；该边界便于后续按方法修订规则。
	_ = methodVersion
	return []string{"furnace_temperature", "pressure", "specimen_temperature"}
}

func calibrationFailures(label string, c CalibrationEvidence, conditioningEnd, planned time.Time) []string {
	f := []string{}
	if strings.TrimSpace(c.CalibrationID) == "" {
		f = append(f, fmt.Sprintf("%s缺少校准标识", label))
	}
	if strings.TrimSpace(c.EvidenceDigest) == "" {
		f = append(f, fmt.Sprintf("%s缺少校准证据摘要", label))
	}
	if c.ValidFrom.IsZero() || c.ValidUntil.IsZero() || !c.ValidUntil.After(c.ValidFrom) {
		return append(f, fmt.Sprintf("%s校准有效期无效", label))
	}
	if c.ValidFrom.After(conditioningEnd) {
		f = append(f, fmt.Sprintf("%s校准在调湿结束时尚未生效", label))
	}
	if c.ValidFrom.After(planned) {
		f = append(f, fmt.Sprintf("%s校准在计划试验时尚未生效", label))
	}
	if c.ValidUntil.Before(conditioningEnd) {
		f = append(f, fmt.Sprintf("%s校准在调湿结束前已过期", label))
	}
	if c.ValidUntil.Before(planned) {
		f = append(f, fmt.Sprintf("%s校准在计划试验前已过期", label))
	}
	return f
}

func (a *Aggregate) EvaluateGate(in GateInput) (Event, error) {
	if err := a.ensureMutable(); err != nil {
		return Event{}, err
	}
	if a.Case.Status != StatusBaselined {
		return Event{}, Fail(ErrInvalidState, "仅 BASELINED 案件可评估门禁")
	}
	f := []string{}
	if in.ConditioningStartedAt.IsZero() || in.ConditioningEndedAt.IsZero() || !in.ConditioningEndedAt.After(in.ConditioningStartedAt) {
		f = append(f, "调湿时间范围无效")
	} else if in.ConditioningEndedAt.Sub(in.ConditioningStartedAt) < 24*time.Hour {
		f = append(f, "调湿持续时间不足24小时")
	}
	if in.TemperatureCelsius < 18 || in.TemperatureCelsius > 27 {
		f = append(f, "调湿温度超出18-27摄氏度")
	}
	if in.RelativeHumidityPercent < 40 || in.RelativeHumidityPercent > 70 {
		f = append(f, "相对湿度超出40%-70%")
	}
	if strings.TrimSpace(in.EvidenceDigest) == "" {
		f = append(f, "缺少调湿证据摘要")
	}

	calibrationValid, coverageValid := true, true
	structured := in.FurnaceCalibration != nil || len(in.SensorCalibrations) > 0 || !in.PlannedTestAt.IsZero()
	if !structured {
		if strings.TrimSpace(in.FurnaceCalibrationID) == "" {
			f = append(f, "缺少炉体校准证据")
			calibrationValid = false
		}
		if len(in.SensorCalibrationIDs) == 0 {
			f = append(f, "缺少传感器校准证据")
			coverageValid = false
		}
	} else {
		if in.PlannedTestAt.IsZero() || !in.PlannedTestAt.After(in.ConditioningEndedAt) {
			return Event{}, Fail(ErrInvalidInput, "planned_test_at 必须晚于 conditioning_ended_at")
		}
		if in.FurnaceCalibration == nil {
			f = append(f, "缺少炉体校准证据")
			calibrationValid = false
		} else {
			ff := calibrationFailures("炉体", *in.FurnaceCalibration, in.ConditioningEndedAt, in.PlannedTestAt)
			f = append(f, ff...)
			calibrationValid = calibrationValid && len(ff) == 0
		}
		sensors := append([]SensorCalibration(nil), in.SensorCalibrations...)
		sort.SliceStable(sensors, func(i, j int) bool {
			if sensors[i].Category == sensors[j].Category {
				return sensors[i].SensorID < sensors[j].SensorID
			}
			return sensors[i].Category < sensors[j].Category
		})
		ids, categories := map[string]bool{}, map[string]bool{}
		for _, sensor := range sensors {
			id, category := strings.TrimSpace(sensor.SensorID), strings.TrimSpace(sensor.Category)
			if id == "" || category == "" {
				return Event{}, Fail(ErrInvalidInput, "sensor_id 和 category 必填")
			}
			if ids[id] {
				f = append(f, fmt.Sprintf("传感器标识重复: %s", id))
				coverageValid = false
			} else {
				ids[id] = true
			}
			if categories[category] {
				f = append(f, fmt.Sprintf("传感器类别重复: %s", category))
				coverageValid = false
			} else {
				categories[category] = true
			}
			ff := calibrationFailures("传感器 "+id, sensor.CalibrationEvidence, in.ConditioningEndedAt, in.PlannedTestAt)
			f = append(f, ff...)
			calibrationValid = calibrationValid && len(ff) == 0
		}
		for _, required := range requiredSensorCategories(a.Case.MethodVersion) {
			if !categories[required] {
				f = append(f, fmt.Sprintf("缺少必需传感器类别: %s", required))
				coverageValid = false
			}
		}
		in.SensorCalibrations = sensors
	}
	g := ConditioningGate{CaseID: a.Case.CaseID, ConditioningStartedAt: in.ConditioningStartedAt.UTC(), ConditioningEndedAt: in.ConditioningEndedAt.UTC(), TemperatureCelsius: in.TemperatureCelsius, RelativeHumidityPercent: in.RelativeHumidityPercent, FurnaceCalibrationID: in.FurnaceCalibrationID, SensorCalibrationIDs: append([]string(nil), in.SensorCalibrationIDs...), PlannedTestAt: in.PlannedTestAt.UTC(), FurnaceCalibration: in.FurnaceCalibration, SensorCalibrations: append([]SensorCalibration(nil), in.SensorCalibrations...), CalibrationValid: calibrationValid, SensorCoverageValid: coverageValid, EvidenceDigest: strings.TrimSpace(in.EvidenceDigest), GateFailures: f, EvaluatedAt: atOrNow(in.EvaluatedAt)}
	return NewEvent(a.Case.CaseID, a.Case.Revision+1, EventGateEvaluated, g.EvaluatedAt, GateEvaluatedData{Gate: g})
}
