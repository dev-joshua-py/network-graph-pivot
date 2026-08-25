// Command ngp is a single-binary local network graph & pivot engine.
//
// It ingests host/port/session/link records (JSON or CSV), builds a
// directed weighted graph, computes least-cost pivot paths with Dijkstra
// and exposes everything through an interactive terminal dashboard.
package main

import (
	"fmt"
	"os"

	"network-graph-pivot/internal/graph"
	"network-graph-pivot/internal/ingest"
	"network-graph-pivot/internal/model"
)

const usageText = `ngp - local network graph & pivot engine

Usage:
  ngp ingest  <inputs...>               Validate inputs and print a summary
  ngp path    <src> <dst> <inputs...>   Least-cost pivot path between hosts
  ngp tui     <inputs...>               Interactive dashboard
  ngp export  -o <file> <inputs...>     Persist topology to a JSON snapshot
  ngp import  -f <file>                 Inspect a persisted snapshot
  ngp demo    [-o <file>]               Emit the bundled demo topology
  ngp help                              Show this help

Inputs mix freely: .json topology documents or persisted snapshots plus
.csv extracts whose record type (hosts/ports/sessions/links) is inferred
from the header row.

Graph flags (path/tui/export; must precede positional arguments):
  --session-cost float   weight of derived credential edges (default 1.25)
  --derive bool          derive credential edges from shared sessions
  --no-derive            shorthand for -derive=false

Exit codes: 0 success, 1 runtime error (incl. unreachable path), 2 usage.
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usageText)
		os.Exit(2)
	}

	name, args := os.Args[1], os.Args[2:]
	var err error
	switch name {
	case "ingest":
		err = cmdIngest(args)
	case "path":
		err = cmdPath(args)
	case "tui":
		err = cmdTui(args)
	case "export":
		err = cmdExport(args)
	case "import":
		err = cmdImport(args)
	case "demo":
		err = cmdDemo(args)
	case "help", "-h", "--help":
		fmt.Print(usageText)
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n%s", name, usageText)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

// loadAndBuild ingests the inputs then compiles the graph. It returns the
// merged dataset plus every warning collected along the way so callers can
// decide how to present them.
func loadAndBuild(files []string, opts model.BuildOptions) (*graph.Graph, *model.Dataset, []string, error) {
	if len(files) == 0 {
		return nil, nil, nil, fmt.Errorf("no input files given (run 'ngp help')")
	}
	ds, err := ingest.Load(files)
	if err != nil {
		return nil, nil, nil, err
	}
	g, warns, err := graph.Build(ds, opts)
	all := append(append([]string{}, ds.Warnings...), warns...)
	if err != nil {
		return nil, ds, all, err
	}
	return g, ds, all, nil
}

// printWarnings surfaces at most ten warnings on stderr with an overflow
// counter, keeping noisy datasets readable.
func printWarnings(all []string) {
	for i, w := range all {
		if i == 10 && len(all) > 10 {
			fmt.Fprintf(os.Stderr, "warning: ... and %d more\n", len(all)-10)
			break
		}
		fmt.Fprintf(os.Stderr, "warning: %s\n", w)
	}
}
