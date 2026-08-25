package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"golang.org/x/term"

	"network-graph-pivot/internal/graph"
	"network-graph-pivot/internal/model"
	"network-graph-pivot/internal/persist"
	"network-graph-pivot/internal/tui"
)

// graphFlags bundles the shared graph-construction flag set.
type graphFlags struct {
	fs       *flag.FlagSet
	opts     model.BuildOptions
	noDerive bool
}

func newGraphFlags(name string) *graphFlags {
	gf := &graphFlags{fs: flag.NewFlagSet(name, flag.ExitOnError)}
	gf.opts = model.DefaultBuildOptions()
	gf.fs.Float64Var(&gf.opts.SessionCost, "session-cost", gf.opts.SessionCost,
		"weight of derived credential edges")
	gf.fs.BoolVar(&gf.opts.DeriveCredentials, "derive", true,
		"derive credential edges from shared sessions")
	gf.fs.BoolVar(&gf.noDerive, "no-derive", false,
		"shorthand for -derive=false")
	return gf
}

// options resolves the final build options after parsing.
func (gf *graphFlags) options() model.BuildOptions {
	if gf.noDerive {
		gf.opts.DeriveCredentials = false
	}
	return gf.opts
}

func cmdIngest(args []string) error {
	gf := newGraphFlags("ingest")
	gf.fs.Parse(args)

	g, ds, warns, err := loadAndBuild(gf.fs.Args(), gf.options())
	if err != nil {
		return err
	}
	printWarnings(warns)
	fmt.Printf("dataset : %d hosts, %d ports, %d sessions, %d links\n",
		len(ds.Hosts), len(ds.Ports), len(ds.Sessions), len(ds.Links))
	fmt.Printf("graph   : %d nodes, %d edges\n", g.Order(), g.Size())
	return nil
}

func cmdPath(args []string) error {
	gf := newGraphFlags("path")
	gf.fs.Parse(args)

	positional := gf.fs.Args()
	if len(positional) < 3 {
		return fmt.Errorf("usage: ngp path <src> <dst> <inputs...>")
	}
	src, dst, files := positional[0], positional[1], positional[2:]

	g, _, warns, err := loadAndBuild(files, gf.options())
	if err != nil {
		return err
	}
	printWarnings(warns)

	p, err := g.ShortestPath(src, dst)
	if err != nil {
		return err
	}
	fmt.Println(p.Format())
	return nil
}

func cmdTui(args []string) error {
	gf := newGraphFlags("tui")
	gf.fs.Parse(args)

	g, _, warns, err := loadAndBuild(gf.fs.Args(), gf.options())
	if err != nil {
		return err
	}

	// Headless environments (pipes, CI) get a static overview instead of
	// the interactive dashboard.
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		fmt.Print(tui.RenderOverview(g, warns))
		return nil
	}
	if _, err := tea.NewProgram(tui.New(g, warns), tea.WithAltScreen()).Run(); err != nil {
		return fmt.Errorf("dashboard: %w", err)
	}
	return nil
}

func cmdExport(args []string) error {
	gf := newGraphFlags("export")
	out := gf.fs.String("o", "", "output snapshot path (required)")
	gf.fs.Parse(args)

	if *out == "" {
		return fmt.Errorf("export requires -o <file>")
	}
	_, ds, warns, err := loadAndBuild(gf.fs.Args(), gf.options())
	if err != nil {
		return err
	}
	printWarnings(warns)
	if err := persist.Save(*out, ds, gf.options(), gf.fs.Args()); err != nil {
		return err
	}
	fmt.Printf("snapshot written: %s (%d hosts, %d ports, %d sessions, %d links)\n",
		*out, len(ds.Hosts), len(ds.Ports), len(ds.Sessions), len(ds.Links))
	return nil
}

func cmdImport(args []string) error {
	gf := newGraphFlags("import")
	file := gf.fs.String("f", "", "snapshot path (required)")
	gf.fs.Parse(args)

	if *file == "" {
		return fmt.Errorf("import requires -f <file>")
	}
	snap, err := persist.Load(*file)
	if err != nil {
		return err
	}
	g, _, err := graph.Build(&snap.Dataset, snap.Options)
	if err != nil {
		return err
	}
	printWarnings(snap.Dataset.Warnings)
	fmt.Printf("snapshot : v%d generated %s\n",
		snap.Version, snap.GeneratedAt.Format("2006-01-02 15:04:05 MST"))
	if len(snap.Source) > 0 {
		fmt.Printf("sources  : %s\n", strings.Join(snap.Source, ", "))
	}
	fmt.Printf("dataset  : %d hosts, %d ports, %d sessions, %d links\n",
		len(snap.Dataset.Hosts), len(snap.Dataset.Ports),
		len(snap.Dataset.Sessions), len(snap.Dataset.Links))
	fmt.Printf("graph    : %d nodes, %d edges\n", g.Order(), g.Size())
	return nil
}

func cmdDemo(args []string) error {
	fs := flag.NewFlagSet("demo", flag.ExitOnError)
	out := fs.String("o", "", "write to file instead of stdout")
	fs.Parse(args)

	if *out == "" {
		fmt.Print(demoTopologyJSON)
		return nil
	}
	if err := os.WriteFile(*out, []byte(demoTopologyJSON), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", *out, err)
	}
	fmt.Printf("demo topology written: %s\n", *out)
	return nil
}
