package ingest

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"network-graph-pivot/internal/model"
)

// loadCSV parses one CSV extract into ds. Structural problems (unreadable
// file, unknown header, missing required columns) return an error; row
// level problems become dataset warnings that skip just the bad row.
func loadCSV(path string, data []byte, ds *model.Dataset) error {
	r := csv.NewReader(bytes.NewReader(data))
	r.FieldsPerRecord = -1 // trailing optional columns may be omitted
	r.LazyQuotes = true

	header, err := r.Read()
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	for i := range header {
		header[i] = strings.ToLower(strings.TrimSpace(header[i]))
	}

	kind, err := inferKind(header)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	cols, err := resolveColumns(kind, header)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}

	cell := func(row []string, col string) string {
		i, ok := cols[col]
		if !ok || i >= len(row) {
			return ""
		}
		return strings.TrimSpace(row[i])
	}

	lineNo := 1 // header consumed
	for {
		row, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		lineNo++
		if err != nil {
			ds.Warnf("%s:%d: %v (row skipped)", path, lineNo, err)
			break
		}
		if isBlankRow(row) {
			continue
		}

		switch kind {
		case kindHosts:
			id := cell(row, "id")
			if id == "" {
				ds.Warnf("%s:%d: host row missing id (skipped)", path, lineNo)
				continue
			}
			crit := false
			if v := cell(row, "critical"); v != "" {
				parsed, perr := strconv.ParseBool(v)
				if perr != nil {
					ds.Warnf("%s:%d: host %s critical=%q is not boolean, assuming false",
						path, lineNo, id, v)
				} else {
					crit = parsed
				}
			}
			ds.Hosts = append(ds.Hosts, model.HostRecord{
				ID:       id,
				IP:       cell(row, "ip"),
				OS:       cell(row, "os"),
				Role:     cell(row, "role"),
				Zone:     cell(row, "zone"),
				Critical: crit,
			})

		case kindPorts:
			port, perr := strconv.Atoi(cell(row, "port"))
			if perr != nil {
				ds.Warnf("%s:%d: port row with non-numeric port %q (skipped)",
					path, lineNo, cell(row, "port"))
				continue
			}
			ds.Ports = append(ds.Ports, model.PortRecord{
				Host:    cell(row, "host"),
				Port:    port,
				Proto:   cell(row, "proto"),
				Service: cell(row, "service"),
				State:   cell(row, "state"),
				Banner:  cell(row, "banner"),
			})

		case kindSessions:
			user, host := cell(row, "user"), cell(row, "host")
			if user == "" || host == "" {
				ds.Warnf("%s:%d: session row missing user or host (skipped)", path, lineNo)
				continue
			}
			ds.Sessions = append(ds.Sessions, model.SessionRecord{
				User: user,
				Host: host,
				Type: cell(row, "type"),
			})

		case kindLinks:
			src, dst := cell(row, "src"), cell(row, "dst")
			if src == "" || dst == "" {
				ds.Warnf("%s:%d: link row missing src or dst (skipped)", path, lineNo)
				continue
			}
			cost := 0.0 // normalized to the default weight later
			if v := cell(row, "cost"); v != "" {
				parsed, cerr := strconv.ParseFloat(v, 64)
				if cerr != nil {
					ds.Warnf("%s:%d: link %s->%s has non-numeric cost %q, using default",
						path, lineNo, src, dst, v)
				} else {
					cost = parsed
				}
			}
			ds.Links = append(ds.Links, model.LinkRecord{
				Src:  src,
				Dst:  dst,
				Kind: cell(row, "kind"),
				Cost: cost,
			})
		}
	}
	return nil
}

// isBlankRow reports whether a row carries no data at all.
func isBlankRow(row []string) bool {
	for _, f := range row {
		if strings.TrimSpace(f) != "" {
			return false
		}
	}
	return true
}
