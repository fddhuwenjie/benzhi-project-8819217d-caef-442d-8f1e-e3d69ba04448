package eventstore

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"strconv"

	"firetest-evidence-governance/internal/domain"
)

type diskRecord struct {
	Checksum    string             `json:"checksum"`
	Event       domain.Event       `json:"event"`
	Idempotency *IdempotencyRecord `json:"idempotency,omitempty"`
}

type recordPayload struct {
	Event       domain.Event       `json:"event"`
	Idempotency *IdempotencyRecord `json:"idempotency,omitempty"`
}

func eventDigest(e domain.Event) (string, error) {
	copyEvent := e
	copyEvent.Digest = ""
	b, err := json.Marshal(copyEvent)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}

func encodeRecord(e domain.Event, idempotency *IdempotencyRecord) ([]byte, error) {
	payload := recordPayload{Event: e, Idempotency: idempotency}
	b, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	s := sha256.Sum256(b)
	wrapper, err := json.Marshal(diskRecord{Checksum: hex.EncodeToString(s[:]), Event: e, Idempotency: idempotency})
	if err != nil {
		return nil, err
	}
	prefix := fmt.Sprintf("%08x:", len(wrapper))
	out := make([]byte, 0, len(prefix)+len(wrapper)+1)
	out = append(out, prefix...)
	out = append(out, wrapper...)
	out = append(out, '\n')
	return out, nil
}

func decodeRecords(r io.Reader) ([]domain.Event, error) {
	records, err := decodeDiskRecords(r)
	if err != nil {
		return nil, err
	}
	events := make([]domain.Event, 0, len(records))
	for _, record := range records {
		events = append(events, record.Event)
	}
	return events, nil
}

func decodeDiskRecords(r io.Reader) ([]diskRecord, error) {
	br := bufio.NewReader(r)
	var records []diskRecord
	for {
		prefix, err := readExactly(br, 9)
		if err == io.EOF {
			return records, nil
		}
		if err != nil {
			return nil, fmt.Errorf("截断的记录头: %w", err)
		}
		if prefix[8] != ':' {
			return nil, fmt.Errorf("无效记录头")
		}
		n, err := strconv.ParseUint(string(prefix[:8]), 16, 32)
		if err != nil || n == 0 || n > 16<<20 {
			return nil, fmt.Errorf("无效记录长度")
		}
		body, err := readExactly(br, int(n))
		if err != nil {
			return nil, fmt.Errorf("截断的事件记录: %w", err)
		}
		newline, err := br.ReadByte()
		if err != nil || newline != '\n' {
			return nil, fmt.Errorf("事件记录缺少换行终止符")
		}
		var rec diskRecord
		if err := json.Unmarshal(body, &rec); err != nil {
			return nil, fmt.Errorf("事件 JSON 损坏: %w", err)
		}
		eb, _ := json.Marshal(recordPayload{Event: rec.Event, Idempotency: rec.Idempotency})
		sum := sha256.Sum256(eb)
		if rec.Checksum != hex.EncodeToString(sum[:]) {
			return nil, fmt.Errorf("事件校验和不匹配")
		}
		records = append(records, rec)
	}
}

func readExactly(r io.Reader, n int) ([]byte, error) {
	b := make([]byte, n)
	_, err := io.ReadFull(r, b)
	return b, err
}
