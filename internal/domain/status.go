package domain

type CaseStatus string

const (
	StatusDraft     CaseStatus = "DRAFT"
	StatusBaselined CaseStatus = "BASELINED"
	StatusReady     CaseStatus = "READY"
	StatusRunning   CaseStatus = "RUNNING"
	StatusSuspended CaseStatus = "SUSPENDED"
	StatusTested    CaseStatus = "TESTED"
	StatusApproved  CaseStatus = "APPROVED"
	StatusSealed    CaseStatus = "SEALED"
)

func (s CaseStatus) Terminal() bool { return s == StatusSealed }
