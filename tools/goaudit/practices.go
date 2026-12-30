// Checks for widely repeated practice that no other group covers.
package main

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strconv"
	"strings"
)

// imports reports an import of one of the paths.
func imports(s *ast.ImportSpec, paths ...string) bool {
	got, _ := strconv.Unquote(s.Path.Value)
	for _, p := range paths {
		if got == p {
			return true
		}
	}
	return false
}

// constantSign is the sign of a constant argument; ok only where there is one.
func (u *unit) constantSign(e ast.Expr) (sign int, ok bool) {
	v := u.value(e)
	if v == nil || v.Kind() != constant.Int {
		return 0, false
	}
	return constant.Sign(v), true
}

// handlesRequests reports code inside a function that is given an HTTP request.
func (u *unit) handlesRequests(n ast.Node) bool {
	for p := u.parent[n]; p != nil; p = u.parent[p] {
		var params *ast.FieldList
		switch f := p.(type) {
		case *ast.FuncDecl:
			params = f.Type.Params
		case *ast.FuncLit:
			params = f.Type.Params
		default:
			continue
		}
		for _, field := range params.List {
			if t := u.typeOf(field.Type); t != nil && typeName(t) == "http.Request" {
				return true
			}
		}
	}
	return false
}

// onlySignals reports a channel of booleans that is only ever sent `true`: its arrival is all
// that is said.
func (u *unit) onlySignals(a *ast.AssignStmt) bool {
	if len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return false
	}
	call, ok := a.Rhs[0].(*ast.CallExpr)
	if !ok || !u.named(call, "make") {
		return false
	}
	c, ok := u.typeOf(call).Underlying().(*types.Chan)
	if !ok || !types.Identical(c.Elem(), types.Typ[types.Bool]) {
		return false
	}
	channel, f := u.object(a.Lhs[0]), u.function(a)
	if channel == nil || f == nil {
		return false
	}
	sent, other := 0, false
	ast.Inspect(f, func(n ast.Node) bool {
		if s, ok := n.(*ast.SendStmt); ok && u.object(s.Chan) == channel {
			sent++
			v := u.value(s.Value)
			other = other || v == nil || !constant.BoolVal(v)
		}
		// handed on, stored or returned, it may be sent to from elsewhere
		if id, ok := n.(*ast.Ident); ok && u.info.Uses[id] == channel && !u.onlyUsed(id) {
			other = true
		}
		return true
	})
	return sent > 0 && !other
}

// onlyUsed reports a channel's name where it is sent to, received from, ranged over or closed.
func (u *unit) onlyUsed(id *ast.Ident) bool {
	switch p := u.parent[id].(type) {
	case *ast.SendStmt:
		return p.Chan == id
	case *ast.UnaryExpr:
		return p.Op == token.ARROW
	case *ast.RangeStmt:
		return p.X == id
	case *ast.CallExpr:
		return u.named(p, "close", "len", "cap")
	}
	return false
}

// has reports a type, or a pointer to it, with a method of the name.
func has(t types.Type, method string) bool {
	if t == nil {
		return false
	}
	found, _, _ := types.LookupFieldOrMethod(t, true, nil, method)
	_, ok := found.(*types.Func)
	return ok
}

// readWhole reports a variable that `io.ReadAll` filled in the same function.
func (u *unit) readWhole(at ast.Node, data ast.Expr) bool {
	o, f := u.object(data), u.function(at)
	return o != nil && f != nil && contains(f, func(n ast.Node) bool {
		a, ok := n.(*ast.AssignStmt)
		if !ok || len(a.Rhs) != 1 || u.object(a.Lhs[0]) != o {
			return false
		}
		c, ok := a.Rhs[0].(*ast.CallExpr)
		return ok && u.named(c, "io.ReadAll")
	})
}

// lockedMethod is the name a statement calls on a mutex, and the mutex, if it is such a call.
func (u *unit) lockedMethod(s ast.Stmt) (method, mutex string) {
	e, ok := s.(*ast.ExprStmt)
	if !ok {
		return "", ""
	}
	c, ok := e.X.(*ast.CallExpr)
	if !ok || !u.named(c, "sync.Mutex.Lock", "sync.Mutex.Unlock") {
		return "", ""
	}
	f, ok := c.Fun.(*ast.SelectorExpr)
	if !ok {
		return "", ""
	}
	return f.Sel.Name, text(f.X)
}

func init() {
	on("memory", "finalizer", "a finalizer runs late or never and holds its object a round longer: close explicitly, or runtime.AddCleanup", func(u *unit, c *ast.CallExpr) bool {
		return u.named(c, "runtime.SetFinalizer")
	})
	on("memory", "collector-off", "the collector is switched off: memory grows until it is switched on again", func(u *unit, c *ast.CallExpr) bool {
		if !u.named(c, "debug.SetGCPercent") || len(c.Args) != 1 {
			return false
		}
		sign, ok := u.constantSign(c.Args[0])
		return ok && sign < 0
	})
	on("hazard", "linkname", "go:linkname reaches into another package's insides, which any release may change", func(u *unit, d ast.Decl) bool {
		var doc *ast.CommentGroup
		switch x := d.(type) {
		case *ast.FuncDecl:
			doc = x.Doc
		case *ast.GenDecl:
			doc = x.Doc
		}
		return doc != nil && slices.ContainsFunc(doc.List, func(c *ast.Comment) bool { return strings.HasPrefix(c.Text, "//go:linkname ") })
	})
	on("shape", "ioutil", "io/ioutil is deprecated: io and os have what it did, and os.ReadDir does not stat every file", func(u *unit, s *ast.ImportSpec) bool {
		return imports(s, "io/ioutil")
	})
	on("hazard", "broken-cipher", "DES and RC4 are broken, and have no hardware support: AES-GCM or ChaCha20", func(u *unit, s *ast.ImportSpec) bool {
		return imports(s, "crypto/des", "crypto/rc4")
	})
	on("hazard", "processors-fixed", "a fixed GOMAXPROCS overrides what the runtime reads from the machine and its limits", func(u *unit, c *ast.CallExpr) bool {
		if !u.named(c, "runtime.GOMAXPROCS") || len(c.Args) != 1 {
			return false
		}
		sign, ok := u.constantSign(c.Args[0])
		return ok && sign > 0
	})
	inLoopCall("stat-in-loop", "a system call each turn to ask about a file: where they share a folder, read it once", "os.Stat", "os.Lstat")
	on("loop", "cipher-in-loop", "setting up a cipher or MAC costs far more than using it: make it once for the key", func(u *unit, c *ast.CallExpr) bool {
		l := u.loop(c)
		// a key that differs each turn needs a set-up each turn
		return l != nil && u.named(c, "aes.NewCipher", "cipher.NewGCM", "cipher.NewGCMWithRandomNonce", "hmac.New") &&
			!slices.ContainsFunc(c.Args, func(a ast.Expr) bool { return !u.invariant(a, l) })
	})
	on("loop", "copy-buffer-per-turn", "io.Copy makes a 32 kB buffer each call when neither side copies itself: io.CopyBuffer", func(u *unit, c *ast.CallExpr) bool {
		return u.inLoop(c) && u.named(c, "io.Copy") && len(c.Args) == 2 && !has(u.typeOf(c.Args[0]), "ReadFrom") && !has(u.typeOf(c.Args[1]), "WriteTo")
	})
	on("memory", "client-per-request", "a client made for each request keeps no connection to reuse", func(u *unit, l *ast.CompositeLit) bool {
		t := u.typeOf(l)
		return t != nil && typeName(t) == "http.Client" && len(l.Elts) == 0 && (u.inLoop(l) || u.handlesRequests(l))
	})
	on("loop", "map-copy-by-hand", "a map copied entry by entry: maps.Copy or maps.Clone", func(u *unit, r *ast.RangeStmt) bool {
		if r.Key == nil || r.Value == nil || len(r.Body.List) != 1 {
			return false
		}
		if _, ok := u.typeOf(r.X).Underlying().(*types.Map); !ok {
			return false
		}
		a, ok := r.Body.List[0].(*ast.AssignStmt)
		if !ok || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			return false
		}
		to, ok := a.Lhs[0].(*ast.IndexExpr)
		if !ok {
			return false
		}
		_, intoMap := u.typeOf(to.X).Underlying().(*types.Map)
		return intoMap && u.object(to.Index) == u.object(r.Key) && u.object(a.Rhs[0]) == u.object(r.Value)
	})
	on("shape", "mutex-for-one-count", "every use of this lock is one addition: an atomic counter does it without one", func(u *unit, b *ast.BlockStmt) bool {
		for i := range b.List {
			if mutex, ok := u.countsUnderLock(b.List, i); ok && u.onlyCounts(mutex) {
				return true
			}
		}
		return false
	})
	on("shape", "once-by-flag", "a flag that lets setup run once is a race, or a lock on every call: sync.Once", func(u *unit, s *ast.IfStmt) bool {
		not, ok := s.Cond.(*ast.UnaryExpr)
		if !ok || not.Op != token.NOT || s.Else != nil {
			return false
		}
		flag, ok := u.object(not.X).(*types.Var)
		if !ok || flag.Parent() == nil || flag.Parent() != flag.Pkg().Scope() {
			return false
		}
		return contains(s.Body, func(n ast.Node) bool {
			a, ok := n.(*ast.AssignStmt)
			return ok && len(a.Lhs) == 1 && len(a.Rhs) == 1 && u.object(a.Lhs[0]) == flag && text(a.Rhs[0]) == "true"
		})
	})
	on("hazard", "narrow-loop-counter", "the counter is narrower than its limit: it wraps before reaching it, or the limit is cut short", func(u *unit, f *ast.ForStmt) bool {
		init, ok := f.Init.(*ast.AssignStmt)
		limit, compared := f.Cond.(*ast.BinaryExpr)
		if !ok || !compared || init.Tok != token.DEFINE {
			return false
		}
		counter := u.object(init.Lhs[0])
		// widened is what a conversion was made of, where it went to a type of another width
		widened := func(e ast.Expr) (from ast.Expr, was, is int64) {
			c, ok := ast.Unparen(e).(*ast.CallExpr)
			if !ok || len(c.Args) != 1 || !u.info.Types[c.Fun].IsType() || u.value(c) != nil {
				return nil, 0, 0
			}
			return c.Args[0], size(u.typeOf(c.Args[0])), size(u.typeOf(c))
		}
		if from, was, is := widened(limit.X); from != nil && u.object(from) == counter && is > was {
			return u.value(limit.Y) == nil
		}
		from, was, is := widened(limit.Y)
		// a wider counter is passed only past two billion, which an index type converting a length
		// is not expected to reach
		return from != nil && is < was && is <= 2 && u.object(limit.X) == counter
	})
	on("shape", "bool-signal-channel", "only `true` is ever sent: a chan struct{} says that arriving is the message", func(u *unit, a *ast.AssignStmt) bool {
		return u.onlySignals(a)
	})
	on("memory", "decode-after-read-all", "the whole input is held, then decoded: a json.Decoder reads it as it comes", func(u *unit, c *ast.CallExpr) bool {
		return u.named(c, "json.Unmarshal") && len(c.Args) == 2 && u.readWhole(c, c.Args[0])
	})
}

// countsUnderLock reports a lock, one addition to an integer, and the unlock, starting at the
// i-th statement, and which mutex it is.
func (u *unit) countsUnderLock(list []ast.Stmt, i int) (mutex string, ok bool) {
	if i+2 >= len(list) {
		return "", false
	}
	first, mutex := u.lockedMethod(list[i])
	last, same := u.lockedMethod(list[i+2])
	if first != "Lock" || last != "Unlock" || mutex != same {
		return "", false
	}
	var counted ast.Expr
	switch s := list[i+1].(type) {
	case *ast.IncDecStmt:
		counted = s.X
	case *ast.AssignStmt:
		if s.Tok == token.ADD_ASSIGN && u.value(s.Rhs[0]) != nil {
			counted = s.Lhs[0]
		}
	}
	if counted == nil {
		return "", false
	}
	t, basic := u.typeOf(counted).Underlying().(*types.Basic)
	return mutex, basic && t.Info()&types.IsInteger != 0
}

// onlyCounts reports a mutex, by how it is written, that is never locked for anything but one
// addition in this package: otherwise it guards something that must change together with it.
func (u *unit) onlyCounts(mutex string) bool {
	locks, counts := 0, 0
	for _, f := range u.files {
		ast.Inspect(f, func(n ast.Node) bool {
			b, ok := n.(*ast.BlockStmt)
			if !ok {
				return true
			}
			for i, s := range b.List {
				if method, m := u.lockedMethod(s); method == "Lock" && m == mutex {
					locks++
					if _, one := u.countsUnderLock(b.List, i); one {
						counts++
					}
				}
			}
			return true
		})
	}
	return locks == counts
}
