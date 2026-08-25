package persist

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"network-graph-pivot/internal/model"
)

func sampleDataset() *model.Dataset {
	return &model.Dataset{
		Hosts:    []model.HostRecord{{ID: "h1", IP: "10.0.0.1", Role: "server"}},
		Ports:    []model.PortRecord{{Host: "h1", Port: 8080}},
		Sessions: []model.SessionRecord{{User: "u", Host: "h1"}},
		Links:    []model.LinkRecord{{Src: "h1", Dst: "h2", Kind: "route"}},
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "snap.json")

	ds := sampleDataset()
	ds.Normalize()
	opts := model.BuildOptions{DeriveCredentials: true, SessionCost: 2}

	if err := Save(p, ds, opts, []string{"a.json", "b.csv"}); err != nil {
		t.Fatalf("Save: %v", err)
	}
	snap, err := Load(p)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if !reflect.DeepEqual(&snap.Dataset, ds) {
		t.Fatalf("dataset mismatch:\n got %+v\nwant %+v", snap.Dataset, *ds)
	}
	if snap.Options != opts {
		t.Fatalf("options mismatch: %+v, want %+v", snap.Options, opts)
	}
	if snap.Version != FormatVersion {
		t.Fatalf("version = %d, want %d", snap.Version, FormatVersion)
	}
	if len(snap.Source) != 2 {
		t.Fatalf("source provenance lost: %v", snap.Source)
	}
}

func TestNormalizeIdempotent(t *testing.T) {
	once := sampleDataset()
	once.Normalize()

	twice := sampleDataset()
	twice.Normalize()
	twice.Normalize()

	if !reflect.DeepEqual(once, twice) {
		t.Fatal("Normalize is not idempotent")
	}
}

func TestUnsupportedVersionRejected(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "bad.json")
	content := []byte(`{"version":99,"generated_at":"2026-01-01T00:00:00Z","options":{},"dataset":{}}`)
	if err := os.WriteFile(p, content, 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := Load(p)
	if err == nil || !strings.Contains(err.Error(), "unsupported snapshot version") {
		t.Fatalf("want version error, got %v", err)
	}
}

func TestLoadMissingFile(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "ghost.json")); err == nil {
		t.Fatal("expected an error for a missing snapshot")
	}
}
