// Where a failure came from, in the program's own names and lines. The compiler puts before
// each function of the program a line directive naming a file `@/<line>/<source file>`; the
// line is in the name because Go counts on from it through what it wrote.
package rt

import (
	"runtime"
	"strings"
)

// traceDepth is how many of the program's functions are named: enough to find the way.
const traceDepth = 8

// trace names the program's functions on the way to here, innermost first, one to a line;
// "" when none is on the stack. It is called while a panic unwinds, which keeps its frames.
func trace() string {
	pcs := make([]uintptr, 256)
	frames := runtime.CallersFrames(pcs[:runtime.Callers(2, pcs)])
	var out strings.Builder
	last, named := "", 0
	for {
		frame, more := frames.Next()
		marked, ok := strings.CutPrefix(frame.File, "@/")
		if !ok {
			if idx := strings.LastIndex(frame.File, "/@/"); idx >= 0 {
				marked, ok = frame.File[idx+3:], true
			}
		}
		if ok {
			line, file, _ := strings.Cut(marked, "/")
			at := called(frame.Function) + " (" + file + ":" + line + ")"
			if at != last && named < traceDepth {
				word := "\n    from "
				if named == 0 {
					word = "\n    in "
				}
				out.WriteString(word + at)
				last, named = at, named+1
			}
		}
		if !more {
			return out.String()
		}
	}
}

// called is the program's name for a function Go knows by its own: without the package, the
// closures within it, its type arguments, the module's prefix or the copy made for a type.
func called(function string) string {
	name := strings.TrimPrefix(function, "main.")
	name, _, _ = strings.Cut(name, "[")
	name, _, _ = strings.Cut(name, ".")
	if rest, ok := strings.CutPrefix(name, "loop__"); ok { // functions that call each other, as one loop
		return strings.ReplaceAll(rest, "__", " or ")
	}
	if module, rest, ok := strings.Cut(name, "__"); ok && len(module) > 1 && module[0] == 'm' && strings.Trim(module[1:], "0123456789") == "" {
		name = rest
	}
	name, _, _ = strings.Cut(name, "__")
	return name
}
