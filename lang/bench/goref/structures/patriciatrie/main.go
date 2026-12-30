package main

import (
	"fmt"
	"strings"
)

var syllables = [16]string{
	"ka", "ro", "mi", "ta", "nu", "shi", "lo", "ve",
	"da", "zu", "pre", "an", "ter", "ing", "o", "s",
}

func writeWord(buf []byte, i int) []byte {
	n := (i * 7919) % 60013
	var digits [8]int
	k := 0
	for {
		digits[k] = n & 15
		k++
		if n < 16 {
			break
		}
		n = (n >> 4) - 1
	}
	out := buf[:0]
	for j := k - 1; j >= 0; j-- {
		out = append(out, syllables[digits[j]]...)
	}
	return out
}

type edge struct {
	off   uint32
	len   uint16
	first byte
	child int32
}

type radixNode struct {
	count int32
	total int32
	edges []edge
}

// patriciaTrie is a compressed radix tree storing edge labels in a contiguous byte arena.
type patriciaTrie struct {
	nodes  []radixNode
	labels []byte
}

func newPatriciaTrie() *patriciaTrie {
	return &patriciaTrie{
		nodes:  make([]radixNode, 1, 65536),
		labels: make([]byte, 0, 262144),
	}
}

func (t *patriciaTrie) allocLabel(b []byte) (uint32, uint16) {
	off := uint32(len(t.labels))
	t.labels = append(t.labels, b...)
	return off, uint16(len(b))
}

func (t *patriciaTrie) allocNode(count, total int32) int32 {
	id := int32(len(t.nodes))
	t.nodes = append(t.nodes, radixNode{count: count, total: total})
	return id
}

func commonPrefix(a, b []byte) int {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	i := 0
	for i < n && a[i] == b[i] {
		i++
	}
	return i
}

func (t *patriciaTrie) insert(w []byte) {
	cur := int32(0)
	for {
		t.nodes[cur].total++
		if len(w) == 0 {
			t.nodes[cur].count++
			return
		}
		first := w[0]
		edges := t.nodes[cur].edges
		idx := -1
		for i := range edges {
			if edges[i].first == first {
				idx = i
				break
			}
		}
		if idx < 0 {
			off, l := t.allocLabel(w)
			leaf := t.allocNode(1, 1)
			t.nodes[cur].edges = append(t.nodes[cur].edges, edge{
				off:   off,
				len:   l,
				first: first,
				child: leaf,
			})
			return
		}

		e := edges[idx]
		lbl := t.labels[e.off : e.off+uint32(e.len)]
		shared := commonPrefix(w, lbl)
		if shared == int(e.len) {
			w = w[shared:]
			cur = e.child
			continue
		}

		// Split the existing edge at the mismatch point.
		childTotal := t.nodes[e.child].total
		splitID := t.allocNode(0, childTotal)
		remOff := e.off + uint32(shared)
		remLen := e.len - uint16(shared)
		t.nodes[splitID].edges = make([]edge, 1, 2)
		t.nodes[splitID].edges[0] = edge{
			off:   remOff,
			len:   remLen,
			first: t.labels[remOff],
			child: e.child,
		}
		t.nodes[cur].edges[idx].len = uint16(shared)
		t.nodes[cur].edges[idx].child = splitID

		w = w[shared:]
		cur = splitID
	}
}

func (t *patriciaTrie) find(w []byte) int32 {
	cur := int32(0)
	for len(w) > 0 {
		first := w[0]
		edges := t.nodes[cur].edges
		found := false
		for i := range edges {
			if edges[i].first == first {
				e := edges[i]
				el := int(e.len)
				if len(w) < el {
					return 0
				}
				lbl := t.labels[e.off : e.off+uint32(el)]
				for j := 0; j < el; j++ {
					if w[j] != lbl[j] {
						return 0
					}
				}
				w = w[el:]
				cur = e.child
				found = true
				break
			}
		}
		if !found {
			return 0
		}
	}
	return t.nodes[cur].count
}

func hasPrefixBytes(s, prefix []byte) bool {
	if len(s) < len(prefix) {
		return false
	}
	for i := range prefix {
		if s[i] != prefix[i] {
			return false
		}
	}
	return true
}

func (t *patriciaTrie) under(prefix []byte) int32 {
	cur := int32(0)
	for len(prefix) > 0 {
		first := prefix[0]
		edges := t.nodes[cur].edges
		found := false
		for i := range edges {
			if edges[i].first == first {
				e := edges[i]
				lbl := t.labels[e.off : e.off+uint32(e.len)]
				if hasPrefixBytes(lbl, prefix) {
					return t.nodes[e.child].total
				}
				if hasPrefixBytes(prefix, lbl) {
					prefix = prefix[len(lbl):]
					cur = e.child
					found = true
					break
				}
				return 0
			}
		}
		if !found {
			return 0
		}
	}
	return t.nodes[cur].total
}

func main() {
	t := newPatriciaTrie()
	var buf [64]byte
	for i := 0; i < 40000; i++ {
		t.insert(writeWord(buf[:0], i))
	}

	hits := 0
	for i := 0; i < 80000; i++ {
		if t.find(writeWord(buf[:0], i)) > 0 {
			hits++
		}
	}

	prefixes := []string{"ka", "karo", "shi", "preter", "zzz", "o", "s", "anan"}
	var out strings.Builder
	fmt.Fprintf(&out, "%d", hits)
	for _, p := range prefixes {
		fmt.Fprintf(&out, " %d", t.under([]byte(p)))
	}
	fmt.Println(out.String())
}
