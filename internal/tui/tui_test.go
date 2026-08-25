package tui

import (
	"strings"
	"testing"

	"network-graph-pivot/internal/graph"
	"network-graph-pivot/internal/model"
)

func tinyGraph(t *testing.T) *graph.Graph {
	t.Helper()
	ds := &model.Dataset{
		Hosts: []model.HostRecord{
			{ID: "alpha", IP: "10.0.0.1", Role: "server", Zone: "dmz"},
			{ID: "beta", IP: "10.0.0.2", Role: "workstation", Zone: "corp"},
			{ID: "gamma", IP: "10.0.0.3", Role: "server", Zone: "core"},
		},
		Links: []model.LinkRecord{{Src: "alpha", Dst: "beta"}, {Src: "beta", Dst: "gamma"}},
	}
	ds.Normalize()
	g, _, err := graph.Build(ds, model.DefaultBuildOptions())
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestFilterMatchesAttributes(t *testing.T) {
	m := New(tinyGraph(t), nil)
	if len(m.visible) != 3 {
		t.Fatalf("visible = %d, want 3", len(m.visible))
	}

	m.query = "10.0.0.2"
	m.refilter()
	if len(m.visible) != 1 || m.currentID() != "beta" {
		t.Fatalf("ip filter failed: visible=%v current=%q", m.visible, m.currentID())
	}

	m.query = "WORKSTATION"
	m.refilter()
	if len(m.visible) != 1 || m.currentID() != "beta" {
		t.Fatal("case-insensitive role filter failed")
	}

	m.query = "zzz"
	m.refilter()
	if len(m.visible) != 0 || m.currentID() != "" {
		t.Fatal("no-match filter should empty the list")
	}
}

func TestCursorClampedOnShrink(t *testing.T) {
	m := New(tinyGraph(t), nil)
	m.move(10) // clamps to the last row
	if m.currentID() != "gamma" {
		t.Fatalf("cursor at %q, want gamma", m.currentID())
	}
	m.query = "alp"
	m.refilter()
	if m.currentID() != "alpha" {
		t.Fatalf("post-filter cursor at %q, want alpha", m.currentID())
	}
}

func TestPathSelectionAndRecompute(t *testing.T) {
	g := tinyGraph(t)
	m := New(g, nil)

	m.origin = "alpha"
	m.dest = "gamma"
	m.recomputePath()
	if m.pathErr != nil || m.path == nil {
		t.Fatalf("expected a path, got err=%v path=%v", m.pathErr, m.path)
	}
	if m.path.Cost != 2 || m.path.Hops != 2 {
		t.Fatalf("path cost/hops wrong: %.2f/%d", m.path.Cost, m.path.Hops)
	}

	m.origin, m.dest = "", ""
	m.recomputePath()
	if m.path != nil || m.pathErr != nil {
		t.Fatal("clearing endpoints must reset the cached path")
	}
}

func TestVisualHelpers(t *testing.T) {
	if got := visualLen("\x1b[31mabc\x1b[0m"); got != 3 {
		t.Fatalf("visualLen = %d, want 3", got)
	}
	tr := visualTruncate("\x1b[31mabcdef\x1b[0m", 4)
	if visualLen(tr) != 4 {
		t.Fatalf("truncated visual length = %d, want 4", visualLen(tr))
	}
	if !strings.HasSuffix(tr, "\x1b[0m") {
		t.Fatal("reset sequence missing after truncation")
	}
	if padded := padRight("ab", 5); visualLen(padded) != 5 {
		t.Fatal("padRight failed to reach the target width")
	}
}

func TestFitLinesClamps(t *testing.T) {
	out := fitLines([]string{"one", "two", "three", "four"}, 3, 2)
	if len(out) != 2 {
		t.Fatalf("rows = %d, want 2", len(out))
	}
	for _, ln := range out {
		if visualLen(ln) != 3 {
			t.Fatalf("width mismatch in %q", ln)
		}
	}
	if out[0] != "one" {
		t.Fatalf("out[0] = %q, want \"one\"", out[0])
	}
}
