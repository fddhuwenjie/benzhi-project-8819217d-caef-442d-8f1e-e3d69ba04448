package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"firetest-evidence-governance/internal/application"
	"firetest-evidence-governance/internal/domain"
	"firetest-evidence-governance/internal/eventstore"
)

type errorBody struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func writeRaw(w http.ResponseWriter, status int, b []byte, replayed bool) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if replayed {
		w.Header().Set("Idempotent-Replay", "true")
	}
	w.WriteHeader(status)
	_, _ = w.Write(append(b, '\n'))
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	code := "INTERNAL_ERROR"
	message := "服务内部错误"
	var de *domain.Error
	if errors.As(err, &de) {
		code = de.Code
		message = de.Message
		switch de.Code {
		case domain.ErrInvalidInput, domain.ErrGateFailed, domain.ErrRetestScope, domain.ErrNoChanges, domain.ErrDurationTooShort:
			status = 400
		case domain.ErrNotFound:
			status = 404
		case domain.ErrConflict, domain.ErrInvalidState, domain.ErrSealed, domain.ErrReviewerConflict, domain.ErrSessionMismatch, domain.ErrDuplicateID:
			status = 409
		}
	}
	if errors.Is(err, eventstore.ErrNotFound) {
		status = 404
		code = domain.ErrNotFound
		message = "案件不存在"
	}
	if errors.Is(err, eventstore.ErrStorageIntegrity) {
		status = 500
		code = "STORAGE_INTEGRITY"
		message = "事件存储完整性校验失败"
	}
	if errors.Is(err, eventstore.ErrIdempotencyConflict) {
		status = 409
		code = "IDEMPOTENCY_CONFLICT"
		message = "request_id 已用于不同请求"
	}
	if errors.Is(err, application.ErrMailboxOverloaded) {
		status = 429
		code = "CASE_OVERLOADED"
		message = "案件命令队列已满，请稍后重试"
	}
	if errors.Is(err, application.ErrServiceClosed) {
		status = 503
		code = "SERVICE_CLOSED"
		message = "服务正在停止"
	}
	var body errorBody
	body.Error.Code = code
	body.Error.Message = message
	writeJSON(w, status, body)
}
