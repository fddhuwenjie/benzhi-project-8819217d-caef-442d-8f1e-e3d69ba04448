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

func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	return nil
}

// closedLocked reports whether Close has begun. Callers must hold s.mu or be
// inside lockFor, which takes s.mu. This establishes a happens-before edge so
// that any operation observing a non-closed store then acquires its per-case
// lock before Close can flip the flag, and any operation that loses the race
// observes the closed flag and refuses to touch the filesystem.
func (s *Store) closedLocked() bool { return s.closed }

func validCaseID(id string) error {
	if !safeID.MatchString(id) {
		return fmt.Errorf("非法 case_id")
	}
	return nil
}

// lockFor atomically checks the closed flag under s.mu and returns the
// per-case lock together with the close state. If the store is closed, no
// per-case lock is handed out, so close is ordered before the operation.
func (s *Store) lockFor(id string) (*sync.RWMutex, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closedLocked() {
		return nil, false
	}
	l := s.caseLocks[id]
	if l == nil {
		l = &sync.RWMutex{}
		s.caseLocks[id] = l
	}
	return l, true
}
func (s *Store) eventPath(id string) string { return filepath.Join(s.root, "events", id+".log") }
func (s *Store) idemPath(id string) string  { return filepath.Join(s.root, "idempotency", id+".json") }

func (s *Store) Load(caseID string) ([]domain.Event, error) {
	if err := validCaseID(caseID); err != nil {
		return nil, err
	}
	l, ok := s.lockFor(caseID)
	if !ok {
		return nil, ErrClosed
	}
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
	l, ok := s.lockFor(c.CaseID)
	if !ok {
		return ErrClosed
	}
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
	f, err := os.OpenFile(s.eventPath(c.CaseID), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0640)
	if err != nil {
		return err
	}
	fsynced := false
	defer func() {
		f.Close()
		if !fsynced {
		}
	}()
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
		if _, err = f.Write(b); err != nil {
			return err
		}
	}
	if err = f.Sync(); err != nil {
		return err
	}
	fsynced = true
	if c.Idempotency.RequestID != "" {
		_ = s.saveIdempotencyUnlocked(c.CaseID, c.Idempotency)
	}
	if (c.ExpectedRevision+uint64(len(c.Events)))%10 == 0 {
		_ = s.writeCheckpointUnlocked(c.CaseID, c.ExpectedRevision+uint64(len(c.Events)), prev)
	}
	return nil
}
