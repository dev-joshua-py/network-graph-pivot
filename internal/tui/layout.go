package tui

import (
	"fmt"
	"strings"

	"network-graph-pivot/internal/graph"
)

// fitLines clamps every line to w visual columns and the block to h rows,
// padding short lines with spaces so panel borders align.
func fitLines(lines []string, w, h int) []string {
	if len(lines) > h {
		lines = lines[:h]
	}
	out := make([]string, 0, h)
	for _, ln := range lines {
		out = append(out, padRight(visualTruncate(ln, w), w))
	}
	blank := strings.Repeat(" ", w)
	for len(out) < h {
		out = append(out, blank)
	}
	return out
}

// visualLen counts display cells ignoring ANSI escape sequences.
func visualLen(s string) int {
	n := 0
	inEsc := false
	for _, r := range s {
		if inEsc {
			if isTerminator(r) {
				inEsc = false
			}
			continue
		}
		if r == '\x1b' {
			inEsc = true
			continue
		}
		n++
	}
	return n
}

// visualTruncate cuts s to w display cells without splitting escapes.
func visualTruncate(s string, w int) string {
	if visualLen(s) <= w {
		return s
	}
	var b strings.Builder
	n := 0
	inEsc := false
	for _, r := range s {
		if inEsc {
			b.WriteRune(r)
			if isTerminator(r) {
				inEsc = false
			}
			continue
		}
		if r == '\x1b' {
			inEsc = true
			b.WriteRune(r)
			continue
		}
		if n >= w {
			break
		}
		b.WriteRune(r)
		n++
	}
	if strings.Contains(s, "\x1b") {
		b.WriteString("\x1b[0m") // stop styles bleeding into following rows
	}
	return b.String()
}

func isTerminator(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}

func padRight(s string, w int) string {
	if d := w - visualLen(s); d > 0 {
		return s + strings.Repeat(" ", d)
	}
	return s
}

// RenderOverview renders a static summary of the graph for non-TTY runs
// (pipes, CI) and for quick sanity checks.
func RenderOverview(g *graph.Graph, warnings []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "network graph: %d nodes, %d edges\n", g.Order(), g.Size())
	for _, id := range g.NodeIDs() {
		n, _ := g.Node(id)
		inN, outN := g.Degree(id)
		flags := ""
		if n.Critical {
			flags = " [CRITICAL]"
		}
		fmt.Fprintf(&b, "  %-16s %-15s %-18s zone=%-8s ports=%d sess=%d in=%d out=%d%s\n",
			id, n.IP, n.Role, n.Zone, len(n.Ports), len(n.Sessions), inN, outN, flags)
	}
	for _, wn := range warnings {
		fmt.Fprintf(&b, "warning: %s\n", wn)
	}
	return b.String()
}
