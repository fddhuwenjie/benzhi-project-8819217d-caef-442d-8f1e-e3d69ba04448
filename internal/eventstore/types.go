package eventstore

import (
	"encoding/json"
	"errors"
	"time"

	"firetest-evidence-governance/internal/domain"
)

var (
	ErrNotFound            = errors.New("案件不存在")
	ErrRevisionConflict    = errors.New("案件修订冲突")
	ErrIdempotencyConflict = errors.New("request_id 已被其他请求使用")
	ErrStorageIntegrity    = errors.New("事件存储完整性校验失败")
)

type IdempotencyRecord struct {
	RequestID   string          `json:"request_id"`
	Fingerprint string          `json:"fingerprint"`
	StatusCode  int             `json:"status_code"`
	Response    json.RawMessage `json:"response"`
	Revision    uint64          `json:"revision"`
	StoredAt    time.Time       `json:"stored_at"`
}

type Commit struct {
	CaseID           string
	ExpectedRevision uint64
	Events           []domain.Event
	Idempotency      IdempotencyRecord
}

type TimelineItem struct {
	Revision       uint64          `json:"revision"`
	Type           string          `json:"type"`
	OccurredAt     time.Time       `json:"occurred_at"`
	Digest         string          `json:"digest"`
	PreviousDigest string          `json:"previous_digest"`
	Data           json.RawMessage `json:"data"`
}

type Integrity struct {
	CaseID    string `json:"case_id"`
	Revision  uint64 `json:"revision"`
	ChainHead string `json:"chain_head"`
	Valid     bool   `json:"valid"`
}
