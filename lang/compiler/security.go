// Stage-3 unconditional security gate and lexer-aware sanitization helpers.
//
// Security architecture (P0-A / OPT-S5):
//  1. Input scanning (`scanTSCommentDirectives`, `scanUserInternalNames`, `stripTSComments`)
//     respects TypeScript strings, template literals (with nested `${...}`), and comments
//     instead of running raw regexes over source text (`C3`, `C6`, `C7`).
//  2. Codegen sentinel replacement (`replaceSentinels`) uses Go's own `go/scanner` so
//     placeholder tokens (`§zero§`, `§err§`, `§none§`, `§sep§`) are never substituted inside
//     user string literals, raw strings, or comments (`C8`).
//  3. Post-annotate AST gate (`verifyGeneratedGo`) parses the FINAL Go source after
//     Stage-1 emit, Stage-2 refine, `describe.annotate`, and `describe.document` — even
//     when `OPT=none` (`C1`–`C5`, `OPT-S5`) — enforcing:
//     - strict `allowedImports` whitelist (`"lang/rt"`, `"strings"`, `"runtime/debug"`)
//     - zero `//go:*` compiler directives (`//go:linkname`, `//go:embed`, `//go:cgo_*`, ...)
//     - zero `func init()` declarations in generated Go
//     - zero embedded newlines inside `//ts:` or `//line` comment directives
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// allowedFinalImports is the unconditional Go import whitelist enforced on every generated
// binary after annotation/documentation, regardless of `OPT` settings (`C5`, `OPT-S5`).
var allowedFinalImports = []string{`"lang/rt"`, `"strings"`, `"runtime/debug"`}

// verifyGeneratedGo parses the final emitted Go program (after `annotate()` and `document()`)
// and verifies every structural security invariant before passing code to Go build/output.
func verifyGeneratedGo(code []byte) error {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "main.go", code, parser.ParseComments)
	if err != nil {
		return fmt.Errorf("security gate: final generated Go failed to parse: %w", err)
	}
	// 1. Strict import whitelist (applies even when OPT=none).
	for _, imp := range file.Imports {
		if !slices.Contains(allowedFinalImports, imp.Path.Value) {
			return fmt.Errorf("security gate: generated Go imports disallowed package %s", imp.Path.Value)
		}
	}
	// 2. Ban every `//go:*` compiler directive and multiline injection inside `//ts:`/`//line`.
	for _, cg := range file.Comments {
		for _, c := range cg.List {
			t := strings.TrimSpace(c.Text)
			if strings.HasPrefix(t, "//go:") || strings.HasPrefix(t, "/*go:") {
				return fmt.Errorf("security gate: disallowed Go compiler directive %q in generated code", t)
			}
			if (strings.HasPrefix(t, "//ts:") || strings.HasPrefix(t, "//line ")) && strings.ContainsAny(t, "\r\n") {
				return fmt.Errorf("security gate: newline injected inside directive %q", t)
			}
		}
	}
	// 3. Ban all `func init()` declarations in generated code.
	for _, d := range file.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == "init" {
			return fmt.Errorf("security gate: unexpected `func init()` declaration in generated Go")
		}
	}
	return nil
}

// stripTSComments removes TypeScript `//` and `/* ... */` comments while strictly respecting
// single-quoted strings, double-quoted strings, and template literals (including nested `${...}`
// expressions). Replaces the raw regex in `program.sourceOf` that previously stripped `/*...*/`
// across string/template boundaries (`C3`).
func stripTSComments(src string) string {
	if strings.IndexByte(src, '/') < 0 {
		return src
	}
	var out strings.Builder
	out.Grow(len(src))
	n := len(src)
	var tplDepth []int // stack of `{` brace counts inside active `${...}` template expressions
	i := 0
	for i < n {
		c := src[i]
		// Closing `}` of a `${...}` interpolation resumes the enclosing template string.
		if c == '}' && len(tplDepth) > 0 {
			top := len(tplDepth) - 1
			if tplDepth[top] == 0 {
				tplDepth = tplDepth[:top]
				out.WriteByte('}')
				i++
				i = copyTemplateBody(src, i, &out, &tplDepth)
				continue
			}
			tplDepth[top]--
			out.WriteByte('}')
			i++
			continue
		}
		if c == '{' && len(tplDepth) > 0 {
			tplDepth[len(tplDepth)-1]++
			out.WriteByte('{')
			i++
			continue
		}
		// Single- or double-quoted string literal: copy verbatim.
		if c == '"' || c == '\'' {
			quote := c
			out.WriteByte(c)
			i++
			for i < n {
				ch := src[i]
				out.WriteByte(ch)
				i++
				if ch == '\\' && i < n {
					out.WriteByte(src[i])
					i++
					continue
				}
				if ch == quote {
					break
				}
			}
			continue
		}
		// Template literal: copy verbatim until unescaped `` ` `` or `${`.
		if c == '`' {
			out.WriteByte('`')
			i++
			i = copyTemplateBody(src, i, &out, &tplDepth)
			continue
		}
		// Line comment `//...` (preserve newline).
		if c == '/' && i+1 < n && src[i+1] == '/' {
			i += 2
			for i < n && src[i] != '\n' {
				i++
			}
			continue
		}
		// Block comment `/*...*/` (replace with space so adjacent tokens never fuse).
		if c == '/' && i+1 < n && src[i+1] == '*' {
			i += 2
			for i+1 < n && !(src[i] == '*' && src[i+1] == '/') {
				i++
			}
			if i+1 < n {
				i += 2
			} else {
				i = n
			}
			out.WriteByte(' ')
			continue
		}
		out.WriteByte(c)
		i++
	}
	return out.String()
}

func copyTemplateBody(src string, i int, out *strings.Builder, tplDepth *[]int) int {
	n := len(src)
	for i < n {
		ch := src[i]
		if ch == '\\' && i+1 < n {
			out.WriteByte(ch)
			out.WriteByte(src[i+1])
			i += 2
			continue
		}
		if ch == '`' {
			out.WriteByte('`')
			return i + 1
		}
		if ch == '$' && i+1 < n && src[i+1] == '{' {
			out.WriteString("${")
			*tplDepth = append(*tplDepth, 0)
			return i + 2
		}
		out.WriteByte(ch)
		i++
	}
	return i
}

var (
	refDirectiveRE = regexp.MustCompile(`(?i)^///\s*<(?:reference|amd-)\b`)
	tsDirectiveRE  = regexp.MustCompile(`@ts-`)
)

// scanTSCommentDirectives inspects ONLY real TypeScript comments (ignoring strings and
// templates) and rejects `@ts-*`, `///<reference ...>` (any whitespace), and `///<amd-...>` (`C7`).
func scanTSCommentDirectives(src string) []string {
	var errs []string
	seen := map[string]bool{}
	report := func(kind string) {
		if !seen[kind] {
			seen[kind] = true
			errs = append(errs, fmt.Sprintf("error: `%s` comments are not allowed: they switch the type checker off", kind))
		}
	}
	checkComment := func(comment string, isLine bool) {
		if tsDirectiveRE.MatchString(comment) {
			report("@ts-")
		}
		if isLine && refDirectiveRE.MatchString(strings.TrimLeft(comment, " \t")) {
			report("/// <reference")
		}
	}
	n := len(src)
	var tplDepth []int
	var discard strings.Builder
	i := 0
	for i < n {
		c := src[i]
		if c == '}' && len(tplDepth) > 0 {
			top := len(tplDepth) - 1
			if tplDepth[top] == 0 {
				tplDepth = tplDepth[:top]
				i++
				discard.Reset()
				i = copyTemplateBody(src, i, &discard, &tplDepth)
				continue
			}
			tplDepth[top]--
			i++
			continue
		}
		if c == '{' && len(tplDepth) > 0 {
			tplDepth[len(tplDepth)-1]++
			i++
			continue
		}
		if c == '"' || c == '\'' {
			quote := c
			i++
			for i < n {
				ch := src[i]
				i++
				if ch == '\\' && i < n {
					i++
					continue
				}
				if ch == quote {
					break
				}
			}
			continue
		}
		if c == '`' {
			i++
			discard.Reset()
			i = copyTemplateBody(src, i, &discard, &tplDepth)
			continue
		}
		if c == '/' && i+1 < n && src[i+1] == '/' {
			start := i
			i += 2
			for i < n && src[i] != '\n' {
				i++
			}
			checkComment(src[start:i], true)
			continue
		}
		if c == '/' && i+1 < n && src[i+1] == '*' {
			start := i
			i += 2
			for i+1 < n && !(src[i] == '*' && src[i+1] == '/') {
				i++
			}
			if i+1 < n {
				i += 2
			} else {
				i = n
			}
			checkComment(src[start:i], false)
			continue
		}
		i++
	}
	return errs
}

// reservedInternalIdents are compiler-internal helper identifiers that user TypeScript
// source must never write directly (`C6`), scanned on raw pre-rewrite user source.
var reservedInternalIdents = map[string]bool{
	"__c": true, "__regex": true, "__n": true, "__i": true,
	"__io": true, "__result": true, "__option": true, "__transaction": true,
	"__match": true, "__choose": true, "__same": true, "__flat": true, "__": true,
}

// scanUserInternalNames scans raw (pre-rewrite, non-bundled) TypeScript source outside
// strings, templates, and comments and rejects any user-authored compiler-internal `__*`
// identifier such as `__c(...)` or `__regex(...)` (`C6`).
func scanUserInternalNames(src string) []string {
	stripped := stripTSComments(src)
	var errs []string
	seen := map[string]bool{}
	n := len(stripped)
	var tplDepth []int
	var discard strings.Builder
	isIdentStart := func(b byte) bool { return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || b == '_' || b == '$' }
	isIdentCont := func(b byte) bool { return isIdentStart(b) || (b >= '0' && b <= '9') }
	i := 0
	for i < n {
		c := stripped[i]
		if c == '}' && len(tplDepth) > 0 {
			top := len(tplDepth) - 1
			if tplDepth[top] == 0 {
				tplDepth = tplDepth[:top]
				i++
				discard.Reset()
				i = copyTemplateBody(stripped, i, &discard, &tplDepth)
				continue
			}
			tplDepth[top]--
			i++
			continue
		}
		if c == '{' && len(tplDepth) > 0 {
			tplDepth[len(tplDepth)-1]++
			i++
			continue
		}
		if c == '"' || c == '\'' {
			q := c
			i++
			for i < n {
				ch := stripped[i]
				i++
				if ch == '\\' && i < n {
					i++
					continue
				}
				if ch == q {
					break
				}
			}
			continue
		}
		if c == '`' {
			i++
			discard.Reset()
			i = copyTemplateBody(stripped, i, &discard, &tplDepth)
			continue
		}
		if isIdentStart(c) {
			start := i
			i++
			for i < n && isIdentCont(stripped[i]) {
				i++
			}
			name := stripped[start:i]
			if reservedInternalIdents[name] && !seen[name] {
				seen[name] = true
				errs = append(errs, fmt.Sprintf("error: a name holds letters, digits and single underscores, not `%s`", name))
			}
			continue
		}
		i++
	}
	return errs
}

// replaceSentinels replaces codegen sentinel tokens (`§zero§`, `§err§`, `§none§`, `§sep§`)
// in a generated Go fragment ONLY outside Go string, raw-string, rune, and comment literals.
// Uses Go's stdlib `go/scanner` so user string literals like `"§zero§"` are never corrupted (`C8`).
func replaceSentinels(goCode string, repl map[string]string) string {
	if !strings.Contains(goCode, "§") {
		return goCode
	}
	// Walk using go/scanner to skip string, char, and comment literals cleanly.
	fset := token.NewFileSet()
	src := []byte(goCode)
	file := fset.AddFile("", fset.Base(), len(src))
	var s scanner.Scanner
	s.Init(file, src, nil, scanner.ScanComments)

	type span struct{ from, to int }
	var protected []span
	for {
		pos, tok, lit := s.Scan()
		if tok == token.EOF {
			break
		}
		if tok == token.STRING || tok == token.CHAR || tok == token.COMMENT {
			off := file.Offset(pos)
			protected = append(protected, span{off, off + len(lit)})
		}
	}

	var out strings.Builder
	out.Grow(len(goCode) + 32)
	pIdx := 0
	i := 0
	for i < len(goCode) {
		for pIdx < len(protected) && protected[pIdx].to <= i {
			pIdx++
		}
		if pIdx < len(protected) && i >= protected[pIdx].from && i < protected[pIdx].to {
			out.WriteString(goCode[i:protected[pIdx].to])
			i = protected[pIdx].to
			continue
		}
		if strings.HasPrefix(goCode[i:], "§") {
			matched := false
			for k, v := range repl {
				if strings.HasPrefix(goCode[i:], k) {
					out.WriteString(v)
					i += len(k)
					matched = true
					break
				}
			}
			if matched {
				continue
			}
		}
		out.WriteByte(goCode[i])
		i++
	}
	return out.String()
}

// sanitizeDirective escapes control/newline characters so untrusted strings (union tags,
// discriminants, imported filenames) can never break out of `//ts:` or `//line` comments (`C1`, `C4`).
func sanitizeDirective(s string) string {
	if !strings.ContainsAny(s, "\r\n") {
		return s
	}
	return strings.NewReplacer("\r", `\r`, "\n", `\n`).Replace(s)
}

var routeParamRE = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// validRouteParam reports whether a route `:param` name is a safe identifier (`C4`).
func validRouteParam(name string) bool {
	return routeParamRE.MatchString(name) && !strings.Contains(name, "__")
}

// structTag emits a safe Go struct tag literal for JSON field `name` without raw backtick
// breakout (`C2`): always valid Go syntax even if `name` contains backticks, quotes, or newlines.
func structTag(name string) string {
	return strconv.Quote("json:" + strconv.Quote(name))
}

// isNumericPattern reports whether text is a strictly valid signed/unsigned numeric literal
// (int, hex, octal, binary, or decimal/scientific float) safe to splice into Go (`C3`).
var numericPatternRE = regexp.MustCompile(`^-?(?:0[xX][0-9a-fA-F_]+|0[bB][01_]+|0[oO][0-7_]+|[0-9][0-9_]*(?:\.[0-9_]+)?(?:[eE][+-]?[0-9_]+)?)$`)

func isNumericPattern(text string) bool {
	return numericPatternRE.MatchString(text)
}
