package httpapi

import (
	"net/http"

	"firetest-evidence-governance/internal/application"
)

type API struct{ service *application.Service }

func New(service *application.Service) *API { return &API{service: service} }

func (a *API) HealthHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]string{"status": "ok"})
}
func (a *API) CreateCaseHandler(w http.ResponseWriter, r *http.Request) {
	var c application.CreateCaseCommand
	raw, err := decodeStrict(w, r, &c)
	if err != nil {
		writeClientError(w, err)
		return
	}
	meta, err := commandMeta(r, raw)
	if err != nil {
		writeClientError(w, err)
		return
	}
	result, err := a.service.Create(r.Context(), meta, c)
	a.commandResponse(w, result, err)
}
func (a *API) GetCaseHandler(w http.ResponseWriter, r *http.Request) {
	v, err := a.service.Get(r.PathValue("case_id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, v)
}
func (a *API) FreezeBaselineHandler(w http.ResponseWriter, r *http.Request) {
	a.emptyCommand(w, r, func(meta application.CommandMeta) (application.CommandResult, error) {
		return a.service.FreezeBaseline(r.Context(), r.PathValue("case_id"), meta)
	})
}
func (a *API) CorrectBaselineHandler(w http.ResponseWriter, r *http.Request) {
	var c application.CorrectBaselineCommand
	a.typedCommand(w, r, &c, func(m application.CommandMeta) (application.CommandResult, error) {
		return a.service.CorrectBaseline(r.Context(), r.PathValue("case_id"), m, c)
	})
}
func (a *API) EvaluateGateHandler(w http.ResponseWriter, r *http.Request) {
	var c application.GateCommand
	a.typedCommand(w, r, &c, func(m application.CommandMeta) (application.CommandResult, error) {
		return a.service.EvaluateGate(r.Context(), r.PathValue("case_id"), m, c)
	})
}
func (a *API) StartTestHandler(w http.ResponseWriter, r *http.Request) {
	var c application.StartCommand
	a.typedCommand(w, r, &c, func(m application.CommandMeta) (application.CommandResult, error) {
		return a.service.StartTest(r.Context(), r.PathValue("case_id"), m, c)
	})
}
func (a *API) CompleteTestHandler(w http.ResponseWriter, r *http.Request) {
	var c application.CompleteCommand
	a.typedCommand(w, r, &c, func(m application.CommandMeta) (application.CommandResult, error) {
		return a.service.CompleteTest(r.Context(), r.PathValue("case_id"), m, c)
	})
}
func (a *API) SubmitRemediationHandler(w http.ResponseWriter, r *http.Request) {
	var c application.RemediationCommand
	a.typedCommand(w, r, &c, func(m application.CommandMeta) (application.CommandResult, error) {
		return a.service.SubmitRemediation(r.Context(), r.PathValue("case_id"), m, c)
	})
}
func (a *API) CompleteRetestHandler(w http.ResponseWriter, r *http.Request) {
	var c application.CompleteCommand
	a.typedCommand(w, r, &c, func(m application.CommandMeta) (application.CommandResult, error) {
		return a.service.CompleteRetest(r.Context(), r.PathValue("case_id"), m, c)
	})
}
func (a *API) ReviewCaseHandler(w http.ResponseWriter, r *http.Request) {
	var c application.ReviewCommand
	a.typedCommand(w, r, &c, func(m application.CommandMeta) (application.CommandResult, error) {
		return a.service.Review(r.Context(), r.PathValue("case_id"), m, c)
	})
}
func (a *API) ReviewReadinessHandler(w http.ResponseWriter, r *http.Request) {
	v, err := a.service.ReviewReadiness(r.PathValue("case_id"), r.URL.Query().Get("reviewer_id"))
	if err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("ETag", revisionETag(v.Revision))
	writeJSON(w, 200, v)
}
func (a *API) SealCaseHandler(w http.ResponseWriter, r *http.Request) {
	a.emptyCommand(w, r, func(meta application.CommandMeta) (application.CommandResult, error) {
		return a.service.Seal(r.Context(), r.PathValue("case_id"), meta)
	})
}
func (a *API) TimelineHandler(w http.ResponseWriter, r *http.Request) {
	v, err := a.service.Timeline(r.PathValue("case_id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"case_id": r.PathValue("case_id"), "events": v})
}
func (a *API) VerifyArchiveHandler(w http.ResponseWriter, r *http.Request) {
	v, err := a.service.Verify(r.PathValue("case_id"))
	if err != nil {
		writeError(w, err)
		return
	}
	status := 200
	if !v.Valid {
		status = 409
	}
	writeJSON(w, status, v)
}

func writeClientError(w http.ResponseWriter, err error) {
	var body errorBody
	body.Error.Code = "INVALID_REQUEST"
	body.Error.Message = err.Error()
	writeJSON(w, 400, body)
}
func (a *API) commandResponse(w http.ResponseWriter, result application.CommandResult, err error) {
	if err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("ETag", revisionETag(result.Revision))
	writeRaw(w, result.StatusCode, result.Body, result.Replayed)
}
func revisionETag(r uint64) string {
	const digits = "0123456789"
	if r == 0 {
		return `"rev-0"`
	}
	b := make([]byte, 0, 20)
	for r > 0 {
		b = append(b, digits[r%10])
		r /= 10
	}
	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}
	return `"rev-` + string(b) + `"`
}
func (a *API) emptyCommand(w http.ResponseWriter, r *http.Request, fn func(application.CommandMeta) (application.CommandResult, error)) {
	var empty struct{}
	a.typedCommand(w, r, &empty, fn)
}
func (a *API) typedCommand(w http.ResponseWriter, r *http.Request, dst any, fn func(application.CommandMeta) (application.CommandResult, error)) {
	raw, err := decodeStrict(w, r, dst)
	if err != nil {
		writeClientError(w, err)
		return
	}
	meta, err := commandMeta(r, raw)
	if err != nil {
		writeClientError(w, err)
		return
	}
	result, err := fn(meta)
	a.commandResponse(w, result, err)
}
