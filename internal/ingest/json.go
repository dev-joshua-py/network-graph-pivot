package ingest

import (
	"encoding/json"
	"fmt"

	"network-graph-pivot/internal/model"
)

// loadJSONDocument merges a JSON payload into ds. Plain topology documents
// decode directly; persisted snapshots (which wrap a dataset plus build
// options) are detected via their top-level "dataset" key and unwrapped.
func loadJSONDocument(path string, data []byte, ds *model.Dataset) error {
	var probe struct {
		Version int              `json:"version"`
		Dataset *json.RawMessage `json:"dataset"`
	}
	if err := json.Unmarshal(data, &probe); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}

	if probe.Dataset == nil { // plain topology document
		var doc model.Dataset
		if err := json.Unmarshal(data, &doc); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		ds.Merge(&doc)
		return nil
	}

	var snap struct {
		Version int                `json:"version"`
		Options model.BuildOptions `json:"options"`
		Dataset model.Dataset      `json:"dataset"`
	}
	if err := json.Unmarshal(data, &snap); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	ds.Merge(&snap.Dataset)
	ds.Warnf("%s: snapshot v%d loaded", path, snap.Version)
	return nil
}
