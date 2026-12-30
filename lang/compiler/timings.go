// `LANG_TIMINGS=1` says on stderr how long each part of a compilation took.
package main

import (
	"fmt"
	"os"
	"time"
)

var timing = os.Getenv("LANG_TIMINGS") != ""

// phase starts a part of the work; what it returns ends it.
func phase(name string) func() {
	if !timing {
		return func() {}
	}
	start := time.Now()
	return func() {
		fmt.Fprintf(os.Stderr, "timing %s %.1f\n", name, float64(time.Since(start).Microseconds())/1000)
	}
}
