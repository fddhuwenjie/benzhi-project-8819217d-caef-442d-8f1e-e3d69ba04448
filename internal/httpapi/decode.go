package httpapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"firetest-evidence-governance/internal/application"
)

const maxBodyBytes = 1 << 20

func decodeStrict(w http.ResponseWriter, r *http.Request, dst any) ([]byte, error) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, fmt.Errorf("请求体超过限制或无法读取")
	}
	if len(strings.TrimSpace(string(raw))) == 0 {
		raw = []byte("{}")
	}
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return nil, fmt.Errorf("无效 JSON: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("请求体只能包含一个 JSON 对象")
	}
	return raw, nil
}

func commandMeta(r *http.Request, raw []byte) (application.CommandMeta, error) {
	requestID := strings.TrimSpace(r.Header.Get("X-Request-ID"))
	revisionText := strings.TrimSpace(r.Header.Get("X-Expected-Revision"))
	if revisionText == "" {
		return application.CommandMeta{}, fmt.Errorf("缺少 X-Expected-Revision")
	}
	revision, err := strconv.ParseUint(revisionText, 10, 64)
	if err != nil {
		return application.CommandMeta{}, fmt.Errorf("X-Expected-Revision 必须是非负整数")
	}
	return application.CommandMeta{RequestID: requestID, ExpectedRevision: revision, RawPayload: raw}, nil
}
