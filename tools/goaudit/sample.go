// Judging the checks: findings drawn at random, each with the code around it, so that how often
// one is right is counted and not guessed.
package main

import (
	"bytes"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
)

// drawn audits, then prints n of the findings chosen by the seed, with the lines around each.
func drawn(units []*unit, names []string, workers int, only string, n int, seed uint64, out io.Writer) map[string]int {
	var all bytes.Buffer
	counts := audit(units, names, workers, only, &all)
	// a finding says its program's name and a line: the files are found again by those
	files := map[string]string{}
	for i, u := range units {
		for _, f := range u.files {
			path := u.fset.PositionFor(f.Pos(), false).Filename
			name := names[i]
			if len(u.files) > 1 {
				name += "/" + path[strings.LastIndexByte(path, '/')+1:]
			}
			files[name] = path
		}
	}
	found := strings.Split(strings.TrimRight(all.String(), "\n"), "\n")
	if all.Len() == 0 {
		found = nil
	}
	fmt.Fprintf(out, "%d of %d findings, drawn with seed %d\n", min(n, len(found)), len(found), seed)
	for at, i := range rand.New(rand.NewPCG(seed, 1)).Perm(len(found))[:min(n, len(found))] {
		fmt.Fprintf(out, "\n#%d %s\n", at+1, found[i])
		name, rest, _ := strings.Cut(found[i], ":")
		number, _, _ := strings.Cut(rest, ":")
		line, err := strconv.Atoi(number)
		source, read := os.ReadFile(files[name])
		if err != nil || read != nil {
			continue // the finding stands without its code
		}
		lines := strings.Split(string(source), "\n")
		for l := max(0, line-4); l < min(len(lines), line+2); l++ {
			mark := " "
			if l == line-1 {
				mark = ">"
			}
			fmt.Fprintf(out, "%s %.130s\n", mark, lines[l])
		}
	}
	return counts
}
