package eventstore

import (
	"encoding/json"
	"os"
	"path/filepath"
)

func (s *Store) Lookup(caseID, requestID, fingerprint string) (*IdempotencyRecord, error) {
	if requestID == "" {
		return nil, nil
	}
	if err := validCaseID(caseID); err != nil {
		return nil, err
	}
	l, ok := s.lockFor(caseID)
	if !ok {
		return nil, ErrClosed
	}
	l.RLock()
	defer l.RUnlock()
	records, err := s.loadIdempotencyUnlocked(caseID)
	if err != nil {
		records = map[string]IdempotencyRecord{}
	}
	r, ok := records[requestID]
	if !ok {
		logFile, openErr := os.Open(s.eventPath(caseID))
		if os.IsNotExist(openErr) {
			return nil, nil
		}
		if openErr != nil {
			return nil, openErr
		}
		diskRecords, decodeErr := decodeDiskRecords(logFile)
		logFile.Close()
		if decodeErr != nil {
			return nil, decodeErr
		}
		for _, disk := range diskRecords {
			if disk.Idempotency != nil && disk.Idempotency.RequestID == requestID {
				r = *disk.Idempotency
				ok = true
				break
			}
		}
		if !ok {
			return nil, nil
		}
	}
	if r.Fingerprint != fingerprint {
		return nil, ErrIdempotencyConflict
	}
	return &r, nil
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
