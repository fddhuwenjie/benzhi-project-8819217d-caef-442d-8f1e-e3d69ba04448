package archive

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

func canonicalJSON(v any) ([]byte, error) { return json.Marshal(v) }
func digestBytes(b []byte) string         { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }

type manifestDocument struct {
	SchemaVersion  string            `json:"schema_version"`
	CaseID         string            `json:"case_id"`
	FinalRevision  uint64            `json:"final_revision"`
	Qualification  string            `json:"qualification"`
	ApprovedBy     string            `json:"approved_by"`
	EventChainHead string            `json:"event_chain_head"`
	MemberDigests  map[string]string `json:"member_digests"`
	GeneratedAt    string            `json:"generated_at"`
}
