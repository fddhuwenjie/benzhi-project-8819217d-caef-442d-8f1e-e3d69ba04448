package httpapi

import (
	"fmt"
	"net/http"
	"strings"
)

func protocolMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tracked := &writeTracker{ResponseWriter: w}
		requestID := strings.TrimSpace(r.Header.Get("X-Request-ID"))
		if len(requestID) > 128 {
			writeClientError(tracked, fmt.Errorf("X-Request-ID 过长"))
			return
		}
		if requestID != "" {
			tracked.Header().Set("X-Request-ID", requestID)
		}
		if r.Method == http.MethodPost {
			contentType := strings.ToLower(r.Header.Get("Content-Type"))
			if contentType != "" && !strings.HasPrefix(contentType, "application/json") {
				var body errorBody
				body.Error.Code = "UNSUPPORTED_MEDIA_TYPE"
				body.Error.Message = "写请求必须使用 application/json"
				writeJSON(tracked, http.StatusUnsupportedMediaType, body)
				return
			}
		}
		defer func() {
			if recover() != nil && !tracked.written {
				writeError(tracked, fmt.Errorf("处理请求时发生异常"))
			}
		}()
		next.ServeHTTP(tracked, r)
	})
}

type writeTracker struct {
	http.ResponseWriter
	written bool
}

func (w *writeTracker) WriteHeader(status int) {
	if w.written {
		return
	}
	w.written = true
	w.ResponseWriter.WriteHeader(status)
}

func (w *writeTracker) Write(b []byte) (int, error) {
	if !w.written {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}
