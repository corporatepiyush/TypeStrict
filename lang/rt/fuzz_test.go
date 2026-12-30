package rt

import "testing"

// countingTree reads nested lists of a-runs and counts them.
func countingTree() Grammar[int] {
	// kinds: 0 a, 1 open, 2 close, 3 comma, 4 space; one state per first character
	lexer := NewLexer([]rune{0, ' ', ' ' + 1, '(', ')', '*', ',', '-', 'a', 'b'},
		[]int32{-1, 5, -1, 2, 3, -1, 4, -1, 1, -1, -1, -1, -1, -1, -1, -1, -1, -1, 1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, 5, -1, -1, -1, -1, -1, -1, -1, -1},
		[]int16{-1, 0, 1, 2, 3, 4}, []string{"a", "open", "close", "comma", "space"}, []bool{false, false, false, false, true})
	tree := Recursive(func(tree Grammar[int]) Grammar[int] {
		leaf := lexer.Token("a").Map(func(l Lexeme) int { return 1 })
		group := Enclosed(lexer.Token("open"), SepBy(tree, lexer.Token("comma")), lexer.Token("close")).Map(func(l List[int]) int {
			total := 0
			for _, n := range l.Items {
				total += n
			}
			return total
		})
		return Choice(leaf, group)
	})
	return tree
}

// A lexer and a recursive grammar on any text: an answer, never a panic.
//
//	go test ./rt -run xxx -fuzz FuzzParse -fuzztime 60s
func FuzzParse(f *testing.F) {
	tree := countingTree()
	for _, s := range []string{"a", "(a,a)", "( a , (a) )", "((((", "a a", ")", "", "é", "\xff"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, text string) {
		got := tree.Parse(text)
		leaves := 0 // the rule is `a+`: each run of a's is one leaf
		for i := range len(text) {
			if text[i] == 'a' && (i == 0 || text[i-1] != 'a') {
				leaves++
			}
		}
		if !got.IsErr && got.Value != leaves {
			t.Fatalf("%q: counted %d of %d", text, got.Value, leaves)
		}
	})
}
