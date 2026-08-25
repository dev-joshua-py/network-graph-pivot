package graph

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"network-graph-pivot/internal/model"
)

func buildDemo(t *testing.T, opts model.BuildOptions) (*Graph, []string) {
	t.Helper()
	ds := demoDataset()
	ds.Normalize()
	g, warns, err := Build(ds, opts)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	return g, warns
}

func TestCredentialPivotChain(t *testing.T) {
	g, _ := buildDemo(t, model.DefaultBuildOptions())

	// ws-alice -cred(alice)-> jump-01 -winrm-> dc-01 -link-> sql-01.
	// The final hop rides the cheap dc->sql link (1.0) rather than the
	// svc-backup credential (1.25): total 1.25 + 1.5 + 1.0 = 3.75.
	p, err := g.ShortestPath("ws-alice", "sql-01")
	if err != nil {
		t.Fatalf("path: %v", err)
	}
	want := []string{"ws-alice", "jump-01", "dc-01", "sql-01"}
	if fmt.Sprint(p.Nodes) != fmt.Sprint(want) {
		t.Fatalf("nodes = %v, want %v", p.Nodes, want)
	}
	if math.Abs(p.Cost-3.75) > 1e-9 {
		t.Fatalf("cost = %v, want 3.75", p.Cost)
	}
	wantKinds := []string{KindCredential, "winrm", KindLink}
	gotKinds := []string{p.Edges[0].Kind, p.Edges[1].Kind, p.Edges[2].Kind}
	if fmt.Sprint(gotKinds) != fmt.Sprint(wantKinds) {
		t.Fatalf("kinds = %v, want %v", gotKinds, wantKinds)
	}
	if p.Edges[0].Label != "alice" {
		t.Fatalf("first-hop label = %q, want alice", p.Edges[0].Label)
	}
}

func TestChainedCredentialPivot(t *testing.T) {
	g, _ := buildDemo(t, model.DefaultBuildOptions())

	// ws-bob -cred(bob)-> fs-01 -cred(svc-backup)-> sql-01 = 2.50.
	// Two different accounts chain through the file server; no explicit
	// links exist on this route at all.
	p, err := g.ShortestPath("ws-bob", "sql-01")
	if err != nil {
		t.Fatalf("path: %v", err)
	}
	want := []string{"ws-bob", "fs-01", "sql-01"}
	if fmt.Sprint(p.Nodes) != fmt.Sprint(want) {
		t.Fatalf("nodes = %v, want %v", p.Nodes, want)
	}
	if math.Abs(p.Cost-2.50) > 1e-9 {
		t.Fatalf("cost = %v, want 2.50", p.Cost)
	}
	if p.Edges[0].Label != "bob" || p.Edges[1].Label != "svc-backup" {
		t.Fatalf("labels = %q / %q", p.Edges[0].Label, p.Edges[1].Label)
	}
}

func TestCredentialEdgesAreBidirectional(t *testing.T) {
	g, _ := buildDemo(t, model.DefaultBuildOptions())
	found := 0
	for _, e := range g.Out("jump-01") {
		if e.Kind == KindCredential && e.Dst == "ws-alice" {
			found++
			if math.Abs(e.Cost-1.25) > 1e-9 {
				t.Fatalf("credential cost = %v, want 1.25", e.Cost)
			}
		}
	}
	if found != 1 {
		t.Fatalf("expected reverse credential edge, found %d", found)
	}
}

func TestDeriveDisabled(t *testing.T) {
	g, _ := buildDemo(t, model.BuildOptions{DeriveCredentials: false})
	if g.Size() != 8 {
		t.Fatalf("size = %d, want 8 (links only)", g.Size())
	}
}

func TestInvalidSessionCostRejected(t *testing.T) {
	ds := demoDataset()
	ds.Normalize()
	if _, _, err := Build(ds, model.BuildOptions{DeriveCredentials: true, SessionCost: 0}); err == nil {
		t.Fatal("expected error for zero session cost with derivation on")
	}
}

func TestExplicitLinkErrorCarriesIndex(t *testing.T) {
	// A self-loop link survives Normalize (src==dst is valid input shape)
	// but must abort Build with a precise message.
	ds := &model.Dataset{Links: []model.LinkRecord{{Src: "a", Dst: "a"}}}
	ds.Normalize()
	_, _, err := Build(ds, model.BuildOptions{DeriveCredentials: false})
	if err == nil {
		t.Fatal("expected self-loop link to abort Build")
	}
	if !strings.Contains(err.Error(), "link #1") || !strings.Contains(err.Error(), "a->a") {
		t.Fatalf("error lacks context: %v", err)
	}
}
