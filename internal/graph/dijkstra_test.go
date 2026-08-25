package graph

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"network-graph-pivot/internal/model"
)

// diamond: a->b(1), a->c(1), b->d(1), c->d(1). Equal-cost alternatives are
// resolved deterministically (lexicographic tie-break).
func diamondGraph(t *testing.T) *Graph {
	t.Helper()
	g := New()
	for _, id := range []string{"a", "b", "c", "d"} {
		if err := g.AddNode(model.HostRecord{ID: id}); err != nil {
			t.Fatal(err)
		}
	}
	edges := []Edge{
		{Src: "a", Dst: "b", Kind: KindLink, Cost: 1},
		{Src: "a", Dst: "c", Kind: KindLink, Cost: 1},
		{Src: "b", Dst: "d", Kind: KindLink, Cost: 1},
		{Src: "c", Dst: "d", Kind: KindLink, Cost: 1},
	}
	for _, e := range edges {
		if err := g.AddEdge(e); err != nil {
			t.Fatalf("AddEdge(%+v): %v", e, err)
		}
	}
	return g
}

func TestShortestPathDiamondTieBreak(t *testing.T) {
	g := diamondGraph(t)

	// Pop order for the equal-cost frontier is b before c, so d's
	// predecessor is locked to b; the path must be a-b-d every time.
	for run := 0; run < 5; run++ {
		p, err := g.ShortestPath("a", "d")
		if err != nil {
			t.Fatalf("run %d: %v", run, err)
		}
		want := []string{"a", "b", "d"}
		if fmt.Sprint(p.Nodes) != fmt.Sprint(want) {
			t.Fatalf("run %d: nodes = %v, want %v", run, p.Nodes, want)
		}
		if p.Cost != 2 {
			t.Fatalf("run %d: cost = %v, want 2", run, p.Cost)
		}
		if p.Hops != 2 || len(p.Edges) != 2 {
			t.Fatalf("run %d: hops=%d edges=%d, want 2/2", run, p.Hops, len(p.Edges))
		}
	}
}

func TestParallelEdgesPickCheapest(t *testing.T) {
	g := New()
	if err := g.AddNode(model.HostRecord{ID: "x"}); err != nil {
		t.Fatal(err)
	}
	if err := g.AddNode(model.HostRecord{ID: "y"}); err != nil {
		t.Fatal(err)
	}
	if err := g.AddEdge(Edge{Src: "x", Dst: "y", Kind: KindLink, Label: "slow", Cost: 5}); err != nil {
		t.Fatal(err)
	}
	if err := g.AddEdge(Edge{Src: "x", Dst: "y", Kind: KindLink, Label: "fast", Cost: 2}); err != nil {
		t.Fatal(err)
	}
	p, err := g.ShortestPath("x", "y")
	if err != nil {
		t.Fatal(err)
	}
	if p.Cost != 2 {
		t.Fatalf("cost = %v, want 2", p.Cost)
	}
	if p.Edges[0].Label != "fast" {
		t.Fatalf("chose edge %q, want \"fast\"", p.Edges[0].Label)
	}
}

func TestUnreachableDestination(t *testing.T) {
	g := diamondGraph(t)
	if err := g.AddNode(model.HostRecord{ID: "island"}); err != nil {
		t.Fatal(err)
	}
	_, err := g.ShortestPath("a", "island")
	if !errors.Is(err, ErrUnreachable) {
		t.Fatalf("want ErrUnreachable, got %v", err)
	}

	reach, rerr := g.Reachable("a")
	if rerr != nil {
		t.Fatal(rerr)
	}
	if len(reach) != 4 {
		t.Fatalf("reachable set = %d nodes, want 4", len(reach))
	}
	islandReach, rerr := g.Reachable("island")
	if rerr != nil {
		t.Fatal(rerr)
	}
	if len(islandReach) != 1 {
		t.Fatalf("island reachable set = %d, want 1 (itself)", len(islandReach))
	}
}

func TestUnknownEndpointsRejected(t *testing.T) {
	g := diamondGraph(t)
	if _, err := g.ShortestPath("nope", "a"); err == nil || errors.Is(err, ErrUnreachable) {
		t.Fatalf("want unknown-origin error, got %v", err)
	}
	if _, err := g.ShortestPath("a", "nope"); err == nil || errors.Is(err, ErrUnreachable) {
		t.Fatalf("want unknown-destination error, got %v", err)
	}
	if _, err := g.Reachable("ghost"); err == nil {
		t.Fatal("Reachable must reject unknown origins")
	}
}

func TestTrivialPath(t *testing.T) {
	g := diamondGraph(t)
	p, err := g.ShortestPath("b", "b")
	if err != nil {
		t.Fatal(err)
	}
	if p.Cost != 0 || p.Hops != 0 || len(p.Nodes) != 1 || len(p.Edges) != 0 {
		t.Fatalf("trivial path wrong: %+v", p)
	}
}

func TestFormatContainsHopsAndKinds(t *testing.T) {
	g := diamondGraph(t)
	p, err := g.ShortestPath("a", "d")
	if err != nil {
		t.Fatal(err)
	}
	s := p.Format()
	if !strings.Contains(s, "a -> d") || !strings.Contains(s, "2 hop(s)") ||
		strings.Contains(s, "origin equals") {
		t.Fatalf("format output unexpected: %q", s)
	}
}
