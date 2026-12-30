// Untrusted input followed, within a function, from where a request hands it over to where it
// would decide which file is opened, what command runs or what a query says.
package main

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"
)

// sources are what a client of a server chooses.
var sources = []string{
	"http.Request.FormValue", "http.Request.PostFormValue", "http.Request.PathValue",
	"http.Request.Referer", "http.Request.UserAgent", "mime/multipart.Part.FileName", "multipart.Part.FileName",
}

// Taint channels tracked independently by the forward CFG pass so a path cleaner
// (like filepath.Base) cannot sanitize SQL or command injection sinks (`G3`).
const (
	taintPath uint8 = 1 << iota
	taintSQL
	taintCmd
	taintRedirect
	taintArchive
	taintHTTP = taintPath | taintSQL | taintCmd | taintRedirect
)

// universalCleaners produce values (numbers/lengths) safe across all taint sinks.
var universalCleaners = []string{"strconv.", "len"}

// pathCleaners neutralize path traversal only; SQL/command/redirect taint persists.
var pathCleaners = []string{"path/filepath.Base", "filepath.Base", "path.Base", "regexp.QuoteMeta"}

// urlCleaners neutralize path and redirect injection only; SQL/command taint persists.
var urlCleaners = []string{"url.QueryEscape", "url.PathEscape"}

// sink is a call that must not be given untrusted text, in the arguments from `from` to `to`.
type sink struct {
	id, says string
	mask     uint8
	from, to int // to is exclusive; -1 for all the rest
	calls    []string
}

var sinks = []sink{
	{"untrusted-path", "a file is chosen by what a request says: `../` reaches anything", taintPath, 0, 1, []string{"os.Open", "os.OpenFile", "os.ReadFile", "os.Create", "os.Remove", "os.RemoveAll", "os.WriteFile", "os.ReadDir", "os.Mkdir", "os.MkdirAll"}},
	{"untrusted-path", "", taintPath, 2, 3, []string{"http.ServeFile"}},
	{"untrusted-command", "a command is built from what a request says", taintCmd, 0, -1, []string{"exec.Command"}},
	{"untrusted-command", "", taintCmd, 1, -1, []string{"exec.CommandContext"}},
	{"untrusted-query", "the text of a query is built from what a request says: pass it as a parameter", taintSQL, 0, 1, []string{"sql.DB.Query", "sql.DB.QueryRow", "sql.DB.Exec", "sql.Tx.Query", "sql.Tx.QueryRow", "sql.Tx.Exec", "sql.DB.Prepare"}},
	{"untrusted-query", "", taintSQL, 1, 2, []string{"sql.DB.QueryContext", "sql.DB.QueryRowContext", "sql.DB.ExecContext", "sql.Tx.QueryContext", "sql.Tx.QueryRowContext", "sql.Tx.ExecContext"}},
	{"untrusted-redirect", "http.Redirect target comes from request input: validate against an allowlist", taintRedirect, 2, 3, []string{"http.Redirect"}},
	{"zip-slip", "archive entry name reaches a filesystem operation without a containment check", taintArchive, 0, 1, []string{"os.Open", "os.OpenFile", "os.Create", "os.WriteFile", "os.Mkdir", "os.MkdirAll", "os.Remove", "os.RemoveAll"}},
}

// isField reports a selection of one of these fields, each written `package.Type.Field`.
func (u *unit) isField(s *ast.SelectorExpr, names ...string) bool {
	picked, ok := u.info.Selections[s]
	if !ok || picked.Kind() != types.FieldVal {
		return false
	}
	of := types.Unalias(picked.Recv())
	if p, ok := of.(*types.Pointer); ok {
		of = types.Unalias(p.Elem())
	}
	named, ok := of.(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return false
	}
	return slices.Contains(names, named.Obj().Pkg().Name()+"."+named.Obj().Name()+"."+picked.Obj().Name())
}

// requestURL reports the address a request came with: `r.URL`.
func (u *unit) requestURL(e ast.Expr) bool {
	s, ok := ast.Unparen(e).(*ast.SelectorExpr)
	return ok && u.isField(s, "http.Request.URL")
}

// taintPaths marks each sink that untrusted text (HTTP request or archive entry name) reaches on some path.
func (u *unit) taintPaths(g *graph) {
	// Fast pre-filter: skip forward taint analysis completely when the function calls no sink.
	hasSink := false
	for _, b := range g.blocks {
		for _, n := range b.nodes {
			each(n, func(m ast.Node) {
				if hasSink {
					return
				}
				c, ok := m.(*ast.CallExpr)
				if !ok {
					return
				}
				for _, s := range sinks {
					if u.named(c, s.calls...) {
						hasSink = true
						return
					}
				}
			})
			if hasSink {
				break
			}
		}
		if hasSink {
			break
		}
	}
	if !hasSink {
		return
	}
	// tainted returns the bitmask of taint channels flowing out of e.
	var tainted func(now facts, e ast.Expr) uint8
	tainted = func(now facts, e ast.Expr) uint8 {
		switch x := ast.Unparen(e).(type) {
		case *ast.Ident:
			o := u.object(x)
			if o != nil {
				return now[o]
			}
			return 0
		case *ast.BinaryExpr:
			if x.Op == token.ADD {
				return tainted(now, x.X) | tainted(now, x.Y)
			}
			return 0
		case *ast.IndexExpr:
			return tainted(now, x.X)
		case *ast.SliceExpr:
			return tainted(now, x.X)
		case *ast.SelectorExpr:
			// a request's address, host, headers and form are the client's; a URL or a header
			// the program made itself is not
			if u.isField(x, "http.Request.Host", "http.Request.RequestURI", "http.Request.Header", "http.Request.Form", "http.Request.PostForm") {
				return taintHTTP
			}
			if u.isField(x, "url.URL.Path", "url.URL.RawPath", "url.URL.RawQuery") && u.requestURL(x.X) {
				return taintHTTP
			}
			// archive entry names (zip.File.Name, tar.Header.Name) can contain `../` (zip-slip)
			if u.isField(x, "zip.File.Name", "tar.Header.Name") {
				return taintArchive
			}
			return tainted(now, x.X)
		case *ast.CallExpr:
			if u.named(x, sources...) {
				return taintHTTP
			}
			if u.named(x, universalCleaners...) {
				return 0
			}
			if u.named(x, pathCleaners...) {
				var mask uint8
				for _, a := range x.Args {
					mask |= tainted(now, a)
				}
				return mask &^ (taintPath | taintArchive)
			}
			if u.named(x, urlCleaners...) {
				var mask uint8
				for _, a := range x.Args {
					mask |= tainted(now, a)
				}
				return mask &^ (taintPath | taintRedirect)
			}
			// `r.URL.Query()`, and a `Get` from what is already the client's
			if method, ok := x.Fun.(*ast.SelectorExpr); ok {
				if u.named(x, "url.URL.Query") && u.requestURL(method.X) {
					return taintHTTP
				}
				if u.named(x, "url.Values.Get", "http.Header.Get") {
					return tainted(now, method.X)
				}
			}
			// a conversion, a formatting or a join carries what goes in to what comes out
			conversion := u.info.Types[x.Fun].IsType()
			if conversion || u.named(x, "fmt.Sprintf", "fmt.Sprint", "fmt.Sprintln", "strings.", "filepath.", "path/filepath.", "path.", "bytes.") {
				var mask uint8
				for _, a := range x.Args {
					mask |= tainted(now, a)
				}
				return mask
			}
		}
		return 0
	}
	set := func(now facts, to ast.Expr, mask uint8) {
		if o := u.local(to); o != nil {
			if mask != 0 {
				now[o] = mask
			} else {
				delete(now, o)
			}
		}
	}
	transfer := func(now facts, n ast.Node) {
		switch s := n.(type) {
		case *ast.AssignStmt:
			// Snapshot RHS taint masks before mutating `now` so parallel swaps
			// (`a, b = b, a`) preserve each operand's pre-assignment taint.
			var maskBuf [4]uint8
			masks := maskBuf[:0]
			for i, l := range s.Lhs {
				r := s.Rhs[min(i, len(s.Rhs)-1)]
				var mask uint8
				if len(s.Lhs) == len(s.Rhs) || i == 0 {
					mask = tainted(now, r)
				}
				if s.Tok == token.ADD_ASSIGN {
					mask |= tainted(now, l)
				}
				masks = append(masks, mask)
			}
			for i, l := range s.Lhs {
				set(now, l, masks[i])
			}
		case *ast.DeclStmt:
			if d, ok := s.Decl.(*ast.GenDecl); ok {
				for _, spec := range d.Specs {
					if v, ok := spec.(*ast.ValueSpec); ok {
						for i, name := range v.Names {
							if i < len(v.Values) {
								set(now, name, tainted(now, v.Values[i]))
							} else {
								set(now, name, 0)
							}
						}
					}
				}
			}
		}
	}
	// `filepath.IsLocal(p)` and `strings.HasPrefix(p, base)` clear path/archive
	// containment taint only — SQL/command taint remains intact (`G3`).
	refine := func(now facts, cond ast.Expr, truth bool) {
		if not, ok := ast.Unparen(cond).(*ast.UnaryExpr); ok && not.Op == token.NOT {
			cond, truth = not.X, !truth
		}
		if c, ok := ast.Unparen(cond).(*ast.CallExpr); ok && truth && len(c.Args) >= 1 {
			if strings.HasSuffix(u.name(c), "filepath.IsLocal") {
				if o := u.local(c.Args[0]); o != nil {
					now[o] &^= taintPath | taintArchive
					if now[o] == 0 {
						delete(now, o)
					}
				}
			} else if u.named(c, "strings.HasPrefix") && len(c.Args) == 2 {
				if o := u.local(c.Args[0]); o != nil {
					now[o] &^= taintPath | taintArchive | taintRedirect
					if now[o] == 0 {
						delete(now, o)
					}
				}
			}
		}
	}
	g.replay(g.forward(transfer, refine), func(now facts, n ast.Node) {
		each(n, func(m ast.Node) {
			c, ok := m.(*ast.CallExpr)
			if !ok {
				return
			}
			for _, s := range sinks {
				if !u.named(c, s.calls...) {
					continue
				}
				to := s.to
				if to < 0 {
					to = len(c.Args)
				}
				for i := s.from; i < min(to, len(c.Args)); i++ {
					if tainted(now, c.Args[i])&s.mask != 0 {
						u.mark(c, s.id)
					}
				}
			}
		})
		transfer(now, n)
	})
}

func init() {
	for _, s := range sinks {
		if s.says != "" {
			pathCheck("path", s.id, s.says)
		}
	}
}
