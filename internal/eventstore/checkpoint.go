package eventstore

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

type checkpoint struct {
	CaseID    string    `json:"case_id"`
	Revision  uint64    `json:"revision"`
	ChainHead string    `json:"chain_head"`
	WrittenAt time.Time `json:"written_at"`
}

func (s *Store) writeCheckpointUnlocked(caseID string, revision uint64, head string) error {
	b, err := json.Marshal(checkpoint{CaseID: caseID, Revision: revision, ChainHead: head, WrittenAt: time.Now().UTC()})
	if err != nil {
		return err
	}
	path := filepath.Join(s.root, "checkpoints", caseID+".json")
	tmp, err := os.CreateTemp(filepath.Dir(path), caseID+"-checkpoint-")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err = tmp.Write(b); err == nil {
		err = tmp.Sync()
	}
	closeErr := tmp.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(name, path)
}

func (s *Store) ReadCheckpoint(caseID string) (uint64, string, error) {
	if err := validCaseID(caseID); err != nil {
		return 0, "", err
	}
	l, ok := s.lockFor(caseID)
	if !ok {
		return 0, "", ErrClosed
	}
	l.RLock()
	defer l.RUnlock()
	b, err := os.ReadFile(filepath.Join(s.root, "checkpoints", caseID+".json"))
	if os.IsNotExist(err) {
		return 0, "", nil
	}
	if err != nil {
		return 0, "", err
	}
	var c checkpoint
	if err := json.Unmarshal(b, &c); err != nil {
		return 0, "", err
	}
	return c.Revision, c.ChainHead, nil
}
