package main

import "fmt"

const (
	mixMul = 131
	mixMod = 1000000007
)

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

type Interner struct {
	ids   map[string]int32
	names []string
}

func newInterner() Interner {
	return Interner{
		ids: make(map[string]int32),
	}
}

func (t *Interner) InternBytes(b []byte) int32 {
	if id, ok := t.ids[string(b)]; ok {
		return id
	}
	s := string(b)
	id := int32(len(t.names))
	t.ids[s] = id
	t.names = append(t.names, s)
	return id
}

func main() {
	table := newInterner()
	var buf [32]byte
	var hash int64
	for i := int64(0); i < 200000; i++ {
		w := spellWord(&buf, (i*i)%20011)
		id := table.InternBytes(w)
		hash = mix(hash, int64(id))
	}
	var back int64
	for _, s := range table.names {
		back = mix(back, int64(len(s)))
	}
	fmt.Printf("%d %d %d %s\n", len(table.names), hash, back, table.names[100])
}
