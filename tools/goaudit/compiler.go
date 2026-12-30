// What source cannot show, the Go compiler knows and will say: what it put on the heap and why,
// which bounds checks it could not remove, and what it could not inline. It is asked unless
// `-compiler=false`, so no check guesses what can be had exactly: a guess it answers is dropped,
// and what it confirms carries its reason.
package main

import (
	"fmt"
	"go/ast"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

var canonPathCache sync.Map

// canonicalPath resolves symlinks (e.g. macOS /var -> /private/var) and cleans the path so
// compiler `-gcflags=-m` filenames match AST FileSet filenames reliably (`G6`).
func canonicalPath(path string) string {
	if path == "" {
		return ""
	}
	if v, ok := canonPathCache.Load(path); ok {
		return v.(string)
	}
	clean := filepath.Clean(path)
	if abs, err := filepath.Abs(clean); err == nil {
		clean = abs
	}
	if resolved, err := filepath.EvalSymlinks(clean); err == nil {
		clean = resolved
	}
	canonPathCache.Store(path, clean)
	return clean
}

// said is what the compiler reported at one line of one file.
type said struct {
	heap, bounds bool
	moved        string // the variables declared here that went to the heap, each between spaces
	why          string // how what escaped got to the heap, as the compiler traced it
	noInline     string // why the function declared here cannot be inlined
	sites        string // each thing allocated on the line: `column expression`, one to a line
}

type place struct {
	file string
	line int
}

// under -L a place moved by `//line` is followed by the real one in brackets, which is taken
var report = regexp.MustCompile(`^(?:[^\[\]]*\[)?([^\[\]]*\.go):(\d+):(\d+)\]?: (.*)$`)

// compilerFacts builds the targets in dir and keeps what the compiler says of their lines. The
// code is compiled, not run. A target that does not build gives nil: nothing was said, which is
// not the same as nothing to say.
func compilerFacts(dir string, targets []string) map[place]said {
	// absolute, so that the compiler's relative paths join to the ones the parser was given
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	cmd := exec.Command("go", append([]string{"build", "-o", os.DevNull, "-gcflags=-m=2 -L -d=ssa/check_bce/debug=1"}, targets...)...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Fprintf(os.Stderr, "goaudit: the compiler could not be asked about %s\n", strings.Join(targets, " "))
		return nil
	}
	facts := map[place]said{}
	for line := range strings.Lines(string(out)) {
		m := report.FindStringSubmatch(strings.TrimSpace(line))
		if m == nil {
			continue
		}
		file := m[1]
		if !filepath.IsAbs(file) {
			file = filepath.Join(dir, file)
		}
		file = canonicalPath(file)
		n, _ := strconv.Atoi(m[2])
		at := place{file, n}
		f := facts[at]
		f.heap = f.heap || strings.Contains(m[4], "escapes to heap") || strings.Contains(m[4], "moved to heap")
		// the summary line names what is allocated; the header of its trace ends in a colon
		if what, ok := strings.CutSuffix(m[4], " escapes to heap"); ok {
			if entry := m[3] + " " + what + "\n"; !strings.Contains("\n"+f.sites, "\n"+entry) {
				f.sites += entry
			}
		}
		if name, ok := strings.CutPrefix(m[4], "moved to heap: "); ok {
			f.sites += m[3] + " " + name + "\n"
		}
		// a step of the trace ends in why it was taken: `from x (interface-converted) at file:1:2`
		if step, ok := strings.CutPrefix(strings.TrimSpace(m[4]), "from "); ok {
			if end := strings.LastIndex(step, ") at "); end >= 0 {
				if why := step[strings.LastIndex(step[:end], "(")+1 : end]; why != "spill" && !strings.Contains(f.why, why) && strings.Count(f.why, ",") < 2 {
					f.why = strings.TrimPrefix(f.why+", "+why, ", ")
				}
			}
		}
		if name, ok := strings.CutPrefix(m[4], "cannot inline "); ok {
			_, f.noInline, _ = strings.Cut(name, ": ")
		}
		f.bounds = f.bounds || strings.HasPrefix(m[4], "Found Is") // IsInBounds, IsSliceInBounds
		if name, ok := strings.CutPrefix(m[4], "moved to heap: "); ok {
			f.moved += " " + name + " "
		}
		if f != (said{}) {
			facts[at] = f
		}
	}
	return facts
}

// at is what the compiler said of the line a node starts on.
func (u *unit) at(n ast.Node) said {
	p := u.fset.PositionFor(n.Pos(), false)
	return u.facts[place{canonicalPath(p.Filename), p.Line}]
}

// told reports that the compiler was asked about this code and can be believed where it says
// nothing: generic code it may not compile as written, so of that it says too little.
func (u *unit) told(n ast.Node) bool {
	if u.facts == nil {
		return false
	}
	for p := n; p != nil; p = u.parent[p] {
		if d, ok := p.(*ast.FuncDecl); ok {
			fn, ok := u.info.Defs[d.Name].(*types.Func)
			if !ok {
				return false
			}
			signature := fn.Signature()
			return signature.TypeParams().Len() == 0 && signature.RecvTypeParams().Len() == 0
		}
	}
	return false
}

// keptOn reports that a variable stayed on the stack, as far as the compiler was asked.
func (u *unit) keptOn(v types.Object, at ast.Node) bool {
	if !u.told(at) {
		return false
	}
	p := u.fset.PositionFor(v.Pos(), false)
	return !strings.Contains(u.facts[place{canonicalPath(p.Filename), p.Line}].moved, " "+v.Name()+" ")
}

// eliminated reports that the compiler has not said this line kept a bounds check.
func (u *unit) eliminated(n ast.Node) bool { return u.told(n) && !u.at(n).bounds }

// heapGuesses are the checks that claim an allocation from the shape of the source. For a
// literal, a closure and a boxing the compiler's silence is certain: nothing is allocated. A
// `make` of a size not known, or a growing `append`, may allocate with nothing said, so those
// checks are not among these.
var heapGuesses = map[string]bool{
	"pointer-literal-in-loop": true, "slice-literal-in-loop": true, "closure-in-loop": true,
	"box-in-loop": true, "explicit-boxing": true, "captured-and-changed": true,
}

// answered says what the compiler adds to a finding, and whether it shows the finding wrong.
func (u *unit) answered(id string, n ast.Node) (note string, wrong bool) {
	if !u.told(n) {
		return "", false
	}
	switch f := u.at(n); {
	case id == "hot-function-too-big":
		return f.noInline, f.noInline == ""
	case id == "captured-and-changed":
		return "", false // asked of the variables themselves, where they are declared
	case heapGuesses[id]:
		return f.why, !f.heap
	case id == "heap-allocation-in-loop" || id == "allocation-in-hot-function":
		return f.why, false
	}
	return "", false
}

func init() {
	on("compiler", "heap-allocation-in-loop", "the compiler puts this on the heap, and it runs once a turn", func(u *unit, n ast.Node) bool {
		switch x := n.(type) {
		case *ast.CompositeLit, *ast.FuncLit:
		case *ast.CallExpr:
			if !u.named(x, "make", "new") {
				return false
			}
		case *ast.UnaryExpr:
			if _, lit := x.X.(*ast.CompositeLit); !lit {
				return false
			}
		default:
			return false
		}
		return u.inLoop(n) && u.at(n).heap && !u.cold(n)
	})
	on("compiler", "bounds-check-in-loop", "the compiler could not remove this bounds check from a loop", func(u *unit, n ast.Node) bool {
		switch n.(type) {
		case *ast.IndexExpr, *ast.SliceExpr:
		default:
			return false
		}
		return u.inLoop(n) && u.at(n).bounds
	})
}
