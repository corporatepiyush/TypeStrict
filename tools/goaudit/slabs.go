// Small allocations that could be one. Which allocations there are is the compiler's escape
// analysis; how often each happens is an allocation profile's; the tree says which are made by
// one loop or one block, and so could be made at once.
package main

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"io"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// smallObject is what is worth sharing a block: past this an allocation costs more to fill
// than to make.
const smallObject = 512

// site is one thing the compiler puts on the heap.
type site struct {
	node    ast.Node
	what    string // as the compiler wrote it
	kind    string // literal, pointer, make, new, closure or boxed
	bytes   int64  // of each, 0 when not known before it runs
	file    string
	line    int
	fn      string
	objects int64 // made in the profiled run
	told    place // where a profile says it is, which `//line` may have moved
}

// profileLine is a line of `go tool pprof -top -lines`: the flat count first, the place last.
var profileLine = regexp.MustCompile(`^\s*([\d.]+)([kMG]?)\s+\S+%\s+\S+%\s+\S+\s+\S+%\s+.*\s(\S+):(\d+)(?:\s+\(inline\))?$`)

// allocated reads how many objects each line made in a profiled run; nil with no profile.
func allocated(profile string) (map[place]int64, error) {
	if profile == "" {
		return nil, nil
	}
	out, err := exec.Command("go", "tool", "pprof", "-top", "-lines", "-nodecount=1000000", "-nodefraction=0", "-sample_index=alloc_objects", profile).Output()
	if err != nil {
		return nil, fmt.Errorf("go tool pprof %s: %w", profile, err)
	}
	often := map[place]int64{}
	for line := range strings.Lines(string(out)) {
		m := profileLine.FindStringSubmatch(strings.TrimRight(line, "\n"))
		if m == nil {
			continue
		}
		count, _ := strconv.ParseFloat(m[1], 64)
		count *= map[string]float64{"": 1, "k": 1e3, "M": 1e6, "G": 1e9}[m[2]]
		at, _ := strconv.Atoi(m[4])
		often[place{m[3], at}] += int64(count)
	}
	return often, nil
}

// allocations are the nodes of a unit that can put something on the heap, by the line each
// opens on.
func (u *unit) allocations() map[place][]ast.Node {
	out := map[place][]ast.Node{}
	for _, f := range u.files {
		ast.Inspect(f, func(n ast.Node) bool {
			if _, ok := n.(ast.Expr); ok {
				p := u.fset.PositionFor(n.Pos(), false)
				out[place{p.Filename, p.Line}] = append(out[place{p.Filename, p.Line}], n)
			}
			return true
		})
	}
	return out
}

// shape says what an allocation is and how large each one is.
func (u *unit) shape(n ast.Node) (kind string, bytes int64) {
	of := func(e ast.Expr) types.Type { return u.typeOf(e) }
	switch x := n.(type) {
	case *ast.FuncLit:
		return "closure", 0
	case *ast.UnaryExpr:
		if lit, ok := x.X.(*ast.CompositeLit); ok && x.Op == token.AND && of(lit) != nil {
			return "pointer", size(of(lit))
		}
	case *ast.CompositeLit:
		switch t := of(x); u := t.Underlying().(type) {
		case *types.Slice:
			return "literal", int64(len(x.Elts)) * size(u.Elem())
		case *types.Map:
			return "literal", 0
		default:
			return "literal", size(t)
		}
	case *ast.CallExpr:
		switch {
		case u.named(x, "new") && len(x.Args) == 1 && of(x.Args[0]) != nil:
			return "new", size(of(x.Args[0]))
		case u.named(x, "make"):
			if s, ok := of(x).Underlying().(*types.Slice); ok && len(x.Args) > 1 {
				if n := u.value(x.Args[len(x.Args)-1]); n != nil {
					count, _ := strconv.ParseInt(n.ExactString(), 10, 64)
					return "make", count * size(s.Elem())
				}
			}
			return "make", 0
		}
	}
	if e, ok := n.(ast.Expr); ok && of(e) != nil {
		if t, ok := of(e).Underlying().(*types.Basic); ok && t.Info()&types.IsString != 0 {
			if _, joined := e.(*ast.BinaryExpr); joined {
				return "concatenation", 0
			}
		}
		// what a call puts on the heap here is from the body the compiler put in its place
		if c, ok := e.(*ast.CallExpr); ok {
			if u.info.Types[c.Fun].IsType() {
				return "conversion", 0
			}
			return "inlined call", 0
		}
		return "boxed", size(of(e))
	}
	return "other", 0
}

// found places each of the compiler's allocations on the smallest node around its column.
func (u *unit) found() (out []site) {
	nodes := u.allocations()
	for at, f := range u.facts {
		for entry := range strings.Lines(f.sites) {
			column, what, _ := strings.Cut(strings.TrimSuffix(entry, "\n"), " ")
			col, _ := strconv.Atoi(column)
			var best ast.Node
			for _, n := range nodes[at] {
				from, to := u.fset.PositionFor(n.Pos(), false), u.fset.PositionFor(n.End(), false)
				if col < from.Column || to.Line == at.line && col >= to.Column {
					continue
				}
				if best == nil || n.End()-n.Pos() <= best.End()-best.Pos() {
					best = n
				}
			}
			if best == nil {
				continue
			}
			// what is inside `&T{}` or a call of `make` is that allocation, not its part
			for p := u.parent[best]; p != nil; p = u.parent[p] {
				if x, ok := p.(*ast.UnaryExpr); ok && x.Op == token.AND && x.X == best {
					best = p
				}
				break
			}
			kind, bytes := u.shape(best)
			fn := ""
			for p := best; p != nil; p = u.parent[p] {
				if d, ok := p.(*ast.FuncDecl); ok {
					fn = d.Name.Name
				}
			}
			told := u.fset.Position(best.Pos())
			out = append(out, site{node: best, what: what, kind: kind, bytes: bytes, file: at.file, line: at.line, fn: fn, told: place{told.Filename, told.Line}})
		}
	}
	return out
}

// failing reports code on the way out of a failure: what a `panic` is given, a branch that
// ends in one, or a branch that returns an error. A branch that merely returns is a way like
// any other.
func (u *unit) failing(n ast.Node) bool {
	for p := n; p != nil; p = u.parent[p] {
		switch x := p.(type) {
		case *ast.CallExpr:
			if u.named(x, "panic") {
				return true
			}
		case *ast.BlockStmt:
			if _, branch := u.parent[x].(*ast.IfStmt); !branch || len(x.List) == 0 {
				continue
			}
			switch last := x.List[len(x.List)-1].(type) {
			case *ast.ExprStmt:
				if c, ok := last.X.(*ast.CallExpr); ok && u.named(c, "panic") {
					return true
				}
			case *ast.ReturnStmt:
				if len(last.Results) == 0 {
					continue
				}
				result := last.Results[len(last.Results)-1]
				if t := u.typeOf(result); t != nil && types.TypeString(t, nil) == "error" && !u.info.Types[result].IsNil() {
					return true
				}
			}
		case *ast.FuncDecl, *ast.FuncLit:
			return false
		}
	}
	return false
}

// line is the straight line of statements an allocation is made in.
func (u *unit) line(n ast.Node) ast.Node {
	for p := u.parent[n]; p != nil; p = u.parent[p] {
		switch p.(type) {
		case *ast.BlockStmt, *ast.CaseClause, *ast.CommClause:
			return p
		}
	}
	return nil
}

// turns says how many times a loop goes round, where that is known before it starts.
func turns(loop ast.Node) string {
	switch l := loop.(type) {
	case *ast.RangeStmt:
		if x := text(l.X); x != "" {
			return "the length of " + x
		}
	case *ast.ForStmt:
		if b, ok := l.Cond.(*ast.BinaryExpr); ok && (b.Op == token.LSS || b.Op == token.LEQ) && l.Post != nil {
			return text(b.Y)
		}
	}
	return ""
}

// slabs prints what a loop or a block could allocate at once, the most frequent first.
func slabs(units []*unit, often map[place]int64, out io.Writer) {
	type proposal struct {
		objects int64
		file    string
		line    int
		said    string
	}
	var proposals []proposal
	var all []site
	found := map[*unit][]site{}
	for _, u := range units {
		block := map[ast.Node][]site{}
		found[u] = u.found()
		for _, s := range found[u] {
			s.objects = often[s.told]
			all = append(all, s)
			// a fixed size, small, and not on a way out
			fits := s.bytes > 0 && s.bytes <= smallObject && s.kind != "closure" && s.kind != "boxed" && !u.failing(s.node)
			if !fits {
				continue
			}
			if loop := u.loop(s.node); loop != nil {
				if n := turns(loop); n != "" {
					proposals = append(proposals, proposal{s.objects, s.file, s.line,
						fmt.Sprintf("%s: %d bytes a turn (%s). One block for the loop, sized by %s, each turn taking a part", s.fn, s.bytes, s.what, n)})
				}
				continue
			}
			// a clause of a switch or select is a way of its own: only one of them runs
			if b := u.line(s.node); b != nil {
				block[b] = append(block[b], s)
			}
		}
		for _, together := range block {
			if len(together) < 2 {
				continue
			}
			slices.SortFunc(together, func(a, b site) int { return a.line - b.line })
			var parts []string
			total, objects := int64(0), int64(0)
			for _, s := range together {
				parts = append(parts, fmt.Sprintf("%s (line %d, %d bytes)", s.what, s.line, s.bytes))
				total, objects = total+s.bytes, objects+s.objects
			}
			proposals = append(proposals, proposal{objects, together[0].file, together[0].line,
				fmt.Sprintf("%s: %d allocations in one block, %d bytes: one struct for them, if they live and die together: %s", together[0].fn, len(together), total, strings.Join(parts, "; "))})
		}
	}
	slices.SortFunc(proposals, func(a, b proposal) int {
		return cmp.Or(cmp.Compare(b.objects, a.objects), cmp.Compare(a.file, b.file), a.line-b.line)
	})
	for _, p := range proposals {
		count := ""
		if often != nil {
			count = fmt.Sprintf("  [%d objects in the run]", p.objects)
		}
		fmt.Fprintf(out, "%s:%d: %s%s\n", p.file, p.line, p.said, count)
	}
	fmt.Fprintf(out, "%d places allocate on the heap; %d could make several as one\n", len(all), len(proposals))
	throughCalls(units, found, often, out)
	// what the run made most of, whatever it is: a proposal elsewhere is not where the time is
	if often == nil {
		return
	}
	// a profile counts by line, so a line is shown by the largest thing made on it
	slices.SortFunc(all, func(a, b site) int {
		return cmp.Or(cmp.Compare(b.objects, a.objects), cmp.Compare(a.file, b.file), a.line-b.line, cmp.Compare(b.bytes, a.bytes), cmp.Compare(borrowed(a), borrowed(b)), cmp.Compare(a.what, b.what))
	})
	fmt.Fprintln(out, "made most often in the run:")
	seen := map[place]bool{}
	for _, s := range all {
		if at := (place{s.file, s.line}); s.objects > 0 && !seen[at] && len(seen) < 10 {
			seen[at] = true
			fmt.Fprintf(out, "  %9d  %s:%d: %s: %s %s\n", s.objects, s.file, s.line, s.fn, s.kind, s.what)
		}
	}
}

// borrowed is 1 for what an inlined body allocates, so that it is named last.
func borrowed(s site) int {
	if s.kind == "inlined call" {
		return 1
	}
	return 0
}
