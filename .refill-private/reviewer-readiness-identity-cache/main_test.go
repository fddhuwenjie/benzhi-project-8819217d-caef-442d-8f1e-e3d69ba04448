package reviewer_readiness_identity_cache_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"firetest-evidence-governance/internal/application"
	"firetest-evidence-governance/internal/archive"
	"firetest-evidence-governance/internal/domain"
	"firetest-evidence-governance/internal/eventstore"
	"firetest-evidence-governance/internal/httpapi"
)

func TestReviewReadinessCacheIsScopedByReviewer(t *testing.T) {
	root := t.TempDir()
	store, err := eventstore.Open(root + "/store")
	if err != nil {
		t.Fatal(err)
	}
	archiver, err := archive.New(root+"/archives", store)
	if err != nil {
		t.Fatal(err)
	}
	service := application.New(store, archiver)
	t.Cleanup(service.Close)

	_, err = service.Create(context.Background(), application.CommandMeta{
		RequestID:        "create-readiness-cache-case",
		ExpectedRevision: 0,
		RawPayload:       []byte(`{"case_id":"readiness-cache-case"}`),
	}, application.CreateCaseCommand{
		CaseID:              "readiness-cache-case",
		SpecimenID:          "specimen-1",
		SpecimenSource:      "laboratory",
		MethodVersion:       "GB-T-9978.1-2026",
		TargetRatingMinutes: 60,
		ExecutorID:          "executor-1",
		WitnessID:           "witness-1",
	})
	if err != nil {
		t.Fatal(err)
	}

	handler := httpapi.New(service).Handler()
	executorView := requestReadiness(t, handler, "executor-1")
	if len(executorView.PersonnelConflicts) != 1 {
		t.Fatalf("执行人员查询应报告一项人员冲突，实际为 %#v", executorView.PersonnelConflicts)
	}

	independentView := requestReadiness(t, handler, "independent-reviewer")
	if len(independentView.PersonnelConflicts) != 0 {
		t.Fatalf("独立复核人被前一调用方的缓存身份污染: %#v", independentView.PersonnelConflicts)
	}
}

func requestReadiness(t *testing.T, handler http.Handler, reviewerID string) domain.ReviewReadiness {
	t.Helper()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/cases/readiness-cache-case/review/readiness?reviewer_id="+reviewerID, nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("复核就绪度查询状态码为 %d，响应为 %s", response.Code, response.Body.String())
	}
	var readiness domain.ReviewReadiness
	if err := json.Unmarshal(response.Body.Bytes(), &readiness); err != nil {
		t.Fatal(err)
	}
	return readiness
}
