package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strconv"
	"time"
)

func runSelfCheck(c config) error {
	dir, err := os.MkdirTemp("", "firetest-self-check-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	c.dataDir = dir
	rt, err := buildRuntime(c)
	if err != nil {
		return err
	}
	defer rt.close()
	listener, err := net.Listen("tcp", c.addr)
	if err != nil {
		return fmt.Errorf("自检监听失败: %w", err)
	}
	serveErr := make(chan error, 1)
	go func() { serveErr <- rt.server.Serve(listener) }()
	baseURL := "http://" + listener.Addr().String()
	client := &http.Client{Timeout: 5 * time.Second}
	now := time.Date(2026, 1, 15, 8, 0, 0, 0, time.UTC)
	caseID := "SELF-CHECK-001"
	steps := []struct {
		path     string
		revision uint64
		body     any
		want     int
	}{
		{"/api/v1/cases", 0, map[string]any{"case_id": caseID, "specimen_id": "SPEC-001", "specimen_source": "自检试样库", "method_version": "GB-T-9978.1-2026", "target_rating_minutes": 60, "executor_id": "executor-a", "witness_id": "witness-b", "created_at": now}, 201},
		{"/api/v1/cases/" + caseID + "/baseline/freeze", 1, map[string]any{}, 200},
		{"/api/v1/cases/" + caseID + "/gate", 2, map[string]any{"conditioning_started_at": now, "conditioning_ended_at": now.Add(48 * time.Hour), "planned_test_at": now.Add(50 * time.Hour), "temperature_celsius": 23.0, "relative_humidity_percent": 50.0, "furnace_calibration": map[string]any{"calibration_id": "FURNACE-CAL-1", "valid_from": now.Add(-time.Hour), "valid_until": now.Add(72 * time.Hour), "evidence_digest": "sha256:furnace-cal"}, "sensor_calibrations": []map[string]any{{"sensor_id": "SENSOR-1", "category": "furnace_temperature", "calibration_id": "SENSOR-CAL-1", "valid_from": now.Add(-time.Hour), "valid_until": now.Add(72 * time.Hour), "evidence_digest": "sha256:sensor-1"}, {"sensor_id": "SENSOR-2", "category": "pressure", "calibration_id": "SENSOR-CAL-2", "valid_from": now.Add(-time.Hour), "valid_until": now.Add(72 * time.Hour), "evidence_digest": "sha256:sensor-2"}, {"sensor_id": "SENSOR-3", "category": "specimen_temperature", "calibration_id": "SENSOR-CAL-3", "valid_from": now.Add(-time.Hour), "valid_until": now.Add(72 * time.Hour), "evidence_digest": "sha256:sensor-3"}}, "evidence_digest": "sha256:conditioning", "evaluated_at": now.Add(49 * time.Hour)}, 200},
		{"/api/v1/cases/" + caseID + "/test/start", 3, map[string]any{"execution_id": "EXEC-1", "operator_id": "executor-a", "started_at": now.Add(50 * time.Hour)}, 200},
		{"/api/v1/cases/" + caseID + "/test/complete", 4, map[string]any{"execution_id": "EXEC-1", "started_at": now.Add(50 * time.Hour), "ended_at": now.Add(51 * time.Hour), "temperature_curve_digest": "sha256:curve-1", "integrity_result": "FAIL", "insulation_result": "PASS", "loadbearing_result": "PASS", "raw_evidence_digest": "sha256:raw-1", "deviation_codes": []string{"integrity"}, "operator_id": "executor-a"}, 200},
		{"/api/v1/cases/" + caseID + "/remediations", 5, map[string]any{"remediation_id": "REM-1", "deviation_code": "integrity", "impact_assessment": "完整性判据受传感器漂移影响", "root_cause": "传感器连接松动", "corrective_action": "重新固定并校准传感器", "retest_criteria": []string{"integrity"}, "evidence_digest": "sha256:remediation", "submitted_by": "executor-a", "submitted_at": now.Add(52 * time.Hour)}, 200},
		{"/api/v1/cases/" + caseID + "/retest/complete", 6, map[string]any{"execution_id": "EXEC-2", "remediation_id": "REM-1", "started_at": now.Add(53 * time.Hour), "ended_at": now.Add(54 * time.Hour), "temperature_curve_digest": "sha256:curve-2", "integrity_result": "PASS", "insulation_result": "NOT_APPLICABLE", "loadbearing_result": "NOT_APPLICABLE", "raw_evidence_digest": "sha256:raw-2", "deviation_codes": []string{}, "operator_id": "executor-a"}, 200},
		{"/api/v1/cases/" + caseID + "/review", 7, map[string]any{"reviewer_id": "reviewer-c", "baseline_verified": true, "calibration_verified": true, "test_verified": true, "remediation_verified": true, "decision": "APPROVE", "qualification": "QUALIFIED_60_MINUTES", "notes": "自检独立复核通过", "reviewed_at": now.Add(55 * time.Hour)}, 200},
		{"/api/v1/cases/" + caseID + "/seal", 8, map[string]any{}, 200},
	}
	for i, step := range steps {
		if err := postSelfCheck(client, baseURL+step.path, "self-check-"+strconv.Itoa(i+1), step.revision, step.body, step.want); err != nil {
			return err
		}
	}
	var verify struct {
		Valid bool `json:"valid"`
	}
	if err := getSelfCheck(client, baseURL+"/api/v1/cases/"+caseID+"/archive/verify", &verify); err != nil {
		return err
	}
	if !verify.Valid {
		return fmt.Errorf("自检封存验证未通过")
	}
	var view struct {
		Case struct {
			Status   string `json:"status"`
			Revision uint64 `json:"revision"`
		} `json:"case"`
	}
	if err := getSelfCheck(client, baseURL+"/api/v1/cases/"+caseID, &view); err != nil {
		return err
	}
	if view.Case.Status != "SEALED" || view.Case.Revision != 9 {
		return fmt.Errorf("自检终态异常: %s revision=%d", view.Case.Status, view.Case.Revision)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := rt.server.Shutdown(ctx); err != nil {
		return err
	}
	fmt.Println("自检通过：耐火试验案件已完成偏差整改、独立复核、封存及重放验证")
	return nil
}

func postSelfCheck(client *http.Client, url, requestID string, revision uint64, body any, want int) error {
	b, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Request-ID", requestID)
	req.Header.Set("X-Expected-Revision", strconv.FormatUint(revision, 10))
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	response, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if resp.StatusCode != want {
		return fmt.Errorf("自检请求 %s: want %d got %d: %s", url, want, resp.StatusCode, string(response))
	}
	return nil
}
func getSelfCheck(client *http.Client, url string, dst any) error {
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("自检查询 %s: %d %s", url, resp.StatusCode, string(b))
	}
	return json.NewDecoder(resp.Body).Decode(dst)
}
