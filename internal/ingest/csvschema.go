package ingest

import (
	"errors"
	"fmt"
)

// CSV record kinds recognized by header inference.
const (
	kindHosts    = "hosts"
	kindPorts    = "ports"
	kindSessions = "sessions"
	kindLinks    = "links"
)

// columnSpec maps canonical field names to accepted header aliases.
type columnSpec struct {
	required []string
	aliases  map[string][]string
}

var specs = map[string]columnSpec{
	kindHosts: {
		required: []string{"id"},
		aliases: map[string][]string{
			"id":       {"id", "name", "hostname"},
			"ip":       {"ip", "address", "addr"},
			"os":       {"os", "platform"},
			"role":     {"role"},
			"zone":     {"zone", "segment", "network"},
			"critical": {"critical", "crown_jewel"},
		},
	},
	kindPorts: {
		required: []string{"host", "port"},
		aliases: map[string][]string{
			"host":    {"host", "hostname", "node", "name"},
			"port":    {"port"},
			"proto":   {"proto", "protocol", "transport"},
			"service": {"service", "svc", "application"},
			"state":   {"state", "status"},
			"banner":  {"banner"},
		},
	},
	kindSessions: {
		required: []string{"user", "host"},
		aliases: map[string][]string{
			"user": {"user", "username", "account"},
			"host": {"host", "hostname", "node", "name"},
			"type": {"type", "session_type", "method", "logon_type"},
		},
	},
	kindLinks: {
		required: []string{"src", "dst"},
		aliases: map[string][]string{
			"src":  {"src", "source", "from"},
			"dst":  {"dst", "dest", "destination", "target", "to"},
			"kind": {"kind", "relation", "edge_type"},
			"cost": {"cost", "weight", "metric"},
		},
	},
}

// inferKind classifies a CSV file by exact header names. Ports win over
// sessions because port extracts also carry a host-ish column.
func inferKind(header []string) (string, error) {
	has := func(names ...string) bool {
		for _, h := range header {
			for _, n := range names {
				if h == n {
					return true
				}
			}
		}
		return false
	}
	switch {
	case has("port"):
		return kindPorts, nil
	case has("user", "username", "account"):
		return kindSessions, nil
	case has("dst", "dest", "destination", "target"):
		return kindLinks, nil
	case has("id", "name", "hostname", "ip"):
		return kindHosts, nil
	}
	return "", errors.New("unrecognized header: expected a hosts, ports, sessions or links extract")
}

// resolveColumns maps canonical names to header indexes, verifying that
// every required column is present.
func resolveColumns(kind string, header []string) (map[string]int, error) {
	spec := specs[kind]
	cols := make(map[string]int, len(spec.aliases))
	for canonical, aliases := range spec.aliases {
		for i, h := range header {
			for _, a := range aliases {
				if h == a {
					if _, taken := cols[canonical]; !taken {
						cols[canonical] = i
					}
					break
				}
			}
		}
	}
	for _, req := range spec.required {
		if _, ok := cols[req]; !ok {
			return nil, fmt.Errorf("missing required %q column for %s extract", req, kind)
		}
	}
	return cols, nil
}
