package missing_archive_internal_error

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"firetest-evidence-governance/internal/application"
	"firetest-evidence-governance/internal/archive"
	"firetest-evidence-governance/internal/eventstore"
	"firetest-evidence-governance/internal/httpapi"
)

func TestMissingArchiveIsNotReportedAsInternalError(t *testing.T) {
	const testName = "TestMissingArchiveIsNotReportedAsInternalError"
	root := t.TempDir()
	store, err := eventstore.Open(filepath.Join(root, "store"))
	if err != nil {
		t.Fatal(err)
	}
	archiver, err := archive.New(filepath.Join(root, "archives"), store)
	if err != nil {
		t.Fatal(err)
	}
	service := application.New(store, archiver)
	defer service.Close()
	_, err = service.Create(context.Background(), application.CommandMeta{
		RequestID: "request-1", ExpectedRevision: 0, RawPayload: []byte(`{"case_id":"no-archive"}`),
	}, application.CreateCaseCommand{
		CaseID: "no-archive", SpecimenID: "specimen", SpecimenSource: "lab",
		MethodVersion: "v1", TargetRatingMinutes: 30, ExecutorID: "executor", WitnessID: "witness",
	})
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodGet, "/api/v1/cases/no-archive/archive/verify", nil)
	response := httptest.NewRecorder()
	httpapi.New(service).Handler().ServeHTTP(response, request)
	if response.Code != http.StatusNotFound {
		t.Fatalf("%s: 尚未生成证据包应返回 404，实际为 %d: %s", testName, response.Code, response.Body.String())
	}
}
