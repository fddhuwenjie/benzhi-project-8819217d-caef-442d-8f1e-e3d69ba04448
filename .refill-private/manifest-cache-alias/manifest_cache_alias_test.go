package manifest_cache_alias_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"firetest-evidence-governance/internal/archive"
	"firetest-evidence-governance/internal/domain"
	"firetest-evidence-governance/internal/eventstore"
)

func TestManifestCacheDoesNotExposeMutableMap(t *testing.T) {
	root := t.TempDir()
	store, err := eventstore.Open(filepath.Join(root, "store"))
	if err != nil {
		t.Fatal(err)
	}
	archiver, err := archive.New(filepath.Join(root, "archives"), store)
	if err != nil {
		t.Fatal(err)
	}

	caseID := "cache-alias-case"
	wantDigest := "original-case-digest"
	manifest := domain.SealManifest{
		CaseID:          caseID,
		FinalRevision:   7,
		Qualification:   "QUALIFIED",
		ApprovedBy:      "reviewer-1",
		EventChainHead:  "event-chain-head",
		MemberDigests:   map[string]string{"case.json": wantDigest},
		CanonicalDigest: "canonical-digest",
		GeneratedAt:     time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
	}
	dir := filepath.Join(root, "archives", caseID)
	if err := os.MkdirAll(dir, 0750); err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), b, 0440); err != nil {
		t.Fatal(err)
	}

	first, err := archiver.LoadManifest(caseID)
	if err != nil {
		t.Fatal(err)
	}
	first.MemberDigests["case.json"] = "caller-corrupted-digest"

	second, err := archiver.LoadManifest(caseID)
	if err != nil {
		t.Fatal(err)
	}
	if got := second.MemberDigests["case.json"]; got != wantDigest {
		t.Fatalf("cached manifest leaked caller mutation: got %q, want %q", got, wantDigest)
	}
}
