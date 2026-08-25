// Package ingest loads host, port, session and link records from JSON
// topology documents, CSV extracts and persisted snapshots, normalizing
// everything into a single model.Dataset.
package ingest

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"network-graph-pivot/internal/model"
)

// Load ingests every path in order, dispatching on extension:
//
//	.json  combined topology document, or a persisted snapshot (detected
//	       by its top-level "dataset" key)
//	.csv   column extract; record type inferred from header names
//
// Unknown extensions fall back to content sniffing (a leading '{' or '['
// selects JSON). All resulting datasets are merged and normalized.
func Load(paths []string) (*model.Dataset, error) {
	ds := &model.Dataset{}
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", p, err)
		}

		ext := strings.ToLower(filepath.Ext(p))
		isJSON := ext == ".json"
		if !isJSON && ext != ".csv" {
			trimmed := bytes.TrimLeft(data, " \\t\\r\\n\\uFEFF")
			isJSON = len(trimmed) > 0 && (trimmed[0] == '{' || trimmed[0] == '[')
		}
		if !isJSON && ext != ".csv" {
			return nil, fmt.Errorf("unsupported input %s: expected .json or .csv", p)
		}

		var loadErr error
		if ext == ".csv" {
			loadErr = loadCSV(p, data, ds)
		} else {
			loadErr = loadJSONDocument(p, data, ds)
		}
		if loadErr != nil {
			return nil, loadErr
		}
	}
	ds.Normalize()
	return ds, nil
}
