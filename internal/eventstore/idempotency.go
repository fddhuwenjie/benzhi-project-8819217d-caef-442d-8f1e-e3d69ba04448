package eventstore

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// Lookup returns a previously persisted idempotency record only when the same
// record is confirmed inside a fully validated authoritative event log. The
// derived idempotency JSON is never trusted as the source of truth for
// replaying a success response. When the event log is missing, Lookup returns
// (nil, nil) so callers surface a not-found error via Load. When the event
// log is present but fails checksum, digest chain, or revision validation,
// Lookup returns ErrStorageIntegrity.
func (s *Store) Lookup(caseID, requestID, fingerprint string) (*IdempotencyRecord, error) {
	if requestID == "" {
		return nil, nil
	}
	if err := validCaseID(caseID); err != nil {
		return nil, err
	}
	l := s.lockFor(caseID)
	l.RLock()
	defer l.RUnlock()

	records, err := s.loadDiskRecordsUnlocked(caseID)
	if errors.Is(err, ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var found *IdempotencyRecord
	for _, disk := range records {
		if disk.Idempotency != nil && disk.Idempotency.RequestID == requestID {
			cf := *disk.Idempotency
			found = &cf
			break
		}
	}
	if found == nil {
		return nil, nil
	}
	if found.Fingerprint != fingerprint {
		return nil, ErrIdempotencyConflict
	}
	return found, nil
}

func (s *Store) loadIdempotencyUnlocked(caseID string) (map[string]IdempotencyRecord, error) {
	b, err := os.ReadFile(s.idemPath(caseID))
	if os.IsNotExist(err) {
		return map[string]IdempotencyRecord{}, nil
	}
	if err != nil {
		return nil, err
	}
	var m map[string]IdempotencyRecord
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	return m, nil
}

func (s *Store) saveIdempotencyUnlocked(caseID string, r IdempotencyRecord) error {
	m, err := s.loadIdempotencyUnlocked(caseID)
	if err != nil {
		return err
	}
	if old, ok := m[r.RequestID]; ok && old.Fingerprint != r.Fingerprint {
		return ErrIdempotencyConflict
	}
	m[r.RequestID] = r
	b, err := json.Marshal(m)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(s.idemPath(caseID)), caseID+"-idem-")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if err = tmp.Chmod(0640); err == nil {
		_, err = tmp.Write(b)
	}
	if err == nil {
		err = tmp.Sync()
	}
	closeErr := tmp.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(name, s.idemPath(caseID))
}
