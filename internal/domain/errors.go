package domain

import "fmt"

type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

func Fail(code, format string, args ...any) error {
	return &Error{Code: code, Message: fmt.Sprintf(format, args...)}
}

func ErrorCode(err error) string {
	if e, ok := err.(*Error); ok {
		return e.Code
	}
	return "INTERNAL_ERROR"
}

const (
	ErrInvalidInput     = "INVALID_INPUT"
	ErrInvalidState     = "INVALID_STATE"
	ErrConflict         = "REVISION_CONFLICT"
	ErrNotFound         = "CASE_NOT_FOUND"
	ErrSealed           = "CASE_SEALED"
	ErrReviewerConflict = "REVIEWER_NOT_INDEPENDENT"
	ErrGateFailed       = "GATE_FAILED"
	ErrRetestScope      = "INVALID_RETEST_SCOPE"
	ErrNoChanges        = "NO_BASELINE_CHANGES"
	ErrSessionMismatch  = "TEST_SESSION_MISMATCH"
	ErrDurationTooShort = "TEST_DURATION_TOO_SHORT"
	ErrDuplicateID      = "DUPLICATE_ID"
	ErrArchiveNotFound  = "ARCHIVE_NOT_FOUND"
)
