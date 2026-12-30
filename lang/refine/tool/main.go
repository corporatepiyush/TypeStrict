// Stage two of the compiler on its own, for testing its rewrites.
//
// Usage, from lang/:
//
//	go run ./refine/tool file.go    rewrite file.go in place; counts of each rewrite, as JSON,
//	                                go to standard error
//
// The file is Go as stage one writes it. Exit status: 0 done, 1 an error, 2 wrong usage.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime/debug"

	"lang/refine"
)

func main() {
	if os.Getenv("GOGC") == "" {
		debug.SetGCPercent(400)
	}
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: refine file.go")
		os.Exit(2)
	}
	src, err := os.ReadFile(os.Args[1])
	if err == nil {
		var out []byte
		var counts map[string]int
		if out, counts, err = refine.Source(refine.Prepare("."), src); err == nil {
			report, _ := json.Marshal(counts)
			fmt.Fprintln(os.Stderr, string(report))
			err = os.WriteFile(os.Args[1], out, 0o644)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "refine:", err)
		os.Exit(1)
	}
}
