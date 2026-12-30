// Mistakes recorded by go vet, staticcheck, gosec, go-critic, "100 Go Mistakes" and Uber's
// study of data races that need only the syntax tree and types.
package main

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"regexp"
	"slices"
	"strings"
)

// bug registers a check on calls of the named functions.
func bug(id, says string, names []string, also func(*unit, *ast.CallExpr) bool) {
	call("bug", id, says, names, also)
}

// is named type reports a type's "package.Name".
func typeName(t types.Type) string {
	if t == nil {
		return ""
	}
	if p, ok := types.Unalias(t).(*types.Pointer); ok {
		t = p.Elem()
	}
	n, ok := types.Unalias(t).(*types.Named)
	if !ok || n.Obj().Pkg() == nil {
		return ""
	}
	return n.Obj().Pkg().Name() + "." + n.Obj().Name()
}

// holdsLock reports a value that contains a lock, so that a copy of it locks nothing.
func holdsLock(t types.Type, depth int) bool {
	if t == nil || depth > 4 {
		return false
	}
	if n, ok := types.Unalias(t).(*types.Named); ok && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == "sync" {
		return slices.Contains([]string{"Mutex", "RWMutex", "WaitGroup", "Once", "Cond", "Pool", "Map"}, n.Obj().Name())
	}
	s, ok := t.Underlying().(*types.Struct)
	if !ok {
		return false
	}
	for f := range s.Fields() {
		if holdsLock(f.Type(), depth+1) {
			return true
		}
	}
	return false
}

// hasParameter reports a function around n that takes a context.
func (u *unit) contextInScope(n ast.Node) bool {
	for f := u.function(n); f != nil; f = u.function(f) {
		var t *ast.FuncType
		switch x := f.(type) {
		case *ast.FuncDecl:
			t = x.Type
		case *ast.FuncLit:
			t = x.Type
		}
		for _, p := range t.Params.List {
			if name := typeName(u.typeOf(p.Type)); name == "context.Context" || name == "http.Request" {
				return true
			}
		}
	}
	return false
}

// constantText is a constant string argument.
func (u *unit) constantText(e ast.Expr) (string, bool) {
	v := u.value(e)
	if v == nil || v.Kind() != constant.String {
		return "", false
	}
	return constant.StringVal(v), true
}

var secretName = regexp.MustCompile(`(?i)(passw(or)?d|secret|api_?key|private_?key|auth_?token|access_?token)$`)

func init() {
	on("bug", "identical-operands", "both sides of the operator are the same expression", func(u *unit, b *ast.BinaryExpr) bool {
		switch b.Op {
		case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ, token.SUB, token.QUO, token.LAND, token.LOR, token.AND, token.OR, token.XOR, token.REM:
		default:
			return false
		}
		// x != x asks whether a float is NaN; calls may answer differently each time
		return text(b.X) == text(b.Y) && u.value(b.X) == nil && !u.is(b.X, types.IsFloat|types.IsComplex) && !contains(b.X, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.CallExpr:
				return true
			case *ast.UnaryExpr:
				return x.Op == token.ARROW
			}
			return false
		})
	})
	on("bug", "index-at-length", "s[len(s)] is one past the end", func(u *unit, i *ast.IndexExpr) bool {
		c, ok := i.Index.(*ast.CallExpr)
		if !ok || !u.named(c, "len") || text(c.Args[0]) != text(i.X) {
			return false
		}
		_, isMap := u.typeOf(i.X).Underlying().(*types.Map)
		return !isMap
	})
	bug("append-nothing", "append with nothing to add", []string{"append"}, func(u *unit, c *ast.CallExpr) bool { return len(c.Args) == 1 })
	bug("sleep-nanoseconds", "a bare small number of nanoseconds, surely meant with a unit", []string{"time.Sleep", "time.NewTicker", "time.NewTimer", "time.After", "time.Tick"}, func(u *unit, c *ast.CallExpr) bool {
		lit, ok := c.Args[0].(*ast.BasicLit)
		return ok && lit.Value != "0" && lit.Value != "1"
	})
	on("bug", "duration-times-duration", "multiplying two durations gives nonsense", func(u *unit, b *ast.BinaryExpr) bool {
		if b.Op != token.MUL || typeName(u.typeOf(b.X)) != "time.Duration" || typeName(u.typeOf(b.Y)) != "time.Duration" {
			return false
		}
		unitless := func(e ast.Expr) bool {
			c, ok := e.(*ast.CallExpr)
			return u.value(e) != nil && !strings.Contains(text(e), "time.") || ok && u.info.Types[c.Fun].IsType()
		}
		return !unitless(b.X) && !unitless(b.Y)
	})
	on("bug", "time-compared-with-equals", "== on time.Time compares the clock reading and zone too: use Equal", func(u *unit, b *ast.BinaryExpr) bool {
		t := types.Unalias(u.typeOf(b.X))
		if _, isPtr := t.(*types.Pointer); isPtr {
			return false
		}
		return (b.Op == token.EQL || b.Op == token.NEQ) && typeName(t) == "time.Time" && text(b.Y) != "nil"
	})
	on("bug", "error-compared-with-equals", "a wrapped error never equals the sentinel: use errors.Is", func(u *unit, b *ast.BinaryExpr) bool {
		if b.Op != token.EQL && b.Op != token.NEQ || text(b.Y) == "nil" || text(b.X) == "nil" {
			return false
		}
		return u.typeOf(b.X) != nil && errorType(u.typeOf(b.X)) && text(b.Y) != "io.EOF"
	})
	bug("error-not-wrapped", "%v of an error loses it: %w keeps it for errors.Is", []string{"fmt.Errorf"}, func(u *unit, c *ast.CallExpr) bool {
		format, ok := u.constantText(c.Args[0])
		return ok && !strings.Contains(format, "%w") && slices.ContainsFunc(c.Args[1:], func(a ast.Expr) bool {
			t := u.typeOf(a)
			return t != nil && errorType(t)
		})
	})
	on("bug", "error-type-asserted", "a wrapped error is not of this type: use errors.As", func(u *unit, a *ast.TypeAssertExpr) bool {
		t := u.typeOf(a.X)
		return a.Type != nil && t != nil && errorType(t)
	})
	on("bug", "logged-and-returned", "the error is handled here and again by the caller", func(u *unit, b *ast.BlockStmt) bool {
		var logged []string
		for _, s := range b.List {
			if e, ok := s.(*ast.ExprStmt); ok {
				if c, ok := e.X.(*ast.CallExpr); ok && u.named(c, "log.Print", "log.Printf", "log.Println", "slog.Error", "slog.Warn", "fmt.Println", "fmt.Printf") {
					for _, a := range c.Args {
						if t := u.typeOf(a); t != nil && errorType(t) {
							logged = append(logged, text(a))
						}
					}
				}
			}
			if r, ok := s.(*ast.ReturnStmt); ok && slices.ContainsFunc(r.Results, func(e ast.Expr) bool { return slices.Contains(logged, text(e)) }) {
				return true
			}
		}
		return false
	})
	on("bug", "write-error-lost", "defer Close on a file being written drops the error that says it was not saved", func(u *unit, d *ast.DeferStmt) bool {
		recv, method := methodOn(d.Call)
		if recv == nil || method != "Close" {
			return false
		}
		o := u.object(recv)
		def := u.definition2(o)
		return def != nil && u.named(def, "os.Create", "os.OpenFile") && !slices.ContainsFunc(u.uses[o], func(id *ast.Ident) bool {
			s, ok := u.parent[id].(*ast.SelectorExpr)
			return ok && s.Sel.Name == "Sync"
		})
	})
	on("bug", "string-of-number", "string(n) is the character numbered n, not its digits", func(u *unit, c *ast.CallExpr) bool {
		if len(c.Args) != 1 || !u.info.Types[c.Fun].IsType() || !u.is(c, types.IsString) {
			return false
		}
		b, ok := u.typeOf(c.Args[0]).Underlying().(*types.Basic)
		return ok && b.Info()&types.IsInteger != 0 && b.Kind() != types.Rune && b.Kind() != types.Byte && b.Kind() != types.UntypedRune
	})
	bug("decode-into-value", "decoding into a copy: pass a pointer", []string{"json.Unmarshal", "json.Decoder.Decode", "xml.Unmarshal", "gob.Decoder.Decode"}, func(u *unit, c *ast.CallExpr) bool {
		t := u.typeOf(c.Args[len(c.Args)-1])
		if t == nil {
			return false
		}
		switch t.Underlying().(type) {
		case *types.Pointer, *types.Interface:
			return false
		}
		return true
	})
	bug("context-key-builtin", "a string or int context key can collide with another package's", []string{"context.WithValue"}, func(u *unit, c *ast.CallExpr) bool {
		_, basic := types.Unalias(u.typeOf(c.Args[1])).(*types.Basic)
		return basic
	})
	on("bug", "context-stored", "a context kept in a struct outlives the call it belongs to", func(u *unit, s *ast.StructType) bool {
		return slices.ContainsFunc(s.Fields.List, func(f *ast.Field) bool { return typeName(u.typeOf(f.Type)) == "context.Context" })
	})
	bug("context-not-passed-on", "a fresh context ignores the caller's cancellation", []string{"context.Background", "context.TODO"}, func(u *unit, c *ast.CallExpr) bool { return u.contextInScope(c) })
	bug("signal-channel-unbuffered", "signals are dropped if nobody is waiting: buffer the channel", []string{"signal.Notify"}, func(u *unit, c *ast.CallExpr) bool {
		def := u.definition2(u.object(c.Args[0]))
		return def != nil && u.named(def, "make") && len(def.Args) == 1
	})
	bug("pool-of-values", "putting a slice or struct in a Pool allocates: pool pointers", []string{"sync.Pool.Put"}, func(u *unit, c *ast.CallExpr) bool {
		t := u.typeOf(c.Args[0])
		if t == nil {
			return false
		}
		switch t.Underlying().(type) {
		case *types.Slice, *types.Struct:
			return true
		}
		return false
	})
	on("bug", "compare-lowered", "lowering both sides allocates twice: strings.EqualFold", func(u *unit, b *ast.BinaryExpr) bool {
		lowered := func(e ast.Expr) bool {
			c, ok := e.(*ast.CallExpr)
			return ok && u.named(c, "strings.ToLower", "strings.ToUpper")
		}
		return (b.Op == token.EQL || b.Op == token.NEQ) && lowered(b.X) && lowered(b.Y)
	})
	on("bug", "range-over-runes-copy", "range over the string itself: []rune(s) copies it", func(u *unit, r *ast.RangeStmt) bool {
		c, ok := r.X.(*ast.CallExpr)
		return ok && u.info.Types[c.Fun].IsType() && text(c.Fun) == "[]rune" && (r.Key == nil || text(r.Key) == "_")
	})
	bug("trim-set-not-prefix", "Trim takes a set of characters, not a prefix or suffix", []string{"strings.TrimLeft", "strings.TrimRight"}, func(u *unit, c *ast.CallExpr) bool {
		set, ok := u.constantText(c.Args[1])
		if !ok || len(set) < 3 {
			return false
		}
		// a word, or a repeated character, is not meant as a set
		seen := map[rune]bool{}
		letters := 0
		for _, r := range set {
			if seen[r] {
				return true
			}
			seen[r] = true
			if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' {
				letters++
			}
		}
		return letters >= 3 && letters <= 8
	})
	on("bug", "range-value-changed", "changes the copy the loop made, not the element", func(u *unit, r *ast.RangeStmt) bool {
		v, ok := u.object(r.Value).(*types.Var)
		if r.Value == nil || !ok {
			return false
		}
		if _, s := v.Type().Underlying().(*types.Struct); !s {
			return false
		}
		last := token.NoPos
		ast.Inspect(r.Body, func(n ast.Node) bool {
			for _, l := range written(n) {
				if s, ok := l.(*ast.SelectorExpr); ok && u.object(s.X) == v {
					last = max(last, n.End())
				}
			}
			return true
		})
		// fine if the copy is read or stored after the change
		return last.IsValid() && !slices.ContainsFunc(u.uses[v], func(id *ast.Ident) bool {
			return id.Pos() > last && id.Pos() < r.End()
		})
	})
	on("bug", "break-does-nothing", "this break ends the case that was ending anyway: was the loop meant?", func(u *unit, br *ast.BranchStmt) bool {
		if br.Tok != token.BREAK || br.Label != nil || u.loop(br) == nil {
			return false
		}
		// walk out while the break is the last thing: it has no effect if a case is reached
		var at ast.Stmt = br
		for p := u.parent[br]; p != nil; p = u.parent[p] {
			list := body(p)
			if len(list) > 0 && list[len(list)-1] != at {
				return false
			}
			switch x := p.(type) {
			case *ast.CaseClause, *ast.CommClause:
				return true
			case *ast.IfStmt:
				at = x
			case *ast.BlockStmt:
				if s, ok := u.parent[x].(*ast.IfStmt); ok {
					at = s
				}
			default:
				return false
			}
		}
		return false
	})
	on("bug", "defer-argument-changed", "defer read this argument now; the later change is not seen", func(u *unit, d *ast.DeferStmt) bool {
		f := u.function(d)
		return slices.ContainsFunc(d.Call.Args, func(a ast.Expr) bool {
			o := u.object(a)
			return o != nil && slices.ContainsFunc(u.writes[o], func(w ast.Node) bool { return w.Pos() > d.End() && u.function(w) == f })
		})
	})
	on("bug", "shadowed-and-read-after", "an inner := hides a variable that is read afterwards", func(u *unit, a *ast.AssignStmt) bool {
		if a.Tok != token.DEFINE {
			return false
		}
		block, ok := u.parent[a].(*ast.BlockStmt)
		if !ok {
			return false
		}
		if _, top := u.parent[block].(*ast.FuncDecl); top {
			return false
		}
		return slices.ContainsFunc(a.Lhs, func(l ast.Expr) bool {
			id, ok := l.(*ast.Ident)
			if !ok {
				return false
			}
			inner, ok := u.info.Defs[id].(*types.Var)
			if !ok || inner.Parent() == nil || inner.Parent().Parent() == nil {
				return false
			}
			_, found := inner.Parent().Parent().LookupParent(id.Name, id.Pos())
			outer, ok := found.(*types.Var)
			if !ok || outer.Parent() == u.pkg.Scope() || !types.Identical(outer.Type(), inner.Type()) {
				return false
			}
			// read later with no assignment in between: the reader may mean the inner one
			for _, use := range u.uses[outer] {
				if use.Pos() > block.End() {
					p, assigned := u.parent[use].(*ast.AssignStmt)
					return !assigned || !slices.Contains(p.Lhs, ast.Expr(use))
				}
			}
			return false
		})
	})
	on("bug", "goroutine-never-stops", "a goroutine loops with no way to tell it to stop", func(u *unit, g *ast.GoStmt) bool {
		f := goroutine(g)
		if f == nil {
			return false
		}
		return contains(f.Body, func(n ast.Node) bool {
			loop, ok := n.(*ast.ForStmt)
			return ok && loop.Cond == nil && !contains(loop.Body, func(m ast.Node) bool {
				switch x := m.(type) {
				case *ast.ReturnStmt:
					return true
				case *ast.BranchStmt:
					return x.Tok == token.BREAK || x.Tok == token.GOTO
				}
				return false
			})
		})
	})
	on("bug", "lock-copied", "a lock passed or ranged over by value locks a copy", func(u *unit, f *ast.FuncDecl) bool {
		sig := u.signature(f)
		if sig == nil {
			return false
		}
		if sig.Recv() != nil && holdsLock(sig.Recv().Type(), 0) {
			return true
		}
		for v := range sig.Params().Variables() {
			if holdsLock(v.Type(), 0) {
				return true
			}
		}
		return false
	})
	on("bug", "lock-copied-in-range", "each turn copies the element and its lock", func(u *unit, r *ast.RangeStmt) bool {
		return r.Value != nil && holdsLock(u.typeOf(r.Value), 0)
	})
	on("bug", "map-shared-with-goroutine", "a map written by a goroutine and touched outside with no lock", func(u *unit, g *ast.GoStmt) bool {
		f := goroutine(g)
		if f == nil || contains(f.Body, func(n ast.Node) bool {
			c, ok := n.(*ast.CallExpr)
			return ok && u.named(c, "sync.Mutex.Lock", "sync.RWMutex.Lock")
		}) {
			return false
		}
		return contains(f.Body, func(n ast.Node) bool {
			return slices.ContainsFunc(written(n), func(l ast.Expr) bool {
				i, ok := l.(*ast.IndexExpr)
				if !ok {
					return false
				}
				o := u.local(i.X)
				if o == nil || o.Pos() > f.Pos() {
					return false
				}
				if _, m := o.Type().Underlying().(*types.Map); !m {
					return false
				}
				return u.loop(g) != nil || slices.ContainsFunc(u.uses[o], func(id *ast.Ident) bool { return id.Pos() > g.End() })
			})
		})
	})
	on("bug", "certificates-not-checked", "InsecureSkipVerify accepts any server", func(u *unit, kv *ast.KeyValueExpr) bool {
		return text(kv.Key) == "InsecureSkipVerify" && text(kv.Value) == "true"
	})
	on("bug", "server-without-timeouts", "a server with no read timeout can be held open by slow clients", func(u *unit, c *ast.CompositeLit) bool {
		if typeName(u.typeOf(c)) != "http.Server" {
			return false
		}
		return !slices.ContainsFunc(c.Elts, func(e ast.Expr) bool {
			kv, ok := e.(*ast.KeyValueExpr)
			return ok && (text(kv.Key) == "ReadTimeout" || text(kv.Key) == "ReadHeaderTimeout")
		})
	})
	bug("listen-without-timeouts", "the default server never times out", []string{"http.ListenAndServe", "http.ListenAndServeTLS"}, nil)
	bug("client-without-timeout", "the default client waits for ever", []string{"http.Get", "http.Post", "http.PostForm", "http.Head"}, nil)
	bug("sql-from-strings", "a query built from strings can be injected into", []string{"sql.DB.Query", "sql.DB.Exec", "sql.DB.QueryRow", "sql.DB.QueryContext", "sql.DB.ExecContext", "sql.DB.QueryRowContext", "sql.Tx.Query", "sql.Tx.Exec", "sql.Tx.QueryRow"}, func(u *unit, c *ast.CallExpr) bool {
		for _, a := range c.Args {
			if x, ok := a.(*ast.CallExpr); ok && u.named(x, "fmt.Sprintf") {
				return true
			}
			if b, ok := a.(*ast.BinaryExpr); ok && b.Op == token.ADD && u.value(b) == nil {
				return true
			}
		}
		return false
	})
	bug("command-from-input", "a shell or program name that is not a constant", []string{"exec.Command", "exec.CommandContext"}, func(u *unit, c *ast.CallExpr) bool {
		at := 0
		if u.named(c, "exec.CommandContext") {
			at = 1
		}
		name, constant := u.constantText(c.Args[at])
		return !constant || name == "sh" || name == "bash"
	})
	bug("unbounded-read", "reading all of a request body lets a client exhaust memory", []string{"io.ReadAll"}, func(u *unit, c *ast.CallExpr) bool {
		s, ok := c.Args[0].(*ast.SelectorExpr)
		return ok && s.Sel.Name == "Body" && typeName(u.typeOf(s.X)) == "http.Request"
	})
	on("bug", "secret-in-source", "a password or key written into the program", func(u *unit, v *ast.ValueSpec) bool {
		for i, name := range v.Names {
			if i < len(v.Values) && secretName.MatchString(name.Name) {
				if s, ok := u.constantText(v.Values[i]); ok && len(s) >= 6 && !strings.ContainsAny(s, " <{$%") {
					return true
				}
			}
		}
		return false
	})
	bug("guessable-secret", "math/rand is predictable: use crypto/rand", []string{"rand.Int", "rand.Intn", "rand.IntN", "rand.Int63", "rand.Uint32", "rand.Uint64", "rand.Int64N"}, func(u *unit, c *ast.CallExpr) bool {
		var id *ast.Ident
		switch fn := ast.Unparen(c.Fun).(type) {
		case *ast.SelectorExpr:
			id = fn.Sel
		case *ast.Ident:
			id = fn
		default:
			return false
		}
		o, ok := u.info.Uses[id].(*types.Func)
		if !ok || o.Pkg() == nil || o.Pkg().Path() == "crypto/rand" {
			return false
		}
		for p := u.parent[c]; p != nil; p = u.parent[p] {
			switch x := p.(type) {
			case *ast.AssignStmt:
				return slices.ContainsFunc(x.Lhs, func(l ast.Expr) bool {
					n := strings.ToLower(text(l))
					return strings.Contains(n, "token") || strings.Contains(n, "secret") || strings.Contains(n, "password") || strings.Contains(n, "nonce")
				})
			case *ast.FuncDecl:
				n := strings.ToLower(x.Name.Name)
				return strings.Contains(n, "token") || strings.Contains(n, "secret") || strings.Contains(n, "password") || strings.Contains(n, "sessionid")
			}
		}
		return false
	})
	bug("file-mode-open", "everyone can write this file", []string{"os.WriteFile", "os.OpenFile", "os.Mkdir", "os.MkdirAll", "os.Chmod"}, func(u *unit, c *ast.CallExpr) bool {
		v := u.value(c.Args[len(c.Args)-1])
		if v == nil {
			return false
		}
		mode, ok := constant.Uint64Val(v)
		if lit, is := c.Args[len(c.Args)-1].(*ast.BasicLit); is && !strings.HasPrefix(lit.Value, "0") {
			return true // 644 written in decimal
		}
		return ok && mode&0o002 != 0
	})
	bug("invalid-pattern", "this regular expression does not compile", []string{"regexp.Compile", "regexp.MustCompile"}, func(u *unit, c *ast.CallExpr) bool {
		p, ok := u.constantText(c.Args[0])
		if !ok {
			return false
		}
		_, err := regexp.Compile(p)
		return err != nil
	})
	bug("format-not-constant", "a % in the data is read as a verb", []string{"fmt.Printf", "log.Printf", "fmt.Errorf", "fmt.Fprintf"}, func(u *unit, c *ast.CallExpr) bool {
		at := 0
		if u.named(c, "fmt.Fprintf") {
			at = 1
		}
		return len(c.Args) == at+1 && u.value(c.Args[at]) == nil
	})
	on("bug", "recursion-with-no-end", "every path calls itself again", func(u *unit, f *ast.FuncDecl) bool {
		calls := u.recursiveCalls(f)
		if len(calls) == 0 || f.Body == nil {
			return false
		}
		g := buildGraph(f.Body, u.noReturn)
		// can the exit be reached without passing a block that recurses
		seen := map[*block]bool{}
		var escapes func(*block) bool
		escapes = func(x *block) bool {
			if x == g.exit || x == g.abort {
				return true
			}
			if seen[x] {
				return false
			}
			seen[x] = true
			for _, n := range x.nodes {
				if slices.ContainsFunc(calls, func(c *ast.CallExpr) bool { return c.Pos() >= n.Pos() && c.End() <= n.End() }) {
					return false
				}
			}
			return slices.ContainsFunc(x.succs, func(e edge) bool { return escapes(e.to) })
		}
		return !escapes(g.entry)
	})
	on("bug", "step-away-from-bound", "the loop counts away from its limit", func(u *unit, f *ast.ForStmt) bool {
		cond, ok := f.Cond.(*ast.BinaryExpr)
		post, ok2 := f.Post.(*ast.IncDecStmt)
		if !ok || !ok2 || text(cond.X) != text(post.X) {
			return false
		}
		up := cond.Op == token.LSS || cond.Op == token.LEQ
		down := cond.Op == token.GTR || cond.Op == token.GEQ
		return up && post.Tok == token.DEC || down && post.Tok == token.INC
	})
}

// definition2 is the call a variable came from, also when an error came with it.
func (u *unit) definition2(o types.Object) *ast.CallExpr {
	if o == nil {
		return nil
	}
	for _, id := range u.uses[o] {
		if a, ok := u.parent[id].(*ast.AssignStmt); ok && a.Tok == token.DEFINE && len(a.Rhs) == 1 && len(a.Lhs) > 0 && a.Lhs[0] == ast.Expr(id) {
			c, _ := a.Rhs[0].(*ast.CallExpr)
			return c
		}
	}
	return nil
}
