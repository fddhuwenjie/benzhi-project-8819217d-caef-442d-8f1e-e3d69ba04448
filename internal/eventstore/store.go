package eventstore

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sync"

	"firetest-evidence-governance/internal/domain"
)

var safeID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)

type Store struct {
	root      string
	mu        sync.RWMutex
	caseLocks map[string]*sync.RWMutex
	closed    bool
}

func Open(root string) (*Store, error) {
	if root == "" {
		return nil, fmt.Errorf("数据目录不能为空")
	}
	if err := os.MkdirAll(filepath.Join(root, "events"), 0750); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(root, "idempotency"), 0750); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(root, "checkpoints"), 0750); err != nil {
		return nil, err
	}
	s := &Store{root: root, caseLocks: make(map[string]*sync.RWMutex)}
	if err := s.ValidateAll(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) Root() string { return s.root }
func (s *Store) Close() error { s.mu.Lock(); defer s.mu.Unlock(); s.closed = true; return nil }
func validCaseID(id string) error {
	if !safeID.MatchString(id) {
		return fmt.Errorf("非法 case_id")
	}
	return nil
}
func (s *Store) lockFor(id string) *sync.RWMutex {
	s.mu.Lock()
	defer s.mu.Unlock()
	l := s.caseLocks[id]
	if l == nil {
		l = &sync.RWMutex{}
		s.caseLocks[id] = l
	}
	return l
}
func (s *Store) eventPath(id string) string { return filepath.Join(s.root, "events", id+".log") }
func (s *Store) idemPath(id string) string  { return filepath.Join(s.root, "idempotency", id+".json") }

func (s *Store) Load(caseID string) ([]domain.Event, error) {
	if err := validCaseID(caseID); err != nil {
		return nil, err
	}
	l := s.lockFor(caseID)
	l.RLock()
	defer l.RUnlock()
	return s.loadUnlocked(caseID)
}

func (s *Store) loadUnlocked(caseID string) ([]domain.Event, error) {
	f, err := os.Open(s.eventPath(caseID))
	if os.IsNotExist(err) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	events, err := decodeRecords(f)
	if err != nil {
		return nil, err
	}
	if err := validateChain(caseID, events); err != nil {
		return nil, err
	}
	return events, nil
}

func (s *Store) Commit(c Commit) error {
	if err := validCaseID(c.CaseID); err != nil {
		return err
	}
	if len(c.Events) == 0 {
		return fmt.Errorf("提交事件不能为空")
	}
	l := s.lockFor(c.CaseID)
	l.Lock()
	defer l.Unlock()
	events, err := s.loadUnlocked(c.CaseID)
	if err == ErrNotFound {
		events = nil
	} else if err != nil {
		return err
	}
	if uint64(len(events)) != c.ExpectedRevision {
		return ErrRevisionConflict
	}
	prev := ""
	if len(events) > 0 {
		prev = events[len(events)-1].Digest
	}
	for i := range c.Events {
		want := c.ExpectedRevision + uint64(i) + 1
		if c.Events[i].CaseID != c.CaseID || c.Events[i].Revision != want {
			return fmt.Errorf("提交事件修订不连续")
		}
		c.Events[i].PreviousDigest = prev
		d, err := eventDigest(c.Events[i])
		if err != nil {
			return err
		}
		c.Events[i].Digest = d
		prev = d
	}
	// Pre-encode all records into a single buffer before touching disk. This
	// guarantees that any encoding failure (including a JSON marshal failure
	// for the idempotency response carried by the last event) is surfaced
	// before a single byte is appended to the event log.
	var buf []byte
	for i, e := range c.Events {
		var idem *IdempotencyRecord
		if i == len(c.Events)-1 && c.Idempotency.RequestID != "" {
			copyRecord := c.Idempotency
			idem = &copyRecord
		}
		b, err := encodeRecord(e, idem)
		if err != nil {
			return err
		}
		buf = append(buf, b...)
	}

	// Capture the pre-commit file size so we can truncate back to it on any
	// failure after the append begins, restoring the complete prior state.
	path := s.eventPath(c.CaseID)
	var originalSize int64
	if info, statErr := os.Stat(path); statErr == nil {
		originalSize = info.Size()
	} else if !os.IsNotExist(statErr) {
		return statErr
	}

	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0640)
	if err != nil {
		return err
	}
	committed := false
	defer func() {
		if !committed {
			// Roll back any partially or fully written bytes so that a
			// subsequent reload observes the pre-commit event log.
			if truncErr := f.Truncate(originalSize); truncErr == nil {
				_ = f.Sync()
			}
		}
		f.Close()
		if !committed && originalSize == 0 {
			// If the case was created by this commit (originalSize == 0) and
			// the rollback left an empty file, remove it so that Load keeps
			// returning ErrNotFound instead of a misleading empty case.
			if info, statErr := os.Stat(path); statErr == nil && info.Size() == 0 {
				_ = os.Remove(path)
			}
		}
	}()
	if _, err = f.Write(buf); err != nil {
		return err
	}
	if err = f.Sync(); err != nil {
		return err
	}
	// The event log is now durable. Persist the idempotency record; if that
	// fails for any reason (encoding, write, sync, or rename), roll back the
	// event log so events and idempotency remain in a consistent state.
	if c.Idempotency.RequestID != "" {
		if idemErr := s.saveIdempotencyUnlocked(c.CaseID, c.Idempotency); idemErr != nil {
			return idemErr
		}
	}
	committed = true
	// The checkpoint is a derived cache written via atomic rename; a failure
	// here does not violate the events+idempotency atomicity guarantee, and
	// the previous checkpoint (if any) remains untouched.
	if (c.ExpectedRevision+uint64(len(c.Events)))%10 == 0 {
		_ = s.writeCheckpointUnlocked(c.CaseID, c.ExpectedRevision+uint64(len(c.Events)), prev)
	}
	return nil
}
