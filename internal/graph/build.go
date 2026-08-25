package graph

import (
	"fmt"
	"sort"
	"strings"

	"network-graph-pivot/internal/model"
)

// Build constructs the graph from a normalized dataset. When
// opts.DeriveCredentials is set, credential edges are added between every
// pair of hosts sharing a logged-on user. Non-fatal construction notes
// come back as warnings; malformed explicit links abort with an error.
func Build(ds *model.Dataset, opts model.BuildOptions) (*Graph, []string, error) {
	if opts.DeriveCredentials && opts.SessionCost <= 0 {
		return nil, nil, fmt.Errorf("session cost must be > 0, got %g", opts.SessionCost)
	}

	g := New()
	warnings := []string{}
	warn := func(format string, args ...any) {
		warnings = append(warnings, fmt.Sprintf(format, args...))
	}

	for _, h := range ds.Hosts {
		if err := g.AddNode(h); err != nil {
			warn("host skipped: %v", err)
		}
	}

	for _, p := range ds.Ports {
		if !g.HasNode(p.Host) {
			warn("stub node %q created for port record", p.Host)
		}
		n := g.node(p.Host)
		n.Ports = append(n.Ports, p)
	}
	for _, s := range ds.Sessions {
		if !g.HasNode(s.Host) {
			warn("stub node %q created for session record", s.Host)
		}
		n := g.node(s.Host)
		n.Sessions = append(n.Sessions, s)
	}

	if opts.DeriveCredentials {
		for _, e := range credentialEdges(ds, opts.SessionCost) {
			if err := g.AddEdge(e); err != nil {
				warn("credential edge skipped: %v", err)
			}
		}
	}

	for i, l := range ds.Links {
		kind := l.Kind
		if kind == "" {
			kind = KindLink
		}
		err := g.AddEdge(Edge{Src: l.Src, Dst: l.Dst, Kind: kind, Cost: l.Cost})
		if err != nil {
			return nil, warnings, fmt.Errorf("link #%d (%s->%s): %w", i+1, l.Src, l.Dst, err)
		}
	}
	return g, warnings, nil
}

// credentialEdges derives host<->host edges for every pair of hosts that
// share a logged-on user. Each unordered pair yields exactly one merged
// edge per direction whose label lists the contributing usernames; this
// keeps listings compact while remaining deterministic.
func credentialEdges(ds *model.Dataset, cost float64) []Edge {
	byUser := make(map[string]map[string]bool)
	for _, s := range ds.Sessions {
		set, ok := byUser[s.User]
		if !ok {
			set = make(map[string]bool)
			byUser[s.User] = set
		}
		set[s.Host] = true
	}

	users := make([]string, 0, len(byUser))
	for u := range byUser {
		users = append(users, u)
	}
	sort.Strings(users)

	type pair struct{ a, b string }
	labels := make(map[pair][]string)

	for _, u := range users {
		hosts := make([]string, 0, len(byUser[u]))
		for h := range byUser[u] {
			hosts = append(hosts, h)
		}
		sort.Strings(hosts)
		for i := 0; i < len(hosts); i++ {
			for j := i + 1; j < len(hosts); j++ {
				p := pair{hosts[i], hosts[j]}
				labels[p] = append(labels[p], u)
			}
		}
	}

	keys := make([]pair, 0, len(labels))
	for k := range labels {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].a != keys[j].a {
			return keys[i].a < keys[j].a
		}
		return keys[i].b < keys[j].b
	})

	edges := make([]Edge, 0, 2*len(keys))
	for _, k := range keys {
		label := strings.Join(labels[k], ",")
		edges = append(edges,
			Edge{Src: k.a, Dst: k.b, Kind: KindCredential, Label: label, Cost: cost},
			Edge{Src: k.b, Dst: k.a, Kind: KindCredential, Label: label, Cost: cost},
		)
	}
	return edges
}
