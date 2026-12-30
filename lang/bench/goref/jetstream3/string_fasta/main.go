package main

import "fmt"

const alu = "GGCCGGGCGCGGTGGCTCACGCCTGTAATCCCAGCACTTTGG" +
	"GAGGCCGAGGCGGGCGGATCACCTGAGGTCAGGAGTTCGAGA" +
	"CCAGCCTGGCCAACATGGTGAAACCCCGTCTCTACTAAAAAT" +
	"ACAAAAATTAGCCGGGCGTGGTGGCGCGCGCCTGTAATCCCA" +
	"GCTACTCGGGAGGCTGAGGCAGGAGAATCGCTTGAACCCGGG" +
	"AGGCGGAGGTTGCAGTGAGCCGAGATCGCGCCACTGCACTCC" +
	"AGCCTGGGCGACAGAGCGAGACTCCGTCTCAAAAA"

type entry struct {
	code byte
	prob float64
}

var iubRaw = []entry{
	{'a', 0.27}, {'c', 0.12}, {'g', 0.12}, {'t', 0.27},
	{'B', 0.02}, {'D', 0.02}, {'H', 0.02}, {'K', 0.02},
	{'M', 0.02}, {'N', 0.02}, {'R', 0.02}, {'S', 0.02},
	{'V', 0.02}, {'W', 0.02}, {'Y', 0.02},
}

var homoSapRaw = []entry{
	{'a', 0.3029549426680},
	{'c', 0.1979883004921},
	{'g', 0.1975473066391},
	{'t', 0.3015094502008},
}

func makeCumulative(entries []entry) []entry {
	out := make([]entry, len(entries))
	acc := 0.0
	for i, e := range entries {
		acc += e.prob
		out[i] = entry{code: e.code, prob: acc}
	}
	return out
}

func hashLine(line []byte, prev int64) int64 {
	n := len(line)
	var first, lastByte int64
	if n > 0 {
		first = int64(line[0])
		lastByte = int64(line[n-1])
	}
	return (prev*31 + first*7 + lastByte + int64(n)) % 1000000007
}

type state struct {
	last     int64
	totalLen int64
	checksum int64
}

func fastaRepeat(n int, seq []byte, st *state) {
	seqLen := len(seq)
	seqi := 0
	var buf [60]byte
	for n > 0 {
		lenOut := 60
		if n < 60 {
			lenOut = n
		}
		var line []byte
		if seqi+lenOut < seqLen {
			line = seq[seqi : seqi+lenOut]
			seqi += lenOut
		} else {
			tail := seq[seqi:seqLen]
			copy(buf[:], tail)
			rem := lenOut - len(tail)
			copy(buf[len(tail):], seq[:rem])
			seqi = rem
			line = buf[:lenOut]
		}
		st.totalLen += int64(len(line))
		st.checksum = hashLine(line, st.checksum)
		n -= lenOut
	}
}

func fastaRandom(n int, table []entry, st *state) {
	tLast := len(table) - 1
	last := st.last
	var buf [60]byte
	for n > 0 {
		lenOut := 60
		if n < 60 {
			lenOut = n
		}
		for i := 0; i < lenOut; i++ {
			last = (last*3877 + 29573) % 139968
			r := float64(last) / 139968.0
			ch := table[tLast].code
			for j := 0; j < tLast; j++ {
				if r < table[j].prob {
					ch = table[j].code
					break
				}
			}
			buf[i] = ch
		}
		line := buf[:lenOut]
		st.totalLen += int64(lenOut)
		st.checksum = hashLine(line, st.checksum)
		n -= lenOut
	}
	st.last = last
}

func main() {
	iub := makeCumulative(iubRaw)
	homoSap := makeCumulative(homoSapRaw)
	const count = 70
	st := state{last: 42}
	fastaRepeat(2*count*100000, []byte(alu), &st)
	fastaRandom(3*count*1000, iub, &st)
	fastaRandom(5*count*1000, homoSap, &st)
	fmt.Printf("%d %d %d\n", st.totalLen, st.last, st.checksum)
}
