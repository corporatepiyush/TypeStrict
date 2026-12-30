package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

const alu = "GGCCGGGCGCGGTGGCTCACGCCTGTAATCCCAGCACTTTGGGAGGCCGAGGCGGGCGGA" +
	"TCACCTGAGGTCAGGAGTTCGAGACCAGCCTGGCCAACATGGTGAAACCCCGTCTCTACT" +
	"AAAAATACAAAAATTAGCCGGGCGTGGTGGCGCGCGCCTGTAATCCCAGCTACTCGGGAG" +
	"GCTGAGGCAGGAGAATCGCTTGAACCCGGGAGGCGGAGGTTGCAGTGAGCCGAGATCGCG" +
	"CCACTGCACTCCAGCCTGGGCGACAGAGCGAGACTCCGTCTCAAAAA"

type freq struct {
	ch  byte
	cum float64
}

var iubTbl = [...]freq{
	{'a', 0.27},
	{'c', 0.39},
	{'g', 0.51},
	{'t', 0.78},
	{'B', 0.80},
	{'D', 0.82},
	{'H', 0.84},
	{'K', 0.86},
	{'M', 0.88},
	{'N', 0.90},
	{'R', 0.92},
	{'S', 0.94},
	{'V', 0.96},
	{'W', 0.98},
	{'Y', 1.00},
}

var homoTbl = [...]freq{
	{'a', 0.3029549426680},
	{'c', 0.5009432431601},
	{'g', 0.6984905497992},
	{'t', 1.0000000000000},
}

func appendFastaRepeat(out []byte, rem int) []byte {
	pos := 0
	n := len(alu)
	for rem > 0 {
		k := 60
		if rem < k {
			k = rem
		}
		for i := 0; i < k; i++ {
			out = append(out, alu[pos])
			pos++
			if pos == n {
				pos = 0
			}
		}
		out = append(out, '\n')
		rem -= k
	}
	return out
}

func appendFastaRandom(out []byte, tbl []freq, rem int, seed int) ([]byte, int) {
	lastIdx := len(tbl) - 1
	for rem > 0 {
		k := 60
		if rem < k {
			k = rem
		}
		for i := 0; i < k; i++ {
			seed = (seed*3877 + 29573) % 139968
			r := float64(seed) / 139968.0
			ch := tbl[lastIdx].ch
			for j := 0; j < lastIdx; j++ {
				if r < tbl[j].cum {
					ch = tbl[j].ch
					break
				}
			}
			out = append(out, ch)
		}
		out = append(out, '\n')
		rem -= k
	}
	return out, seed
}

func buildDnaInput() []byte {
	one := make([]byte, 0, 102000)
	one = append(one, ">ONE Homo sapiens alu\n"...)
	one = appendFastaRepeat(one, 20000)
	one = append(one, ">TWO IUB ambiguity codes\n"...)
	seed := 42
	one, seed = appendFastaRandom(one, iubTbl[:], 30000, seed)
	one = append(one, ">THREE Homo sapiens frequency\n"...)
	one, _ = appendFastaRandom(one, homoTbl[:], 50000, seed)

	raw := make([]byte, len(one)*3)
	copy(raw, one)
	copy(raw[len(one):], one)
	copy(raw[2*len(one):], one)
	return raw
}

func stripFasta(raw []byte) []byte {
	out := make([]byte, 0, len(raw))
	n := len(raw)
	from := 0
	for i := 0; i < n; i++ {
		c := raw[i]
		if c == '>' {
			out = append(out, raw[from:i]...)
			for i < n && raw[i] != '\n' {
				i++
			}
			from = i + 1
		} else if c == '\n' {
			out = append(out, raw[from:i]...)
			from = i + 1
		}
	}
	if from < n {
		out = append(out, raw[from:n]...)
	}
	return out
}

func toLowerASCII(src []byte) []byte {
	dst := make([]byte, len(src))
	for i, c := range src {
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		dst[i] = c
	}
	return dst
}

type patItem struct {
	label string
	re    *regexp.Regexp
}

var patterns = [...]patItem{
	{"agggtaaa|tttaccct", regexp.MustCompile("agggtaaa|tttaccct")},
	{"[cgt]gggtaaa|tttaccc[acg]", regexp.MustCompile("[cgt]gggtaaa|tttaccc[acg]")},
	{"a[act]ggtaaa|tttacc[agt]t", regexp.MustCompile("a[act]ggtaaa|tttacc[agt]t")},
	{"ag[act]gtaaa|tttac[agt]ct", regexp.MustCompile("ag[act]gtaaa|tttac[agt]ct")},
	{"agg[act]taaa|ttta[agt]cct", regexp.MustCompile("agg[act]taaa|ttta[agt]cct")},
	{"aggg[acg]aaa|ttt[cgt]ccct", regexp.MustCompile("aggg[acg]aaa|ttt[cgt]ccct")},
	{"agggt[cgt]aa|tt[acg]accct", regexp.MustCompile("agggt[cgt]aa|tt[acg]accct")},
	{"agggta[cgt]a|t[acg]taccct", regexp.MustCompile("agggta[cgt]a|t[acg]taccct")},
	{"agggtaa[cgt]|[acg]ttaccct", regexp.MustCompile("agggtaa[cgt]|[acg]ttaccct")},
}

func countPattern(re *regexp.Regexp, data []byte) int {
	count := 0
	rem := data
	for {
		loc := re.FindIndex(rem)
		if loc == nil {
			return count
		}
		count++
		rem = rem[loc[1]:]
	}
}

var iubExpand = [256]string{
	'B': "(c|g|t)",
	'D': "(a|g|t)",
	'H': "(a|c|t)",
	'K': "(g|t)",
	'M': "(a|c)",
	'N': "(a|c|g|t)",
	'R': "(a|g)",
	'S': "(c|t)",
	'V': "(a|c|g)",
	'W': "(a|t)",
	'Y': "(c|t)",
}

func expandIub(clean []byte) []byte {
	out := make([]byte, 0, len(clean)+len(clean)/2)
	from := 0
	for i, c := range clean {
		if rep := iubExpand[c]; rep != "" {
			out = append(out, clean[from:i]...)
			out = append(out, rep...)
			from = i + 1
		}
	}
	if from < len(clean) {
		out = append(out, clean[from:]...)
	}
	return out
}

func checksum(b []byte) int64 {
	var h int64 = 17
	for _, c := range b {
		h = (h*31 + int64(c)) & 2147483647
	}
	return h
}

func runOnce(raw []byte) string {
	ilen := len(raw)
	clean := stripFasta(raw)
	clen := len(clean)
	lower := toLowerASCII(clean)

	var sb strings.Builder
	sb.Grow(512)
	for i := range patterns {
		cnt := countPattern(patterns[i].re, lower)
		sb.WriteString(patterns[i].label)
		sb.WriteByte(' ')
		sb.WriteString(strconv.Itoa(cnt))
		sb.WriteByte('\n')
	}
	expanded := expandIub(clean)
	elen := len(expanded)
	hash := checksum(expanded)
	fmt.Fprintf(&sb, "ilen=%d clen=%d elen=%d hash=%d", ilen, clen, elen, hash)
	return sb.String()
}

func main() {
	raw := buildDnaInput()
	var last string
	for n := 0; n < 3; n++ {
		last = runOnce(raw)
	}
	fmt.Println(last)
}
