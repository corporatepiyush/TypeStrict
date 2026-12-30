// Package positive hides its field, so callers must go through New, except for the zero value.
package positive

type Int struct{ n int } // invariant: n > 0

func New(n int) (Int, bool) {
	if n <= 0 {
		return Int{}, false
	}
	return Int{n}, true
}

func (p Int) Value() int { return p.n }
