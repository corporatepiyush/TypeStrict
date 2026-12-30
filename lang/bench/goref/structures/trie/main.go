package main

import (
	"fmt"
	"os"
)

const width = 26

var syllables = [16]string{
	"ka", "ro", "mi", "ta", "nu", "shi", "lo", "ve",
	"da", "zu", "pre", "an", "ter", "ing", "o", "s",
}

func appendSpell(dst []byte, n int) []byte {
	if n < 16 {
		return append(dst, syllables[n&15]...)
	}
	dst = appendSpell(dst, (n>>4)-1)
	return append(dst, syllables[n&15]...)
}

type trieNode struct {
	kids [width]int32
	ends int32
}

type trie struct {
	nodes []trieNode
}

func newTrie() trie {
	nodes := make([]trieNode, 1, 131072)
	return trie{nodes: nodes}
}

func (t *trie) insert(w []byte) {
	node := int32(0)
	for _, b := range w {
		c := b - 'a'
		child := t.nodes[node].kids[c]
		if child == 0 {
			child = int32(len(t.nodes))
			t.nodes[node].kids[c] = child
			t.nodes = append(t.nodes, trieNode{})
		}
		node = child
	}
	t.nodes[node].ends++
}

func (t *trie) walk(w []byte) int32 {
	node := int32(0)
	nodes := t.nodes
	for _, b := range w {
		child := nodes[node].kids[b-'a']
		if child == 0 {
			return -1
		}
		node = child
	}
	return node
}

func (t *trie) below(node int32) int {
	n := &t.nodes[node]
	sum := int(n.ends)
	for _, child := range n.kids {
		if child != 0 {
			sum += t.below(child)
		}
	}
	return sum
}

func (t *trie) count(prefix string) int {
	node := t.walk([]byte(prefix))
	if node < 0 {
		return 0
	}
	return t.below(node)
}

func (t *trie) found(w []byte) bool {
	node := t.walk(w)
	return node >= 0 && t.nodes[node].ends > 0
}

func main() {
	t := newTrie()
	var buf [32]byte

	for i := 0; i < 40000; i++ {
		w := appendSpell(buf[:0], (i*7919)%60013)
		t.insert(w)
	}

	hits := 0
	for i := 0; i < 80000; i++ {
		w := appendSpell(buf[:0], (i*7919)%60013)
		if t.found(w) {
			hits++
		}
	}

	prefixes := [...]string{"ka", "karo", "shi", "preter", "zzz", "o", "s", "anan"}
	out := make([]byte, 0, 128)
	out = fmt.Appendf(out, "%d", hits)
	for _, p := range prefixes {
		out = fmt.Appendf(out, " %d", t.count(p))
	}
	out = append(out, '\n')
	_, _ = os.Stdout.Write(out)
}
