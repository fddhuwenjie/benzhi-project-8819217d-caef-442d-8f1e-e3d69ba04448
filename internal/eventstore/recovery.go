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
