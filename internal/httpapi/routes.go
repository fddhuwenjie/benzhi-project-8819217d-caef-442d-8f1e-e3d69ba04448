package httpapi

import "net/http"

func (a *API) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", a.HealthHandler)
	mux.HandleFunc("POST /api/v1/cases", a.CreateCaseHandler)
	mux.HandleFunc("GET /api/v1/cases/{case_id}", a.GetCaseHandler)
	mux.HandleFunc("POST /api/v1/cases/{case_id}/baseline/freeze", a.FreezeBaselineHandler)
	mux.HandleFunc("POST /api/v1/cases/{case_id}/baseline/correct", a.CorrectBaselineHandler)
	mux.HandleFunc("POST /api/v1/cases/{case_id}/gate", a.EvaluateGateHandler)
	mux.HandleFunc("POST /api/v1/cases/{case_id}/test/start", a.StartTestHandler)
	mux.HandleFunc("POST /api/v1/cases/{case_id}/test/complete", a.CompleteTestHandler)
	mux.HandleFunc("POST /api/v1/cases/{case_id}/remediations", a.SubmitRemediationHandler)
	mux.HandleFunc("POST /api/v1/cases/{case_id}/retest/complete", a.CompleteRetestHandler)
	mux.HandleFunc("POST /api/v1/cases/{case_id}/review", a.ReviewCaseHandler)
	mux.HandleFunc("GET /api/v1/cases/{case_id}/review/readiness", a.ReviewReadinessHandler)
	mux.HandleFunc("POST /api/v1/cases/{case_id}/seal", a.SealCaseHandler)
	mux.HandleFunc("GET /api/v1/cases/{case_id}/timeline", a.TimelineHandler)
	mux.HandleFunc("GET /api/v1/cases/{case_id}/archive/verify", a.VerifyArchiveHandler)
	return protocolMiddleware(securityHeaders(mux))
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}
