package rt

import "testing"

// Slice counts characters; its shortcut for one-byte text must agree with counting them.
func TestSlice(t *testing.T) {
	for _, s := range []string{"", "a", "abcdefghij", "héllo wörld", "abcdefgh€ij", "€", "abc€"} {
		runes := []rune(s)
		for from := Int(-1); from <= 13; from++ {
			for to := Int(-1); to <= 13; to++ {
				lo := min(max(from, 0), Int(len(runes)))
				hi := min(max(to, lo), Int(len(runes)))
				if got, want := Slice(s, from, to), string(runes[lo:hi]); got != want {
					t.Fatalf("Slice(%q, %d, %d) = %q, want %q", s, from, to, got, want)
				}
			}
		}
	}
}
