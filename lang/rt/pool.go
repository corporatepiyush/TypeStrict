// Scratch arrays: ones that are dead before the call that made them returns, kept by size for
// the next call. Only for what no value of the program can reach, since the next user writes
// over it.
package rt

import (
	"math/bits"
	"sync"
)

// Below the smallest class allocating is cheaper than pooling (measured); above the largest,
// keeping an idle array costs more than making it again.
const (
	smallestClass = 6  // 64 elements
	largestClass  = 22 // 4 million elements
)

// scratch keeps arrays of one element type in classes of doubling size. The elements must
// hold no pointers, or an idle array would keep what they point at alive.
type scratch[T any] struct {
	classes [largestClass + 1]sync.Pool
	boxes   sync.Pool // the empty *[]T, so that putting an array back allocates nothing
}

// get gives n elements of any content, from the class that can hold them all.
func (p *scratch[T]) get(n int) []T {
	c := max(smallestClass, bits.Len(uint(max(n, 1)-1)))
	if c > largestClass {
		return make([]T, n)
	}
	if box, _ := p.classes[c].Get().(*[]T); box != nil {
		s := (*box)[:n]
		*box = nil
		p.boxes.Put(box)
		return s
	}
	return make([]T, n, 1<<c)
}

// put files an array under the largest class its capacity can serve, so get needs no check.
// The caller must hold the only reference.
func (p *scratch[T]) put(s []T) {
	c := bits.Len(uint(cap(s))) - 1
	if c < smallestClass || c > largestClass {
		return
	}
	box, _ := p.boxes.Get().(*[]T)
	if box == nil {
		box = new([]T)
	}
	*box = s[:cap(s)]
	p.classes[c].Put(box)
}

var (
	intScratch   scratch[Int]     // sorting's second array
	tokenScratch scratch[scanned] // a text's tokens while it is parsed
)
