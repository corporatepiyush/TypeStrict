package main

import (
	"cmp"
	"fmt"
	"slices"
)

var syllables = [10]string{"ka", "ro", "mi", "ta", "nu", "shi", "lo", "ve", "da", "zu"}

type entry struct {
	word  string
	count int
}

func main() {
	index := make(map[string]int, 1024)
	entries := make([]entry, 0, 1024)
	var buf [12]byte

	for i := 0; i < 400000; i++ {
		k := (i * 7919) % 3001
		n := copy(buf[:], syllables[k%10])
		n += copy(buf[n:], syllables[(k/10)%10])
		n += copy(buf[n:], syllables[(k/100)%10])
		if idx, ok := index[string(buf[:n])]; ok {
			entries[idx].count++
		} else {
			w := string(buf[:n])
			index[w] = len(entries)
			entries = append(entries, entry{word: w, count: 1})
		}
	}

	slices.SortFunc(entries, func(a, b entry) int {
		return cmp.Compare(a.word, b.word)
	})

	var best entry
	for i := range entries {
		if best.count < entries[i].count {
			best = entries[i]
		}
	}

	fmt.Printf("%d %s %d %s %s %s %s %s\n",
		len(entries), best.word, best.count,
		entries[0].word, entries[1].word, entries[2].word, entries[3].word, entries[4].word,
	)
}
