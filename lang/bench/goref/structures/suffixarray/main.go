package main

import (
	"bytes"
	"fmt"
	"os"
)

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

func buildText(words int) []byte {
	out := make([]byte, 0, words*10)
	for i := 0; i < words; i++ {
		if i > 0 {
			out = append(out, ' ')
		}
		out = appendSpell(out, (i*7919)%60013)
	}
	return out
}

// buildSuffixArray builds the suffix array of text using O(n log n) prefix doubling
// with counting sort.
func buildSuffixArray(text []byte) []int32 {
	n := len(text)
	if n == 0 {
		return nil
	}

	sa := make([]int32, n)
	tmp := make([]int32, n)
	rank := make([]int32, n)
	nextRank := make([]int32, n)

	alpha := 256
	if n+1 > alpha {
		alpha = n + 1
	}
	cnt := make([]int32, alpha)

	// Initial counting sort by single byte.
	for i := 0; i < n; i++ {
		cnt[text[i]]++
	}
	for i := 1; i < 256; i++ {
		cnt[i] += cnt[i-1]
	}
	for i := n - 1; i >= 0; i-- {
		b := text[i]
		cnt[b]--
		sa[cnt[b]] = int32(i)
	}

	classes := int32(1)
	rank[sa[0]] = 1
	for i := 1; i < n; i++ {
		if text[sa[i]] != text[sa[i-1]] {
			classes++
		}
		rank[sa[i]] = classes
	}

	for k := 1; int(classes) < n && k < n; k <<= 1 {
		// Sort by second half rank[i+k]: positions >= n-k have sentinel rank 0 (smallest).
		p := 0
		for i := n - k; i < n; i++ {
			tmp[p] = int32(i)
			p++
		}
		k32 := int32(k)
		for i := 0; i < n; i++ {
			if pos := sa[i]; pos >= k32 {
				tmp[p] = pos - k32
				p++
			}
		}

		// Stable counting sort by first half rank[pos] (values in 1..classes).
		cSlice := cnt[:classes+1]
		clear(cSlice)
		for i := 0; i < n; i++ {
			cSlice[rank[tmp[i]]]++
		}
		for i := int32(1); i <= classes; i++ {
			cSlice[i] += cSlice[i-1]
		}
		for i := n - 1; i >= 0; i-- {
			pos := tmp[i]
			r := rank[pos]
			cSlice[r]--
			sa[cSlice[r]] = pos
		}

		// Rerank equivalence classes.
		newClasses := int32(1)
		nextRank[sa[0]] = 1
		n32 := int32(n)
		for i := 1; i < n; i++ {
			cur := sa[i]
			prev := sa[i-1]
			var r1, r2 int32
			if cur+k32 < n32 {
				r1 = rank[cur+k32]
			}
			if prev+k32 < n32 {
				r2 = rank[prev+k32]
			}
			if rank[cur] != rank[prev] || r1 != r2 {
				newClasses++
			}
			nextRank[cur] = newClasses
		}
		rank, nextRank = nextRank, rank
		classes = newClasses
	}

	return sa
}

func bound(text []byte, sa []int32, pattern []byte, above bool) int {
	lo, hi := 0, len(sa)
	n := len(text)
	plen := len(pattern)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		start := int(sa[mid])
		end := start + plen
		if end > n {
			end = n
		}
		c := bytes.Compare(text[start:end], pattern)
		if c < 0 || (above && c == 0) {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
}

func occurrences(text []byte, sa []int32, pattern string) int {
	p := []byte(pattern)
	return bound(text, sa, p, true) - bound(text, sa, p, false)
}

func mix(hash, value int64) int64 {
	return (hash*131 + value) % 1000000007
}

func main() {
	text := buildText(3000)
	sa := buildSuffixArray(text)

	var hash int64
	limit := 2000
	if len(sa) < limit {
		limit = len(sa)
	}
	for i := 0; i < limit; i++ {
		hash = mix(hash, int64(sa[i]))
	}

	patterns := [...]string{"ka", "karo", "shita", "preter", "zzzz", "o s", "ing "}
	out := make([]byte, 0, 128)
	out = fmt.Appendf(out, "%d %d", len(text), hash)
	for _, p := range patterns {
		out = fmt.Appendf(out, " %d", occurrences(text, sa, p))
	}
	out = append(out, '\n')
	_, _ = os.Stdout.Write(out)
}
