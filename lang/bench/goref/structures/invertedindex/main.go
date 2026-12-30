package main

import "fmt"

const (
	lcgMul  = 1103515245
	lcgAdd  = 12345
	lcgMask = 2147483647
	mixMul  = 131
	mixMod  = 1000000007
)

func nextSeed(s int64) int64 {
	return (s*lcgMul + lcgAdd) & lcgMask
}

func pick(s, r int64) int64 {
	return (s >> 8) % r
}

func mix(h, v int64) int64 {
	return (h*mixMul + v) % mixMod
}

var syllables = [16]string{
	"ka", "ro", "mi", "ta", "nu", "shi", "lo", "ve",
	"da", "zu", "pre", "an", "ter", "ing", "o", "s",
}

func spellWord(buf *[32]byte, i int64) []byte {
	n := (i * 7919) % 60013
	var parts [8]int
	k := 0
	for n >= 16 {
		parts[k] = int(n & 15)
		k++
		n = (n >> 4) - 1
	}
	parts[k] = int(n & 15)
	pos := 0
	for j := k; j >= 0; j-- {
		pos += copy(buf[pos:], syllables[parts[j]])
	}
	return buf[:pos]
}

func intersect(a, b, out []int32) []int32 {
	out = out[:0]
	i, j := 0, 0
	na, nb := len(a), len(b)
	for i < na && j < nb {
		x, y := a[i], b[j]
		if x < y {
			i++
		} else if y < x {
			j++
		} else {
			out = append(out, x)
			i++
			j++
		}
	}
	return out
}

func main() {
	terms := make(map[string]int32)
	var postings [][]int32
	var buf [32]byte
	var seed int64 = 13

	for doc := int32(0); doc < 3000; doc++ {
		for l := 0; l < 40; l++ {
			s1 := nextSeed(seed)
			s2 := nextSeed(s1)
			n := (pick(s1, 2000) * pick(s2, 100)) >> 5
			seed = s2
			w := spellWord(&buf, n)
			if id, ok := terms[string(w)]; ok {
				docs := postings[id]
				if docs[len(docs)-1] != doc {
					postings[id] = append(docs, doc)
				}
			} else {
				id = int32(len(postings))
				terms[string(w)] = id
				postings = append(postings, []int32{doc})
			}
		}
	}

	totalPostings := 0
	for _, docs := range postings {
		totalPostings += len(docs)
	}

	var buf2 [32]byte
	var out []int32
	var hash int64
	for q := int64(0); q < 3000; q++ {
		w1 := spellWord(&buf, q%300)
		w2 := spellWord(&buf2, (q*7)%900)
		var a, b []int32
		if id1, ok := terms[string(w1)]; ok {
			a = postings[id1]
		}
		if id2, ok := terms[string(w2)]; ok {
			b = postings[id2]
		}
		out = intersect(a, b, out)
		var fh int64
		for _, d := range out {
			fh = mix(fh, int64(d))
		}
		hash = mix(mix(hash, int64(len(out))), fh)
	}

	fmt.Printf("%d %d %d\n", len(terms), totalPostings, hash)
}
