package archive

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"firetest-evidence-governance/internal/domain"
)

type Verification struct {
	CaseID          string   `json:"case_id"`
	Valid           bool     `json:"valid"`
	CanonicalDigest string   `json:"canonical_digest"`
	Differences     []string `json:"differences"`
}

func (a *Archiver) Verify(caseID string) (Verification, error) {
	m, err := a.LoadManifest(caseID)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Verification{}, domain.Fail(domain.ErrArchiveNotFound, "证据包不存在")
		}
		return Verification{}, err
	}
	return a.verifyFiles(caseID, &m)
}

func (a *Archiver) verifyFiles(caseID string, m *domain.SealManifest) (Verification, error) {
	v := Verification{CaseID: caseID, Valid: true, CanonicalDigest: m.CanonicalDigest, Differences: []string{}}
	v.Differences = append(v.Differences, a.validateStructure(caseID)...)
	for name, want := range m.MemberDigests {
		b, err := os.ReadFile(filepath.Join(a.root, caseID, name))
		if err != nil {
			v.Differences = append(v.Differences, fmt.Sprintf("成员 %s 无法读取", name))
			continue
		}
		if got := digestBytes(b); got != want {
			v.Differences = append(v.Differences, fmt.Sprintf("成员 %s 摘要不匹配", name))
		}
	}
	events, err := a.store.Load(caseID)
	if err != nil {
		return Verification{}, err
	}
	aggregate, err := domain.Replay(events)
	if err != nil {
		return Verification{}, err
	}
	if aggregate.Case.Status != domain.StatusSealed && aggregate.Case.Status != domain.StatusApproved {
		v.Differences = append(v.Differences, "事件重放终态不是 APPROVED 或 SEALED")
	}
	if aggregate.Case.Revision < m.FinalRevision {
		v.Differences = append(v.Differences, "事件重放修订低于清单终局修订")
	}
	if len(events) < int(m.FinalRevision) {
		v.Differences = append(v.Differences, "清单终局修订不存在")
	} else if events[m.FinalRevision-1].Digest != m.EventChainHead {
		v.Differences = append(v.Differences, "事件链头与清单不一致")
	}
	if aggregate.Review == nil || aggregate.Review.Qualification != m.Qualification {
		v.Differences = append(v.Differences, "资格结论与事件重放不一致")
	}
	if aggregate.Review == nil || aggregate.Review.ReviewerID != m.ApprovedBy {
		v.Differences = append(v.Differences, "批准人员与事件重放不一致")
	}
	doc := manifestDocument{SchemaVersion: "firetest-evidence-v1", CaseID: m.CaseID, FinalRevision: m.FinalRevision, Qualification: m.Qualification, ApprovedBy: m.ApprovedBy, EventChainHead: m.EventChainHead, MemberDigests: m.MemberDigests, GeneratedAt: m.GeneratedAt.UTC().Format("2006-01-02T15:04:05.000000000Z")}
	b, _ := canonicalJSON(doc)
	if digestBytes(b) != m.CanonicalDigest {
		v.Differences = append(v.Differences, "规范清单总摘要不匹配")
	}
	v.Valid = len(v.Differences) == 0
	return v, nil
}
