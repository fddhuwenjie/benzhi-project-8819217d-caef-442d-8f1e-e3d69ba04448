package domain

import "time"

func (a *Aggregate) Seal(manifest SealManifest, at time.Time) (Event, error) {
	if a.Case.Status != StatusApproved {
		return Event{}, Fail(ErrInvalidState, "仅 APPROVED 案件可封存")
	}
	if manifest.CaseID != a.Case.CaseID || manifest.FinalRevision != a.Case.Revision {
		return Event{}, Fail(ErrInvalidInput, "封存清单与案件修订不匹配")
	}
	if manifest.CanonicalDigest == "" || manifest.EventChainHead == "" {
		return Event{}, Fail(ErrInvalidInput, "封存摘要不完整")
	}
	t := atOrNow(at)
	return NewEvent(a.Case.CaseID, a.Case.Revision+1, EventCaseSealed, t, SealData{Manifest: manifest, SealedAt: t})
}
