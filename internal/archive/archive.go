package archive

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sync"

	"firetest-evidence-governance/internal/domain"
	"firetest-evidence-governance/internal/eventstore"
)

var safeCase = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)

type Archiver struct {
	root      string
	store     *eventstore.Store
	cacheMu   sync.RWMutex
	manifests map[string]manifestCacheEntry
}

type manifestCacheEntry struct {
	digest   string
	manifest domain.SealManifest
}

func New(root string, store *eventstore.Store) (*Archiver, error) {
	if root == "" || store == nil {
		return nil, fmt.Errorf("封存目录和事件存储必填")
	}
	if err := os.MkdirAll(root, 0750); err != nil {
		return nil, err
	}
	return &Archiver{root: root, store: store, manifests: make(map[string]manifestCacheEntry)}, nil
}

func (a *Archiver) Generate(caseID string) (domain.SealManifest, error) {
	if !safeCase.MatchString(caseID) {
		return domain.SealManifest{}, fmt.Errorf("非法 case_id")
	}
	events, err := a.store.Load(caseID)
	if err != nil {
		return domain.SealManifest{}, err
	}
	aggregate, err := domain.Replay(events)
	if err != nil {
		return domain.SealManifest{}, err
	}
	if aggregate.Case.Status != domain.StatusApproved {
		return domain.SealManifest{}, domain.Fail(domain.ErrInvalidState, "仅 APPROVED 案件可生成证据包")
	}
	if aggregate.Review == nil {
		return domain.SealManifest{}, fmt.Errorf("缺少批准记录")
	}
	if existing, loadErr := a.LoadManifest(caseID); loadErr == nil {
		verified, verifyErr := a.verifyFiles(caseID, &existing)
		if verifyErr == nil && verified.Valid {
			return existing, nil
		}
		return domain.SealManifest{}, fmt.Errorf("已有证据包验证失败")
	} else if !os.IsNotExist(loadErr) {
		return domain.SealManifest{}, loadErr
	}
	caseBytes, err := canonicalJSON(aggregate.Snapshot())
	if err != nil {
		return domain.SealManifest{}, err
	}
	eventBytes, err := canonicalJSON(events)
	if err != nil {
		return domain.SealManifest{}, err
	}
	members := map[string][]byte{"case.json": caseBytes, "events.json": eventBytes}
	digests := map[string]string{}
	for name, b := range members {
		digests[name] = digestBytes(b)
	}
	head := events[len(events)-1].Digest
	generated := events[len(events)-1].OccurredAt.UTC()
	doc := manifestDocument{SchemaVersion: "firetest-evidence-v1", CaseID: caseID, FinalRevision: aggregate.Case.Revision, Qualification: aggregate.Review.Qualification, ApprovedBy: aggregate.Review.ReviewerID, EventChainHead: head, MemberDigests: digests, GeneratedAt: generated.Format("2006-01-02T15:04:05.000000000Z")}
	unsigned, err := canonicalJSON(doc)
	if err != nil {
		return domain.SealManifest{}, err
	}
	manifest := domain.SealManifest{CaseID: caseID, FinalRevision: doc.FinalRevision, Qualification: doc.Qualification, ApprovedBy: doc.ApprovedBy, EventChainHead: head, MemberDigests: digests, CanonicalDigest: digestBytes(unsigned), GeneratedAt: generated}
	manifestBytes, err := canonicalJSON(manifest)
	if err != nil {
		return domain.SealManifest{}, err
	}
	members["manifest.json"] = manifestBytes
	if err := a.writeOnce(caseID, members); err != nil {
		return domain.SealManifest{}, err
	}
	if _, err := a.verifyFiles(caseID, &manifest); err != nil {
		return domain.SealManifest{}, err
	}
	return manifest, nil
}

func (a *Archiver) writeOnce(caseID string, members map[string][]byte) error {
	final := filepath.Join(a.root, caseID)
	if _, err := os.Stat(final); err == nil {
		return fmt.Errorf("证据包已存在，不允许改写")
	} else if !os.IsNotExist(err) {
		return err
	}
	tmp, err := os.MkdirTemp(a.root, caseID+"-staging-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	order := []string{"case.json", "events.json", "manifest.json"}
	for _, name := range order {
		b, ok := members[name]
		if !ok {
			continue
		}
		if err := os.WriteFile(filepath.Join(tmp, name), b, 0440); err != nil {
			return err
		}
	}
	if err := os.Rename(tmp, final); err != nil {
		return err
	}
	return os.Chmod(final, 0550)
}

func (a *Archiver) LoadManifest(caseID string) (domain.SealManifest, error) {
	if !safeCase.MatchString(caseID) {
		return domain.SealManifest{}, fmt.Errorf("非法 case_id")
	}
	b, err := os.ReadFile(filepath.Join(a.root, caseID, "manifest.json"))
	if err != nil {
		return domain.SealManifest{}, err
	}
	digest := digestBytes(b)
	a.cacheMu.RLock()
	cached, ok := a.manifests[caseID]
	a.cacheMu.RUnlock()
	if ok && cached.digest == digest {
		return cloneManifest(cached.manifest), nil
	}
	var m domain.SealManifest
	if err := json.Unmarshal(b, &m); err != nil {
		return domain.SealManifest{}, err
	}
	a.cacheMu.Lock()
	a.manifests[caseID] = manifestCacheEntry{digest: digest, manifest: m}
	a.cacheMu.Unlock()
	return cloneManifest(m), nil
}

// cloneManifest returns a value copy of m whose MemberDigests map is independent
// of the source. SealManifest only contains value-type fields besides
// MemberDigests, so copying the map is sufficient to isolate callers from
// shared (cached) state and to keep the cache holding the authoritative disk
// value.
func cloneManifest(m domain.SealManifest) domain.SealManifest {
	c := m
	if m.MemberDigests != nil {
		c.MemberDigests = make(map[string]string, len(m.MemberDigests))
		for k, v := range m.MemberDigests {
			c.MemberDigests[k] = v
		}
	}
	return c
}
