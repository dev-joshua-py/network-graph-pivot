// Package tui implements the interactive terminal dashboard for exploring
// hosts, connections and pivot paths.
package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"network-graph-pivot/internal/graph"
)

// Model is the bubbletea model backing the dashboard.
type Model struct {
	g       *graph.Graph
	warn    []string
	ids     []string // sorted node ids
	visible []int    // indexes into ids surviving the active filter

	cursor    int
	query     string
	filtering bool // keystrokes feed the search box

	origin  string
	dest    string
	path    *graph.Path
	pathErr error

	width, height int
	status        string
}

// New wires a dashboard model around a built graph.
func New(g *graph.Graph, warnings []string) Model {
	m := Model{
		g:    g,
		warn: warnings,
		ids:  g.NodeIDs(),
	}
	m.status = "ready"
	m.refilter()
	return m
}

// Init satisfies tea.Model; no background work is needed.
func (m Model) Init() tea.Cmd { return nil }

// currentID resolves the node under the cursor ("" when none).
func (m Model) currentID() string {
	if len(m.visible) == 0 {
		return ""
	}
	idx := m.cursor
	if idx >= len(m.visible) {
		idx = len(m.visible) - 1
	}
	if idx < 0 {
		idx = 0
	}
	return m.ids[m.visible[idx]]
}

// refilter rebuilds the visible index list from the query, matching
// against id, ip, os, role and zone.
func (m *Model) refilter() {
	q := strings.ToLower(strings.TrimSpace(m.query))
	visible := make([]int, 0, len(m.ids))
	for i, id := range m.ids {
		if q == "" {
			visible = append(visible, i)
			continue
		}
		hay := id
		if n, ok := m.g.Node(id); ok {
			hay = strings.Join([]string{id, n.IP, n.OS, n.Role, n.Zone}, " ")
		}
		if strings.Contains(strings.ToLower(hay), q) {
			visible = append(visible, i)
		}
	}
	m.visible = visible
	m.clampCursor()
}

func (m *Model) clampCursor() {
	if m.cursor >= len(m.visible) {
		m.cursor = len(m.visible) - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
}

func (m *Model) move(delta int) {
	if len(m.visible) == 0 {
		return
	}
	m.cursor += delta
	m.clampCursor()
}

// recomputePath refreshes the cached shortest-path result.
func (m *Model) recomputePath() {
	if m.origin != "" && m.dest != "" {
		m.path, m.pathErr = m.g.ShortestPath(m.origin, m.dest)
	} else {
		m.path, m.pathErr = nil, nil
	}
}

// Update handles key presses and terminal resizes.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil

	case tea.KeyMsg:
		key := msg.String()

		if m.filtering {
			switch key {
			case "enter", "esc":
				m.filtering = false
			case "backspace":
				if r := []rune(m.query); len(r) > 0 {
					m.query = string(r[:len(r)-1])
					m.refilter()
				}
			case "up", "down":
				m.filtering = false
				if key == "up" {
					m.move(-1)
				} else {
					m.move(1)
				}
			default:
				if len(key) == 1 { // printable ASCII rune
					m.query += key
					m.refilter()
				}
			}
			return m, nil
		}

		switch key {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "up", "k":
			m.move(-1)
		case "down", "j":
			m.move(1)
		case "/":
			m.filtering = true
		case "o":
			if id := m.currentID(); id != "" {
				if m.dest == id {
					m.dest = ""
				}
				m.origin = id
				m.recomputePath()
				m.status = fmt.Sprintf("origin set to %s", id)
			}
		case "d":
			if id := m.currentID(); id != "" {
				if m.origin == id {
					m.origin = ""
				}
				m.dest = id
				m.recomputePath()
				m.status = fmt.Sprintf("destination set to %s", id)
			}
		case "x":
			m.origin, m.dest = "", ""
			m.path, m.pathErr = nil, nil
			m.status = "path selection cleared"
		case "c":
			m.query = ""
			m.refilter()
			m.status = "filter cleared"
		}
	}
	return m, nil
}
