// Passes repeated over a graph until nothing changes: forwards for what may be true on
// some path to here, backwards for what may still be read after here.
//
// Data-oriented layout: forward analysis indexes block states by dense block.index with
// reused scratch maps (zero per-iteration maps.Clone churn), and backward liveness solves
// over flat uint64 bitset slabs (eliminating >1 GB of map[types.Object]bool allocations).
package main

import (
	"go/ast"
	"go/token"
	"go/types"
	"maps"
)

// facts holds, for each thing tracked, the set of states it may be in on some path.
type facts map[any]uint8

// flowIn holds the entry facts and reachability for every block, indexed by block.index.
type flowIn struct {
	in   []facts
	seen []bool
}

// at returns the facts holding on entry to block b (safe to read even when nil).
func (f flowIn) at(b *block) facts {
	if b == nil || b.index >= len(f.in) {
		return nil
	}
	return f.in[b.index]
}

// forward runs transfer over every block until the facts stop growing, then returns what
// holds on entry to each reachable block. refine narrows the facts along a tested edge.
func (g *graph) forward(transfer func(facts, ast.Node), refine func(facts, ast.Expr, bool)) flowIn {
	n := len(g.blocks)
	in := make([]facts, n)
	seen := make([]bool, n)
	inWork := make([]bool, n)
	seen[g.entry.index] = true
	inWork[g.entry.index] = true

	var qBuf [32]*block
	work := append(qBuf[:0], g.entry)
	head := 0

	// Reuse scratch maps across iterations to eliminate millions of heap map clones.
	out := facts{}
	var alongScratch facts
	if refine != nil {
		alongScratch = facts{}
	}

	for head < len(work) {
		x := work[head]
		head++
		if head == len(work) {
			work, head = work[:0], 0
		}
		inWork[x.index] = false

		clear(out)
		if prev := in[x.index]; len(prev) > 0 {
			maps.Copy(out, prev)
		}
		for _, node := range x.nodes {
			transfer(out, node)
		}
		for _, e := range x.succs {
			along := out
			if e.cond != nil && refine != nil {
				clear(alongScratch)
				if len(out) > 0 {
					maps.Copy(alongScratch, out)
				}
				refine(alongScratch, e.cond, e.truth)
				along = alongScratch
			}
			toIdx := e.to.index
			grew := !seen[toIdx]
			if grew {
				seen[toIdx] = true
			}
			if len(along) > 0 {
				old := in[toIdx]
				if old == nil {
					old = make(facts, len(along))
					in[toIdx] = old
				}
				for k, v := range along {
					if cur := old[k]; cur|v != cur {
						old[k] = cur | v
						grew = true
					}
				}
			}
			if grew && !inWork[toIdx] {
				inWork[toIdx] = true
				work = append(work, e.to)
			}
		}
	}
	return flowIn{in: in, seen: seen}
}

// replay walks each reachable block once with its final facts, for reporting.
func (g *graph) replay(res flowIn, visit func(facts, ast.Node)) {
	now := facts{}
	for _, x := range g.blocks {
		if !res.seen[x.index] {
			continue
		}
		clear(now)
		if known := res.in[x.index]; len(known) > 0 {
			maps.Copy(now, known)
		}
		for _, n := range x.nodes {
			visit(now, n)
		}
	}
}

// variables is a set of local variables.
type variables map[types.Object]bool

// escaped are the variables something else can reach: captured by a literal, or with their
// address taken. No pass over one function can say when they are read.
func (u *unit) escaped(f ast.Node) variables {
	out := variables{}
	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncLit:
			ast.Inspect(x.Body, func(m ast.Node) bool {
				if id, ok := m.(*ast.Ident); ok {
					if v, ok := u.info.Uses[id].(*types.Var); ok && (v.Pos() < x.Pos() || v.Pos() > x.End()) {
						out[v] = true
					}
				}
				return true
			})
		case *ast.UnaryExpr:
			if x.Op == token.AND {
				if o := u.root(x.X); o != nil {
					out[o] = true
				}
			}
		case *ast.SelectorExpr:
			// a method with a pointer receiver takes the address without saying so
			if s := u.info.Selections[x]; s != nil && s.Kind() == types.MethodVal {
				if fn, ok := s.Obj().(*types.Func); ok {
					_, pointer := fn.Signature().Recv().Type().(*types.Pointer)
					held := u.typeOf(x.X)
					if held != nil {
						if _, already := held.Underlying().(*types.Pointer); already {
							pointer = false // the variable is a pointer: its address is not taken
						}
					}
					if pointer {
						if o := u.root(x.X); o != nil {
							out[o] = true
						}
					}
				}
			}
		}
		return true
	})
	return out
}

// liveSet stores backward liveness results in a single flat uint64 bitset slab.
type liveSet struct {
	varID      map[types.Object]int
	nodeIdx    map[ast.Node]int
	afterWords []uint64
	words      int
}

// live reports whether variable o may be read on some path after node n.
func (ls *liveSet) live(n ast.Node, o types.Object) bool {
	if ls == nil || ls.words == 0 {
		return false
	}
	vid, ok := ls.varID[o]
	if !ok {
		return false
	}
	ni, ok := ls.nodeIdx[n]
	if !ok {
		return false
	}
	return (ls.afterWords[ni*ls.words+vid>>6] & (uint64(1) << (uint(vid) & 63))) != 0
}

// nodeEffectBits records the variable reads and whole-variable writes of one CFG node
// directly into bitsets, avoiding all per-node map allocations.
func (u *unit) collectNodeVars(n ast.Node, varID map[types.Object]int, addVar func(types.Object) int, onWrite func(int), onRead func(int)) {
	var wBuf [4]*ast.Ident
	writes := wBuf[:0]
	note := func(e ast.Expr) {
		if id, ok := ast.Unparen(e).(*ast.Ident); ok {
			if o := u.object(id); o != nil {
				writes = append(writes, id)
				if onWrite != nil {
					onWrite(addVar(o))
				}
			}
		}
	}
	switch x := n.(type) {
	case *ast.AssignStmt:
		if x.Tok == token.ASSIGN || x.Tok == token.DEFINE {
			for _, l := range x.Lhs {
				note(l)
			}
		}
	case *ast.DeclStmt:
		if d, ok := x.Decl.(*ast.GenDecl); ok {
			for _, spec := range d.Specs {
				if v, ok := spec.(*ast.ValueSpec); ok {
					for _, name := range v.Names {
						note(name)
					}
				}
			}
		}
	case *ast.RangeStmt:
		note(x.Key)
		note(x.Value)
		n = x.X
	}
	if n == nil {
		return
	}
	ast.Inspect(n, func(m ast.Node) bool {
		id, ok := m.(*ast.Ident)
		if !ok {
			return true
		}
		for _, w := range writes {
			if w == id {
				return true
			}
		}
		if v, ok := u.info.Uses[id].(*types.Var); ok {
			if onRead != nil {
				onRead(addVar(v))
			} else {
				addVar(v)
			}
		}
		return true
	})
}

// liveness runs backwards over flat uint64 bitsets and reports, for each node, which
// variables may still be read after it.
func (u *unit) liveness(g *graph) *liveSet {
	numBlocks := len(g.blocks)
	numNodes := 0
	for _, b := range g.blocks {
		numNodes += len(b.nodes)
	}
	if numNodes == 0 {
		return &liveSet{}
	}

	// Pass 1: discover all referenced variables and assign dense IDs 0..numVars-1,
	// and assign each CFG node a dense index 0..numNodes-1.
	varID := make(map[types.Object]int, 16)
	addVar := func(o types.Object) int {
		if id, ok := varID[o]; ok {
			return id
		}
		id := len(varID)
		varID[o] = id
		return id
	}
	nodeIdx := make(map[ast.Node]int, numNodes)
	blockStart := make([]int, numBlocks)
	curNode := 0
	for _, b := range g.blocks {
		blockStart[b.index] = curNode
		for _, n := range b.nodes {
			nodeIdx[n] = curNode
			curNode++
			u.collectNodeVars(n, varID, addVar, nil, nil)
		}
	}
	numVars := len(varID)
	if numVars == 0 {
		return &liveSet{}
	}

	words := (numVars + 63) >> 6
	// Allocate all bitset arrays from one contiguous slab to minimize heap objects.
	// Layout: nodeRead | nodeWrite | blockUse | blockDef | blockIn | afterWords
	totalWords := (numNodes*3 + numBlocks*3) * words
	slab := make([]uint64, totalWords)
	off := 0
	take := func(count int) []uint64 {
		s := slab[off : off+count*words]
		off += count * words
		return s
	}
	nodeRead := take(numNodes)
	nodeWrite := take(numNodes)
	blockUse := take(numBlocks)
	blockDef := take(numBlocks)
	blockIn := take(numBlocks)
	afterWords := take(numNodes)

	// Pass 2: fill nodeRead/nodeWrite bitsets ONCE and summarize each block's (use, def).
	for _, b := range g.blocks {
		bStart := blockStart[b.index]
		for i, n := range b.nodes {
			ni := bStart + i
			rBase := ni * words
			wBase := ni * words
			u.collectNodeVars(n, varID, addVar,
				func(id int) { nodeWrite[wBase+id>>6] |= uint64(1) << (uint(id) & 63) },
				func(id int) { nodeRead[rBase+id>>6] |= uint64(1) << (uint(id) & 63) },
			)
		}
		uBase := b.index * words
		dBase := b.index * words
		for i := len(b.nodes) - 1; i >= 0; i-- {
			ni := bStart + i
			base := ni * words
			for w := range words {
				rd := nodeRead[base+w]
				wr := nodeWrite[base+w]
				blockUse[uBase+w] = (blockUse[uBase+w] &^ wr) | rd
				blockDef[dBase+w] |= wr
			}
		}
	}

	// Pass 3: backward fixed-point on blockIn using pure word-level bitwise operations.
	var tmpBuf [4]uint64
	outTmp := tmpBuf[:0]
	if words <= len(tmpBuf) {
		outTmp = tmpBuf[:words]
	} else {
		outTmp = make([]uint64, words)
	}
	for changed := true; changed; {
		changed = false
		for bi := numBlocks - 1; bi >= 0; bi-- {
			b := g.blocks[bi]
			clear(outTmp)
			for _, e := range b.succs {
				sBase := e.to.index * words
				for w := range words {
					outTmp[w] |= blockIn[sBase+w]
				}
			}
			inBase := b.index * words
			for w := range words {
				next := blockUse[inBase+w] | (outTmp[w] &^ blockDef[inBase+w])
				if next != blockIn[inBase+w] {
					blockIn[inBase+w] = next
					changed = true
				}
			}
		}
	}

	// Pass 4: compute per-node live-after bitset in one final linear sweep.
	for _, b := range g.blocks {
		clear(outTmp)
		for _, e := range b.succs {
			sBase := e.to.index * words
			for w := range words {
				outTmp[w] |= blockIn[sBase+w]
			}
		}
		bStart := blockStart[b.index]
		for i := len(b.nodes) - 1; i >= 0; i-- {
			ni := bStart + i
			base := ni * words
			for w := range words {
				afterWords[base+w] = outTmp[w]
				outTmp[w] = (outTmp[w] &^ nodeWrite[base+w]) | nodeRead[base+w]
			}
		}
	}

	return &liveSet{
		varID:      varID,
		nodeIdx:    nodeIdx,
		afterWords: afterWords,
		words:      words,
	}
}
