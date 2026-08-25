package ingest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"network-graph-pivot/internal/model"
	"network-graph-pivot/internal/persist"
)

func writeFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestLoadJSONDocument(t *testing.T) {
	dir := t.TempDir()
	p := writeFile(t, dir, "topo.json", `{
		"hosts": [{"id": "h1", "ip": "10.0.0.1", "role": "server"}],
		"ports": [{"host": "h1", "port": 80}, {"host": "h1", "port": 99999}],
		"sessions": [{"user": "u1", "host": "h1"}],
		"links": [{"src": "h1", "dst": "h2", "cost": 2}]
	}`)
	ds, err := Load([]string{p})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(ds.Hosts) != 1 {
		t.Fatalf("hosts = %d, want 1", len(ds.Hosts))
	}
	if len(ds.Ports) != 1 {
		t.Fatalf("valid ports = %d, want 1 (99999 must be dropped)", len(ds.Ports))
	}
	if len(ds.Warnings) == 0 {
		t.Fatal("expected warning for the invalid port row")
	}
	if ds.Links[0].Cost != 2 {
		t.Fatalf("link cost = %v, want 2", ds.Links[0].Cost)
	}
	if ds.Ports[0].Proto != "tcp" || ds.Ports[0].State != "open" {
		t.Fatalf("defaults not applied: %+v", ds.Ports[0])
	}
}

func TestLoadCSVWithAliasHeaders(t *testing.T) {
	dir := t.TempDir()
	hosts := writeFile(t, dir, "hosts.csv",
		"hostname,address,platform,segment,crown_jewel\n"+
			"h1,10.0.0.5,Linux,dmz,true\n")
	ports := writeFile(t, dir, "ports.csv",
		"name,port,protocol,svc\n"+
			"h1,443,TCP,https\n"+
			"h1,notaport,tcp,bad\n")
	sessions := writeFile(t, dir, "sessions.csv",
		"account,node,logon_type\n"+
			"root,h1,ssh\n")
	links := writeFile(t, dir, "links.csv",
		"from,target,relation,metric\n"+
			"h1,h2,route,1.5\n"+
			"h2,h1,route,\n")

	ds, err := Load([]string{hosts, ports, sessions, links})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(ds.Hosts) != 1 || ds.Hosts[0].ID != "h1" ||
		!ds.Hosts[0].Critical || ds.Hosts[0].Zone != "dmz" {
		t.Fatalf("hosts misparsed: %+v", ds.Hosts)
	}
	if len(ds.Ports) != 1 || ds.Ports[0].Port != 443 ||
		ds.Ports[0].Proto != "tcp" || ds.Ports[0].Service != "https" {
		t.Fatalf("ports misparsed: %+v", ds.Ports)
	}
	if len(ds.Sessions) != 1 || ds.Sessions[0].User != "root" || ds.Sessions[0].Type != "ssh" {
		t.Fatalf("sessions misparsed: %+v", ds.Sessions)
	}
	if len(ds.Links) != 2 || ds.Links[0].Cost != 1.5 || ds.Links[0].Kind != "route" {
		t.Fatalf("links misparsed: %+v", ds.Links)
	}
	if ds.Links[1].Cost != 1 {
		t.Fatalf("empty metric should default to 1, got %v", ds.Links[1].Cost)
	}
	if len(ds.Warnings) == 0 {
		t.Fatal("expected warning for the non-numeric port row")
	}
}

func TestUnknownHeaderRejected(t *testing.T) {
	dir := t.TempDir()
	p := writeFile(t, dir, "junk.csv", "foo,bar\n1,2\n")
	_, err := Load([]string{p})
	if err == nil || !strings.Contains(err.Error(), "unrecognized header") {
		t.Fatalf("want unrecognized-header error, got %v", err)
	}
}

func TestMissingRequiredColumnRejected(t *testing.T) {
	dir := t.TempDir()
	p := writeFile(t, dir, "sessions_bad.csv", "user,place\nu,x\n")
	_, err := Load([]string{p})
	if err == nil || !strings.Contains(err.Error(), `missing required "host"`) {
		t.Fatalf(`want missing required "host" error, got %v`, err)
	}
}

func TestSnapshotAutoDetection(t *testing.T) {
	dir := t.TempDir()
	src := writeFile(t, dir, "in.json",
		`{"hosts":[{"id":"a"}],"links":[{"src":"a","dst":"b"}]}`)

	dsIn, err := Load([]string{src})
	if err != nil {
		t.Fatal(err)
	}
	snapPath := filepath.Join(dir, "snap.json")
	if err := persist.Save(snapPath, dsIn, model.DefaultBuildOptions(), []string{src}); err != nil {
		t.Fatal(err)
	}

	dsOut, err := Load([]string{snapPath})
	if err != nil {
		t.Fatalf("Load snapshot: %v", err)
	}
	if len(dsOut.Hosts) != 1 || len(dsOut.Links) != 1 {
		t.Fatalf("snapshot contents mismatched: %+v", dsOut)
	}
	found := false
	for _, w := range dsOut.Warnings {
		if strings.Contains(w, "snapshot v1 loaded") {
			found = true
		}
	}
	if !found {
		t.Fatal("expected a snapshot-loaded warning")
	}
}

func TestMissingFileErrors(t *testing.T) {
	if _, err := Load([]string{filepath.Join(t.TempDir(), "nope.json")}); err == nil {
		t.Fatal("expected an error for a missing file")
	}
}
