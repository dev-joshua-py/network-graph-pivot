package graph

import (
	"fmt"
	"strings"
	"testing"

	"network-graph-pivot/internal/model"
)

// demoDataset mirrors testdata/demo_topology.json closely enough to assert
// real pivot semantics end to end.
func demoDataset() *model.Dataset {
	host := func(id string) model.HostRecord { return model.HostRecord{ID: id} }
	return &model.Dataset{
		Hosts: []model.HostRecord{
			host("vpn-gw"), host("fw-core"), host("dmz-web01"), host("dmz-mail01"),
			host("jump-01"), host("dc-01"), host("fs-01"), host("sql-01"),
			host("ws-alice"), host("ws-bob"), host("ot-historian"),
		},
		Ports: []model.PortRecord{
			{Host: "dc-01", Port: 445, Proto: "tcp", Service: "smb"},
			{Host: "sql-01", Port: 1433, Proto: "tcp", Service: "mssql"},
		},
		Sessions: []model.SessionRecord{
			{User: "alice", Host: "ws-alice", Type: "console"},
			{User: "alice", Host: "jump-01", Type: "ssh"},
			{User: "bob", Host: "ws-bob", Type: "console"},
			{User: "bob", Host: "fs-01", Type: "smb"},
			{User: "svc-backup", Host: "dc-01", Type: "winrm"},
			{User: "svc-backup", Host: "fs-01", Type: "local"},
			{User: "svc-backup", Host: "sql-01", Type: "local"},
			{User: "administrator", Host: "dc-01", Type: "console"},
		},
		Links: []model.LinkRecord{
			{Src: "vpn-gw", Dst: "dmz-web01"},
			{Src: "vpn-gw", Dst: "dmz-mail01"},
			{Src: "dmz-web01", Dst: "jump-01"},
			{Src: "jump-01", Dst: "dc-01", Kind: "winrm", Cost: 1.5},
			{Src: "dc-01", Dst: "fs-01"},
			{Src: "dc-01", Dst: "sql-01"},
			{Src: "fw-core", Dst: "dc-01", Kind: "trust", Cost: 2},
			{Src: "fw-core", Dst: "vpn-gw"},
		},
	}
}

func TestBuildCounts(t *testing.T) {
	ds := demoDataset()
	ds.Normalize()
	g, warns, err := Build(ds, model.DefaultBuildOptions())
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if len(warns) != 0 {
		t.Fatalf("unexpected warnings: %v", warns)
	}
	if g.Order() != 11 {
		t.Fatalf("order = %d, want 11", g.Order())
	}
	// links 8 + credentials: alice 1 pair, bob 1 pair, svc-backup 3 pairs,
	// each pair producing two directed edges => 8 + 5*2 = 18.
	if g.Size() != 18 {
		t.Fatalf("size = %d, want 18", g.Size())
	}
}

func TestStubNodesFromOrphanRecords(t *testing.T) {
	ds := &model.Dataset{
		Ports:    []model.PortRecord{{Host: "ghost", Port: 80}},
		Sessions: []model.SessionRecord{{User: "u", Host: "ghost"}},
	}
	ds.Normalize()
	g, warns, err := Build(ds, model.DefaultBuildOptions())
	if err != nil {
		t.Fatal(err)
	}
	if g.Order() != 1 {
		t.Fatalf("order = %d, want 1", g.Order())
	}
	stubWarns := 0
	for _, w := range warns {
		if strings.Contains(w, "stub node") {
			stubWarns++
		}
	}
	if stubWarns != 1 {
		t.Fatalf("want exactly one stub warning, got %d: %v", stubWarns, warns)
	}
	n, ok := g.Node("ghost")
	if !ok {
		t.Fatal("ghost node missing")
	}
	if len(n.Ports) != 1 || len(n.Sessions) != 1 {
		t.Fatalf("stub aggregation wrong: %+v", n)
	}
}

func TestEdgeValidation(t *testing.T) {
	g := New()
	cases := []struct {
		name    string
		e       Edge
		wantErr string
	}{
		{"negative cost", Edge{Src: "a", Dst: "b", Cost: -1}, "invalid cost"},
		{"zero cost", Edge{Src: "a", Dst: "b", Cost: 0}, "invalid cost"},
		{"self loop", Edge{Src: "a", Dst: "a", Cost: 1}, "self loop"},
		{"empty endpoint", Edge{Src: "", Dst: "b", Cost: 1}, "non-empty"},
	}
	for _, tc := range cases {
		err := g.AddEdge(tc.e)
		if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
			t.Fatalf("%s: want error containing %q, got %v", tc.name, tc.wantErr, err)
		}
	}
}

func TestAdjacencySortedDeterministic(t *testing.T) {
	ds := demoDataset()
	ds.Normalize()
	g, _, err := Build(ds, model.DefaultBuildOptions())
	if err != nil {
		t.Fatal(err)
	}
	first := g.Out("dc-01")
	for i := 0; i < 3; i++ {
		again := g.Out("dc-01")
		if fmt.Sprint(again) != fmt.Sprint(first) {
			t.Fatalf("Out(dc-01) not stable:\n%v\n%v", first, again)
		}
	}
	var dsts []string
	for _, e := range first {
		dsts = append(dsts, e.Dst)
	}
	for i := 1; i < len(dsts); i++ {
		if dsts[i-1] > dsts[i] {
			t.Fatalf("adjacency not sorted by destination: %v", dsts)
		}
	}
}
