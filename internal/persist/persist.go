package persist

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"network-graph-pivot/internal/model"
)

// FormatVersion bumps on incompatible snapshot changes.
const FormatVersion = 1

// Snapshot is the single-file persistence envelope. The dataset (not the
// compiled graph) is stored so exports stay deterministic: importing and
// re-exporting reproduces identical datasets.
type Snapshot struct {
	Version     int                `json:"version"`
	GeneratedAt time.Time          `json:"generated_at"`
	Source      []string           `json:"source_files,omitempty"`
	Options     model.BuildOptions `json:"options"`
	Dataset     model.Dataset      `json:"dataset"`
}

// Save writes the dataset plus build options to path as pretty JSON.
func Save(path string, ds *model.Dataset, opts model.BuildOptions, source []string) error {
	snap := Snapshot{
		Version:     FormatVersion,
		GeneratedAt: time.Now().UTC(),
		Source:      source,
		Options:     opts,
		Dataset:     *ds,
	}
	b, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return fmt.Errorf("encode snapshot: %w", err)
	}
	b = append(b, '\n')
	if err := os.WriteFile(path, b, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

// Load reads a snapshot, validating its format version. The embedded
// dataset is defensively re-normalized so hand-edited files cannot inject
// invalid rows.
func Load(path string) (*Snapshot, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	var snap Snapshot
	if err := json.Unmarshal(b, &snap); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if snap.Version != FormatVersion {
		return nil, fmt.Errorf("%s: unsupported snapshot version %d (expected %d)",
			path, snap.Version, FormatVersion)
	}
	snap.Dataset.Normalize()
	return &snap, nil
}
