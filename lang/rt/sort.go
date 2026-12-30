// Ordering many integers. A radix sort passes over them a fixed number of times instead of
// comparing them, and is about three times faster than comparison sorting on a few thousand
// or more in no particular order. On data already nearly in order, forwards or backwards,
// comparison sorting is nearly linear and far faster, so that is looked for first.
package rt

import "slices"

const radixFrom = 4096 // measured: below this, comparing is as fast

// sortInts radix-sorts long integer slices, comparing only short or nearly sorted ones.
func sortInts(v []Int) {
	n := len(v)
	if n < radixFrom {
		slices.Sort(v)
		return
	}
	falls := 0
	for i := 1; i < n; i++ {
		if v[i] < v[i-1] {
			falls++
		}
	}
	if falls < n/64 || falls > n-n/64 {
		slices.Sort(v)
		return
	}
	// one byte at a time, least significant first, with the sign bit turned over so that the
	// negative ones come first
	key := func(x Int) uint64 { return uint64(x) ^ 1<<63 }
	var count [8][256]int
	for _, x := range v {
		k := key(x)
		for d := range 8 {
			count[d][byte(k>>(8*d))]++
		}
	}
	spare := intScratch.get(n) // written whole before it is read
	defer intScratch.put(spare)
	from, to := v, spare
	for d := range 8 {
		at := &count[d]
		if at[byte(key(from[0])>>(8*d))] == n {
			continue // all agree on this byte: nothing to move
		}
		next := 0
		for i, many := range at {
			at[i], next = next, next+many
		}
		for _, x := range from {
			b := byte(key(x) >> (8 * d))
			to[at[b]] = x
			at[b]++
		}
		from, to = to, from
	}
	if &from[0] != &v[0] {
		copy(v, from)
	}
}
