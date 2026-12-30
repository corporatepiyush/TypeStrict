package rt

import (
	"math/rand/v2"
	"strings"
	"testing"
)

func shuffled(n int) []Int {
	r := rand.New(rand.NewPCG(1, 2))
	v := make([]Int, n)
	for i := range v {
		v[i] = Int(r.Int64())
	}
	return v
}

func BenchmarkSortedOnePiece(b *testing.B) {
	l := ListOf(shuffled(20000)...)
	b.ReportAllocs()
	for b.Loop() {
		SortedNumbers(l)
	}
}

func BenchmarkSortedPieces(b *testing.B) {
	l := ListOf(shuffled(200000)...)
	b.ReportAllocs()
	for b.Loop() {
		SortedNumbers(l)
	}
}

func BenchmarkGrammarParse(b *testing.B) {
	tree := countingTree()
	text := "(" + strings.Repeat("(a,a,a),", 500) + "a)"
	b.ReportAllocs()
	for b.Loop() {
		if tree.Parse(text).IsErr {
			b.Fatal("did not parse")
		}
	}
}
