package eventstore

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"firetest-evidence-governance/internal/domain"
)

func validateChain(caseID string, events []domain.Event) error {
	prev := ""
	for i, e := range events {
		if e.CaseID != caseID {
			return fmt.Errorf("事件案件标识不一致")
		}
		if e.Revision != uint64(i+1) {
			return fmt.Errorf("事件修订间隙: want %d got %d", i+1, e.Revision)
		}
		if e.PreviousDigest != prev {
			return fmt.Errorf("事件摘要链前驱不匹配")
		}
		d, err := eventDigest(e)
		if err != nil {
			return err
		}
		if e.Digest != d {
			return fmt.Errorf("事件摘要链损坏")
		}
		prev = e.Digest
	}
	return nil
}

// loadDiskRecordsUnlocked reads the authoritative event log for a case,
// decodes every record (verifying per-record checksums), and validates the
// full digest chain and revision continuity. It returns ErrNotFound when the
// event log does not exist and ErrStorageIntegrity (wrapped) when the log is
// present but fails decode or chain validation. A nil slice with nil error is
// never returned: missing logs resolve to ErrNotFound.
func (s *Store) loadDiskRecordsUnlocked(caseID string) ([]diskRecord, error) {
	f, err := os.Open(s.eventPath(caseID))
	if os.IsNotExist(err) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	records, err := decodeDiskRecords(f)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrStorageIntegrity, err)
	}
	if err := validateChain(caseID, extractEvents(records)); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrStorageIntegrity, err)
	}
	return records, nil
}

func extractEvents(records []diskRecord) []domain.Event {
	events := make([]domain.Event, 0, len(records))
	for _, r := range records {
		events = append(events, r.Event)
	}
	return events
}

func (s *Store) ValidateAll() error {
	entries, err := os.ReadDir(filepath.Join(s.root, "events"))
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".log") {
			continue
		}
		id := strings.TrimSuffix(entry.Name(), ".log")
		f, err := os.Open(filepath.Join(s.root, "events", entry.Name()))
		if err != nil {
			return err
		}
		events, readErr := decodeRecords(f)
		f.Close()
		if readErr != nil {
			return fmt.Errorf("案件 %s 恢复失败: %w", id, readErr)
		}
		if err := validateChain(id, events); err != nil {
			return fmt.Errorf("案件 %s 校验失败: %w", id, err)
		}
	}
	return nil
}

func (s *Store) Integrity(caseID string) (Integrity, error) {
	events, err := s.Load(caseID)
	if err != nil {
		return Integrity{}, err
	}
	head := ""
	if len(events) > 0 {
		head = events[len(events)-1].Digest
	}
	return Integrity{CaseID: caseID, Revision: uint64(len(events)), ChainHead: head, Valid: true}, nil
}
