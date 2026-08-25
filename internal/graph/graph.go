// Package graph builds the directed host graph from ingested records and
// provides the analytics used for pivot path discovery.
package graph

import (
	"errors"
	"fmt"
	"math"
	"sort"

	"network-graph-pivot/internal/model"
)

// Edge kinds produced during construction.
const (
	KindLink       = "link"       // explicit topology edge supplied by input
	KindCredential = "credential" // derived from shared user sessions
)

// Node aggregates everything known about one host.
type Node struct {
	ID       string
	IP       string
	OS       string
	Role     string
	Zone     string
	Critical bool
	Ports    []model.PortRecord
	Sessions []model.SessionRecord
}

// Edge is one directed weighted relationship between two nodes.
type Edge struct {
	Src string
	Dst string
	// Kind classifies the edge: link, credential, or any custom kind
	// supplied by the input data.
	Kind string
	// Label distinguishes parallel edges, e.g. the shared username of a
	// credential edge.
	Label string
	Cost  float64
}

// Graph is a directed weighted multigraph over host nodes.
type Graph struct {
	nodes map[string]*Node
	out   map[string][]Edge // outgoing edges per node id
	in    map[string][]Edge // incoming edges per node id
}

// New returns an empty graph.
func New() *Graph {
	return &Graph{
		nodes: make(map[string]*Node),
		out:   make(map[string][]Edge),
		in:    make(map[string][]Edge),
	}
}

// node fetches or lazily creates a stub node.
func (g *Graph) node(id string) *Node {
	n, ok := g.nodes[id]
	if !ok {
		n = &Node{ID: id}
		g.nodes[id] = n
	}
	return n
}

// HasNode reports whether id is present.
func (g *Graph) HasNode(id string) bool {
	_, ok := g.nodes[id]
	return ok
}

// AddNode creates or updates a node from a host record. Later records win
// per field so repeated definitions merge instead of clash.
func (g *Graph) AddNode(h model.HostRecord) error {
	if h.ID == "" {
		return errors.New("host record without id")
	}
	n := g.node(h.ID)
	if h.IP != "" {
		n.IP = h.IP
	}
	if h.OS != "" {
		n.OS = h.OS
	}
	if h.Role != "" {
		n.Role = h.Role
	}
	if h.Zone != "" {
		n.Zone = h.Zone
	}
	if h.Critical {
		n.Critical = true
	}
	return nil
}

// AddEdge inserts a directed edge. Parallel edges are allowed; self loops
// and non-positive or non-finite costs are rejected because Dijkstra
// requires strictly positive weights.
func (g *Graph) AddEdge(e Edge) error {
	switch {
	case e.Src == "" || e.Dst == "":
		return errors.New("edge endpoints must be non-empty")
	case e.Src == e.Dst:
		return fmt.Errorf("self loop on %q rejected", e.Src)
	case math.IsNaN(e.Cost) || math.IsInf(e.Cost, 0) || e.Cost <= 0:
		return fmt.Errorf("edge %s->%s has invalid cost %g", e.Src, e.Dst, e.Cost)
	}
	g.node(e.Src)
	g.node(e.Dst)
	g.out[e.Src] = append(g.out[e.Src], e)
	g.in[e.Dst] = append(g.in[e.Dst], e)
	return nil
}

// Node returns the node registered under id.
func (g *Graph) Node(id string) (*Node, bool) {
	n, ok := g.nodes[id]
	return n, ok
}

// NodeIDs returns every node id sorted lexicographically.
func (g *Graph) NodeIDs() []string {
	ids := make([]string, 0, len(g.nodes))
	for id := range g.nodes {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// Out returns a sorted copy of the edges leaving id.
func (g *Graph) Out(id string) []Edge {
	return sortEdges(g.out[id])
}

// In returns a sorted copy of the edges entering id.
func (g *Graph) In(id string) []Edge {
	return sortEdges(g.in[id])
}

// Degree returns the number of incoming and outgoing edges of id.
func (g *Graph) Degree(id string) (inN, outN int) {
	return len(g.in[id]), len(g.out[id])
}

// Order returns the number of nodes.
func (g *Graph) Order() int {
	return len(g.nodes)
}

// Size returns the total number of edge instances.
func (g *Graph) Size() int {
	n := 0
	for _, es := range g.out {
		n += len(es)
	}
	return n
}

// sortEdges gives adjacency listings a stable order for display and tests.
func sortEdges(es []Edge) []Edge {
	if len(es) == 0 {
		return nil
	}
	cp := make([]Edge, len(es))
	copy(cp, es)
	sort.Slice(cp, func(i, j int) bool {
		a, b := cp[i], cp[j]
		if a.Dst != b.Dst {
			return a.Dst < b.Dst
		}
		if a.Src != b.Src {
			return a.Src < b.Src
		}
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		return a.Label < b.Label
	})
	return cp
}
