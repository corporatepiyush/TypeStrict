// The control-flow graph of one function: straight runs of code and the edges between them.
package main

import (
	"go/ast"
	"go/token"
	"slices"
)

// block is code with one way in and no branch until its end.
type block struct {
	index int
	nodes []ast.Node
	succs []edge
}

// edge leads to the next block, taken when cond has the given truth.
type edge struct {
	to    *block
	cond  ast.Expr
	truth bool
}

// loopBlocks are the parts of one loop, kept for checks about whether it turns or ends.
type loopBlocks struct {
	stmt             ast.Stmt
	head, body, done *block
}

// graph is a function's blocks. Returns reach exit; panics and process exits reach abort,
// where nothing is owed any more.
type graph struct {
	blocks             []*block
	entry, exit, abort *block
	loops              []loopBlocks
}

// target is where break and continue go inside one statement.
type target struct {
	label     string
	brk, cont *block
}

// builder writes statements into a graph.
type builder struct {
	g        *graph
	cur      *block
	targets  []target
	labels   map[string]*block
	label    string // the label of the statement about to be written
	next     *block // where fallthrough goes
	noReturn func(*ast.CallExpr) bool
}

func (b *builder) new() *block {
	x := &block{index: len(b.g.blocks)}
	b.g.blocks = append(b.g.blocks, x)
	return x
}

func (b *builder) jump(to *block) { b.cur.succs = append(b.cur.succs, edge{to: to}) }

// cond splits `&&`, `||` and `!`, so that each edge tests one thing.
func (b *builder) cond(e ast.Expr, yes, no *block) {
	switch x := ast.Unparen(e).(type) {
	case *ast.BinaryExpr:
		if x.Op == token.LAND || x.Op == token.LOR {
			middle := b.new()
			if x.Op == token.LAND {
				b.cond(x.X, middle, no)
			} else {
				b.cond(x.X, yes, middle)
			}
			b.cur = middle
			b.cond(x.Y, yes, no)
			return
		}
	case *ast.UnaryExpr:
		if x.Op == token.NOT {
			b.cond(x.X, no, yes)
			return
		}
	}
	b.cur.nodes = append(b.cur.nodes, e)
	b.cur.succs = append(b.cur.succs, edge{yes, e, true}, edge{no, e, false})
}

func (b *builder) list(list []ast.Stmt) {
	for _, s := range list {
		b.stmt(s)
	}
}

// find is the break or continue target a branch statement names.
func (b *builder) find(label *ast.Ident, cont bool) *block {
	for _, t := range slices.Backward(b.targets) {

		if label != nil && t.label != label.Name || cont && t.cont == nil {
			continue
		}
		if cont {
			return t.cont
		}
		return t.brk
	}
	return b.g.exit
}

func (b *builder) named(name string) *block {
	if b.labels == nil {
		b.labels = map[string]*block{}
	}
	if x, ok := b.labels[name]; ok {
		return x
	}
	b.labels[name] = b.new()
	return b.labels[name]
}

func (b *builder) stmt(s ast.Stmt) {
	label := b.label
	b.label = ""
	switch x := s.(type) {
	case nil:
	case *ast.BlockStmt:
		b.list(x.List)
	case *ast.IfStmt:
		b.stmt(x.Init)
		then, other, done := b.new(), b.new(), b.new()
		b.cond(x.Cond, then, other)
		b.cur = then
		b.list(x.Body.List)
		b.jump(done)
		b.cur = other
		b.stmt(x.Else)
		b.jump(done)
		b.cur = done
	case *ast.ForStmt:
		b.stmt(x.Init)
		head, body, post, done := b.new(), b.new(), b.new(), b.new()
		b.g.loops = append(b.g.loops, loopBlocks{x, head, body, done})
		b.jump(head)
		b.cur = head
		if x.Cond != nil {
			b.cond(x.Cond, body, done)
		} else {
			b.jump(body)
		}
		b.targets = append(b.targets, target{label, done, post})
		b.cur = body
		b.list(x.Body.List)
		b.jump(post)
		b.cur = post
		b.stmt(x.Post)
		b.jump(head)
		b.targets = b.targets[:len(b.targets)-1]
		b.cur = done
	case *ast.RangeStmt:
		head, body, done := b.new(), b.new(), b.new()
		b.g.loops = append(b.g.loops, loopBlocks{x, head, body, done})
		b.jump(head)
		head.nodes = []ast.Node{x} // defines key and value, reads X
		head.succs = []edge{{to: body}, {to: done}}
		b.targets = append(b.targets, target{label, done, head})
		b.cur = body
		b.list(x.Body.List)
		b.jump(head)
		b.targets = b.targets[:len(b.targets)-1]
		b.cur = done
	case *ast.SwitchStmt:
		b.stmt(x.Init)
		if x.Tag != nil {
			b.cur.nodes = append(b.cur.nodes, x.Tag)
		}
		done := b.new()
		var bodies []*block
		var fallback *block
		for range x.Body.List {
			bodies = append(bodies, b.new())
		}
		for i, c := range x.Body.List {
			clause := c.(*ast.CaseClause)
			if clause.List == nil {
				fallback = bodies[i]
				continue
			}
			for _, e := range clause.List {
				next := b.new()
				if x.Tag == nil {
					b.cond(e, bodies[i], next)
				} else {
					b.cur.nodes = append(b.cur.nodes, e)
					b.jump(bodies[i])
					b.jump(next)
				}
				b.cur = next
			}
		}
		if fallback != nil {
			b.jump(fallback)
		} else {
			b.jump(done)
		}
		b.targets = append(b.targets, target{label: label, brk: done})
		for i, c := range x.Body.List {
			b.cur, b.next = bodies[i], done
			if i+1 < len(bodies) {
				b.next = bodies[i+1]
			}
			b.list(c.(*ast.CaseClause).Body)
			b.jump(done)
		}
		b.targets = b.targets[:len(b.targets)-1]
		b.cur = done
	case *ast.TypeSwitchStmt:
		b.stmt(x.Init)
		b.stmt(x.Assign)
		b.arms(x.Body.List, label, func(c ast.Stmt) (ast.Stmt, []ast.Stmt, bool) {
			clause := c.(*ast.CaseClause)
			return nil, clause.Body, clause.List == nil
		})
	case *ast.SelectStmt:
		b.arms(x.Body.List, label, func(c ast.Stmt) (ast.Stmt, []ast.Stmt, bool) {
			clause := c.(*ast.CommClause)
			return clause.Comm, clause.Body, true // a select always takes one of its arms
		})
	case *ast.LabeledStmt:
		at := b.named(x.Label.Name)
		b.jump(at)
		b.cur, b.label = at, x.Label.Name
		b.stmt(x.Stmt)
	case *ast.BranchStmt:
		switch x.Tok {
		case token.BREAK:
			b.jump(b.find(x.Label, false))
		case token.CONTINUE:
			b.jump(b.find(x.Label, true))
		case token.GOTO:
			b.jump(b.named(x.Label.Name))
		case token.FALLTHROUGH:
			b.jump(b.next)
		}
		b.cur = b.new()
	case *ast.ReturnStmt:
		b.cur.nodes = append(b.cur.nodes, x)
		b.jump(b.g.exit)
		b.cur = b.new()
	case *ast.ExprStmt:
		b.cur.nodes = append(b.cur.nodes, x)
		if c, ok := x.X.(*ast.CallExpr); ok && b.noReturn(c) {
			b.jump(b.g.abort)
			b.cur = b.new()
		}
	default:
		b.cur.nodes = append(b.cur.nodes, x)
	}
}

// arms writes the alternatives of a type switch or a select.
func (b *builder) arms(list []ast.Stmt, label string, of func(ast.Stmt) (ast.Stmt, []ast.Stmt, bool)) {
	from, done := b.cur, b.new()
	b.targets = append(b.targets, target{label: label, brk: done})
	complete := false
	for _, c := range list {
		first, body, covers := of(c)
		complete = complete || covers
		arm := b.new()
		from.succs = append(from.succs, edge{to: arm})
		b.cur = arm
		b.stmt(first)
		b.list(body)
		b.jump(done)
	}
	if !complete {
		from.succs = append(from.succs, edge{to: done})
	}
	b.targets = b.targets[:len(b.targets)-1]
	b.cur = done
}

// buildGraph makes the graph of a function body.
func buildGraph(body *ast.BlockStmt, noReturn func(*ast.CallExpr) bool) *graph {
	g := &graph{blocks: make([]*block, 0, 8)}
	b := &builder{g: g, noReturn: noReturn}
	g.entry, g.exit, g.abort = b.new(), b.new(), b.new()
	b.cur = g.entry
	b.list(body.List)
	b.jump(g.exit)
	return g
}

// reachable returns a dense slice indexed by block.index marking every block reachable
// from `from` without passing through `avoid`.
func (g *graph) reachable(from, avoid *block) []bool {
	seen := make([]bool, len(g.blocks))
	if from == nil || from == avoid {
		return seen
	}
	var buf [32]*block
	stack := append(buf[:0], from)
	seen[from.index] = true
	for len(stack) > 0 {
		x := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, e := range x.succs {
			to := e.to
			if to != avoid && !seen[to.index] {
				seen[to.index] = true
				stack = append(stack, to)
			}
		}
	}
	return seen
}
