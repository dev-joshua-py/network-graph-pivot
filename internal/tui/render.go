package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	titleStyle     = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
	dimStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	cursorStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("212"))
	errorStyle     = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("196"))
	filterStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("51"))
	panelStyle     = lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(lipgloss.Color("240"))
	sectionStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))
	criticalStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("196"))
	originTagStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("46"))
	destTagStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("208"))
)

const (
	defaultWidth  = 100
	defaultHeight = 30
	minBodyHeight = 6
)

// View renders header, dual panels, status and help lines.
func (m Model) View() string {
	w, h := m.width, m.height
	if w <= 0 {
		w = defaultWidth
	}
	if h <= 0 {
		h = defaultHeight
	}
	bodyH := h - 3 // header + status + help
	if bodyH < minBodyHeight {
		bodyH = minBodyHeight
	}

	leftW := w / 3
	if leftW < 28 {
		leftW = 28
	}
	if leftW > 44 {
		leftW = 44
	}
	rightW := w - leftW
	innerH := bodyH - 2 // panel borders
	iw := func(panelW int) int {
		v := panelW - 2 // panel borders
		if v < 10 {
			v = 10
		}
		return v
	}
	lwi, rwi := iw(leftW), iw(rightW)

	left := panelStyle.Render(strings.Join(fitLines(m.hostListLines(lwi, innerH), lwi, innerH), "\n"))
	right := panelStyle.Render(strings.Join(fitLines(m.detailLines(rwi, innerH), rwi, innerH), "\n"))

	header := titleStyle.Render("NETWORK GRAPH PIVOT") +
		dimStyle.Render(fmt.Sprintf("  %d nodes · %d edges", m.g.Order(), m.g.Size()))

	return strings.Join([]string{
		header,
		lipgloss.JoinHorizontal(lipgloss.Top, left, right),
		m.statusLine(),
		m.helpLine(),
	}, "\n")
}

// hostListLines renders the left panel: counters, active filter and the
// windowed host list around the cursor.
func (m Model) hostListLines(w, h int) []string {
	lines := []string{fmt.Sprintf("HOSTS %d/%d", len(m.visible), len(m.ids))}
	switch {
	case m.filtering:
		lines = append(lines, filterStyle.Render("/"+m.query+"▌"))
	case m.query != "":
		lines = append(lines, filterStyle.Render("/"+m.query))
	}

	rows := h - len(lines)
	if rows < 1 {
		rows = 1
	}
	start := m.cursor - rows/2
	if upper := len(m.visible) - rows; start > upper {
		start = upper
	}
	if start < 0 {
		start = 0
	}
	end := start + rows
	if end > len(m.visible) {
		end = len(m.visible)
	}

	for vi := start; vi < end; vi++ {
		id := m.ids[m.visible[vi]]
		tag := "   "
		switch id {
		case m.origin:
			tag = "[O]"
		case m.dest:
			tag = "[D]"
		}
		marker := " "
		if vi == m.cursor {
			marker = ">"
		}
		line := marker + " " + tag + " " + id
		if n, ok := m.g.Node(id); ok && n.IP != "" {
			line += "  " + n.IP
		}
		switch tag {
		case "[O]":
			line = strings.Replace(line, tag, originTagStyle.Render(tag), 1)
		case "[D]":
			line = strings.Replace(line, tag, destTagStyle.Render(tag), 1)
		}
		if vi == m.cursor {
			line = cursorStyle.Render(line)
		}
		lines = append(lines, line)
	}
	if len(m.visible) == 0 {
		lines = append(lines, dimStyle.Render("(no matches)"))
	}
	return lines
}

// detailLines renders the right panel: node details, connections and the
// pivot-path summary. The path block is built first so it reserves space
// at the bottom of the panel even on short terminals.
func (m Model) detailLines(_ int, h int) []string {
	var lines []string
	add := func(s string) { lines = append(lines, s) }

	var pathBlock []string
	padd := func(s string) { pathBlock = append(pathBlock, s) }
	padd(sectionStyle.Render("PATH SUMMARY"))
	switch {
	case m.origin == "" && m.dest == "":
		padd(dimStyle.Render("press o then d on hosts to trace a pivot path"))
	case m.pathErr != nil:
		padd(errorStyle.Render(fmt.Sprintf("%s ~> %s: unreachable", m.origin, m.dest)))
	case m.path == nil:
		padd(dimStyle.Render("select both endpoints"))
	default:
		p := m.path
		padd(fmt.Sprintf("%s ~> %s · cost %.2f · %d hop(s)", p.Src, p.Dst, p.Cost, p.Hops))
		if p.Hops == 0 {
			padd(dimStyle.Render("(origin equals destination)"))
		}
		for _, e := range p.Edges {
			label := e.Kind
			if e.Label != "" {
				label += ":" + e.Label
			}
			padd(fmt.Sprintf("  %s -> %s  [%s %.2f]", e.Src, e.Dst, label, e.Cost))
		}
	}

	connBudget := h - len(pathBlock) - 2
	if connBudget < 3 {
		connBudget = 3
	}

	id := m.currentID()
	add(sectionStyle.Render("NODE DETAILS"))
	if id == "" {
		add(dimStyle.Render("(no selection)"))
	} else {
		n, _ := m.g.Node(id)
		head := id
		if n.Critical {
			head += "  " + criticalStyle.Render("[CRITICAL]")
		}
		add(head)
		if n.IP != "" {
			add("ip:    " + n.IP)
		}
		if n.OS != "" {
			add("os:    " + n.OS)
		}
		if n.Role != "" {
			add("role:  " + n.Role)
		}
		if n.Zone != "" {
			add("zone:  " + n.Zone)
		}
		if len(n.Ports) > 0 {
			add(fmt.Sprintf("ports: %d open", len(n.Ports)))
			for _, p := range n.Ports {
				svc := p.Service
				if svc == "" {
					svc = "-"
				}
				add(fmt.Sprintf("  %-5d %-3s %s", p.Port, p.Proto, svc))
			}
		}
		if len(n.Sessions) > 0 {
			add("sessions:")
			for _, s := range n.Sessions {
				add(fmt.Sprintf("  %s (%s)", s.User, s.Type))
			}
		}
	}

	add("")
	add(sectionStyle.Render("CONNECTIONS"))
	outE := m.g.Out(id)
	inE := m.g.In(id)
	shown := 0
	budget := connBudget - 2
	for _, e := range outE {
		if shown >= budget {
			break
		}
		add(fmt.Sprintf("  -> %-14s %-10s %-12s %.2f", e.Dst, e.Kind, e.Label, e.Cost))
		shown++
	}
	for _, e := range inE {
		if shown >= budget {
			break
		}
		add(fmt.Sprintf("  <- %-14s %-10s %-12s %.2f", e.Src, e.Kind, e.Label, e.Cost))
		shown++
	}
	if total := len(outE) + len(inE); total > shown {
		add(dimStyle.Render(fmt.Sprintf("  ... +%d more", total-shown)))
	}

	lines = append(lines, "")
	lines = append(lines, pathBlock...)
	return lines
}

func (m Model) statusLine() string {
	base := fmt.Sprintf("hosts %d · edges %d · shown %d", m.g.Order(), m.g.Size(), len(m.visible))
	chips := ""
	if m.origin != "" {
		chips += "  origin=" + m.origin
	}
	if m.dest != "" {
		chips += "  dest=" + m.dest
	}
	tail := ""
	if m.status != "" {
		tail = "  |  " + m.status
	}
	if n := len(m.warn); n > 0 {
		tail += fmt.Sprintf("  ⚠ %d", n)
	}
	return base + chips + tail
}

func (m Model) helpLine() string {
	return dimStyle.Render("↑/↓ move · / filter · o origin · d destination · x clear path · c clear filter · q quit")
}
