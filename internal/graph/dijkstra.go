package graph

import (
	"container/heap"
	"errors"
	"fmt"
	"strings"
)

// ErrUnreachable is returned when no path exists between origin and
// destination.
var ErrUnreachable = errors.New("destination is not reachable from origin")

// Path is a resolved least-cost route between two nodes.
type Path struct {
	Src   string
	Dst   string
	Cost  float64
	Hops  int
	Nodes []string // includes Src and Dst
	Edges []Edge   // len == Hops
}

// pqItem is one priority-queue entry.
type pqItem struct {
	node string
	cost float64
}

// priorityQueue implements heap.Interface ordered by cost, breaking ties
// lexicographically by node id so results stay deterministic.
type priorityQueue []pqItem

func (pq priorityQueue) Len() int { return len(pq) }
func (pq priorityQueue) Less(i, j int) bool {
	if pq[i].cost != pq[j].cost {
		return pq[i].cost < pq[j].cost
	}
	return pq[i].node < pq[j].node
}
func (pq priorityQueue) Swap(i, j int) { pq[i], pq[j] = pq[j], pq[i] }
func (pq *priorityQueue) Push(x any)   { *pq = append(*pq, x.(pqItem)) }
func (pq *priorityQueue) Pop() any {
	old := *pq
	n := len(old)
	it := old[n-1]
	*pq = old[:n-1]
	return it
}

// ShortestPath runs Dijkstra from src to dst and reconstructs the
// least-cost path. Unknown endpoints yield an error naming the node;
// unreachable destinations yield ErrUnreachable.
func (g *Graph) ShortestPath(src, dst string) (*Path, error) {
	if _, ok := g.nodes[src]; !ok {
		return nil, fmt.Errorf("unknown origin %q", src)
	}
	if _, ok := g.nodes[dst]; !ok {
		return nil, fmt.Errorf("unknown destination %q", dst)
	}
	if src == dst {
		return &Path{Src: src, Dst: dst, Nodes: []string{src}}, nil
	}

	dist := map[string]float64{src: 0}
	prev := make(map[string]Edge)
	done := make(map[string]bool)
	pq := &priorityQueue{{node: src}}

	for pq.Len() > 0 {
		cur := heap.Pop(pq).(pqItem)
		if done[cur.node] {
			continue
		}
		done[cur.node] = true
		if cur.node == dst {
			break
		}
		for _, e := range g.out[cur.node] {
			nd := cur.cost + e.Cost
			if old, seen := dist[e.Dst]; !seen || nd < old {
				dist[e.Dst] = nd
				prev[e.Dst] = e
				heap.Push(pq, pqItem{node: e.Dst, cost: nd})
			}
		}
	}

	total, ok := dist[dst]
	if !ok {
		return nil, ErrUnreachable
	}

	nodes := []string{dst}
	edges := make([]Edge, 0, 4)
	for cur := dst; cur != src; {
		e := prev[cur]
		edges = append(edges, e)
		cur = e.Src
		nodes = append(nodes, cur)
	}
	for i, j := 0, len(nodes)-1; i < j; i, j = i+1, j-1 {
		nodes[i], nodes[j] = nodes[j], nodes[i]
	}
	for i, j := 0, len(edges)-1; i < j; i, j = i+1, j-1 {
		edges[i], edges[j] = edges[j], edges[i]
	}
	return &Path{
		Src:   src,
		Dst:   dst,
		Cost:  total,
		Hops:  len(edges),
		Nodes: nodes,
		Edges: edges,
	}, nil
}

// Reachable maps every node reachable from src to its least total cost.
func (g *Graph) Reachable(src string) (map[string]float64, error) {
	if _, ok := g.nodes[src]; !ok {
		return nil, fmt.Errorf("unknown origin %q", src)
	}
	dist := map[string]float64{src: 0}
	done := make(map[string]bool)
	pq := &priorityQueue{{node: src}}
	for pq.Len() > 0 {
		cur := heap.Pop(pq).(pqItem)
		if done[cur.node] {
			continue
		}
		done[cur.node] = true
		for _, e := range g.out[cur.node] {
			nd := cur.cost + e.Cost
			if old, seen := dist[e.Dst]; !seen || nd < old {
				dist[e.Dst] = nd
				heap.Push(pq, pqItem{node: e.Dst, cost: nd})
			}
		}
	}
	return dist, nil
}

// Format renders a human readable multi-line description of the path.
func (p *Path) Format() string {
	if p == nil {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "path %s -> %s | cost %.2f | %d hop(s)", p.Src, p.Dst, p.Cost, p.Hops)
	if p.Hops == 0 {
		b.WriteString("\n  origin equals destination")
	}
	for i, e := range p.Edges {
		fmt.Fprintf(&b, "\n  %2d. %s --[%s", i+1, e.Src, e.Kind)
		if e.Label != "" {
			fmt.Fprintf(&b, ": %s", e.Label)
		}
		fmt.Fprintf(&b, "] %.2f --> %s", e.Cost, e.Dst)
	}
	return b.String()
}
