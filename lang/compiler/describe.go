// What the source says that Go cannot: written into the Go as `//ts:` directives, so that a
// program reading the syntax tree alone can rely on it. The format is in docs/go-output.md.
package main

import (
	"bytes"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// facts is what is known of each top-level Go name, and of the program as a whole.
type facts struct {
	whole []string            // lines before `package`
	names map[string][]string // by Go name
}

// promises holds for every program the compiler writes.
var promises = []string{
	"contract 1",
	"promise immutable: no value changes; a write in this file is to memory no other value can reach",
	"promise pure: a declaration marked pure acts on nothing, and its result depends on its arguments alone",
	"promise traps: integer overflow, division by zero and an index `at` cannot reach stop the program",
	"promise sealed: an interface with an is<Name> method is a union; its cases are all here, and a switch over them is complete",
	"promise shared: goroutines may share any value, since none of them changes it",
}

// describe gathers the facts of a program's declarations, after they have all been emitted.
func (e *emitter) describe() facts {
	f := facts{whole: slices.Clone(promises), names: map[string][]string{}}
	line := func(n *node) string {
		at, _, _ := strings.Cut(e.where(n.pos), ":")
		return at
	}
	flat := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	for _, s := range e.tree.root.kids {
		switch s.kind {
		case kTypeAlias:
			var name string
			for _, k := range s.kids {
				if k.kind == kIdentifier {
					name = k.text
					break
				}
			}
			from, said := "from "+line(s), "declared "+strings.TrimSuffix(strings.TrimPrefix(flat(e.sourceOf(s)), "export "), ";")
			switch u, rec := e.reg.unions[name], e.reg.records[name]; {
			case u != nil:
				var cases []string
				for _, v := range u.variants {
					tag := sanitizeDirective(v.tag)
					if u.nilLeaf {
						if v == u.emptyVar {
							cases = append(cases, tag+"=nil")
						} else {
							cases = append(cases, tag+"=*"+v.goName)
							f.names[v.goName] = []string{"case " + u.name + " " + tag}
						}
						continue
					}
					cases = append(cases, tag+"="+v.goName)
					f.names[v.goName] = []string{"case " + u.name + " " + tag}
				}
				lines := []string{from, said, "sum " + sanitizeDirective(u.disc()) + " " + strings.Join(cases, " ")}
				if len(u.loose) > 0 {
					lines = append(lines, "erased "+strings.Join(u.loose, " "))
				}
				f.names[u.name] = lines
			case rec != nil:
				lines := []string{from, said}
				if e.reg.boxed[rec.name] {
					lines = append(lines, "boxed: holds itself, so is a pointer to a struct not written after it is made")
					f.names[rec.name+box] = []string{"struct of " + rec.name}
				}
				f.names[rec.name] = lines
			default: // no Go type stands for it: said once, for those who read the signatures
				f.whole = append(f.whole, said)
			}
		case kVarStmt:
			d := s.child(kVarDeclList).child(kVarDecl)
			name, value := d.kids[0], d.kids[len(d.kids)-1]
			said := flat(e.typeString(e.typeOf(name).ID))
			lines := []string{"from " + line(s), "type " + said}
			result := said
			if at := e.env[name.text]; value.kind == kArrowFn && at != nil && at.K == tFunc && at.Ret != nil {
				if at.Ret.K != tIO && at.Ret.K != tSTM {
					lines = append(lines, "pure")
				}
				if hasAny(at) && len(parts(value).typeParams) > 0 {
					lines = append(lines, "erased "+strings.Join(parts(value).typeParams, " "))
				}
				result = ""
			}
			if result != "" {
				// C23: check resolved type too so aliased IO/STM constants (`export const main: Main`)
				// are NEVER mislabeled `//ts:pure`!
				resolved := e.checked(name)
				if resolved.K != tIO && resolved.K != tSTM && !strings.HasPrefix(result, "IO<") && !strings.HasPrefix(result, "STM<") && result != "Main" {
					lines = append(lines, "pure")
				}
			}
			f.names[ident(name.text)] = lines
		}
	}
	return f
}

var topDecl = regexp.MustCompile(`^(?:func|type|var|const) (\w+)`)

// topFunc finds a function of the written program, or a method: one of a dictionary's is the
// compiler's own, and ends what the line directive before it named.
var topFunc = regexp.MustCompile(`^func (\([^)]*\) )?(\w+)`)

// placed is where the function of this Go name was written: under its own name, or that of
// the function it is a copy of, or of the first of those it holds in one loop.
func placed(name string, at map[string]string) string {
	name = strings.TrimPrefix(name, "loop__")
	for {
		if place, ok := at[name]; ok {
			return place
		}
		cut := strings.LastIndex(name, "__")
		if cut < 0 {
			return ""
		}
		name = name[:cut]
	}
}

// made names the kinds of declaration the compiler writes for itself, by how they are named.
var made = []struct {
	name *regexp.Regexp
	kind string
}{
	{regexp.MustCompile(`^convert\d+__c$`), "converter: the same value in another shape"},
	{regexp.MustCompile(`^compare__`), "order of a type's values"},
	{regexp.MustCompile(`^show__`), "text of a type's values"},
	{regexp.MustCompile(`^schema\d+__d$`), "reader and writer of a type as JSON"},
}

// annotate writes the facts into the Go, each above the declaration it is about.
// positions says for each of the program's names where it was written, as "file:line". back
// turns a place in the joined program into one in the module it came from.
func positions(p *program, back func(string) string) map[string]string {
	at := map[string]string{}
	entry := filepath.Base(p.path)
	for _, s := range p.tree.root.kids {
		if s.kind != kVarStmt {
			continue
		}
		name := s.child(kVarDeclList).child(kVarDecl).kids[0]
		if name.kind != kIdentifier {
			continue
		}
		// "line:column" in the entry file, "file:line:column" in an imported one
		parts := strings.Split(back(p.where(s.pos)), ":")
		if len(parts) == 2 {
			parts = append([]string{entry}, parts...)
		}
		at[name.text] = parts[0] + ":" + parts[1]
	}
	return at
}

// annotate adds what is known of each declaration, and, for the program's functions, where
// they were written, for a failure to say.
func annotate(code []byte, f facts, at map[string]string) []byte {
	var out bytes.Buffer
	out.Grow(len(code) + len(code)/4)
	mapped := false // the last directive named a source file
	for line := range bytes.Lines(code) {
		if bytes.HasPrefix(line, []byte("package ")) {
			for _, fact := range f.whole {
				fmt.Fprintf(&out, "//ts:%s\n", sanitizeDirective(fact))
			}
			out.WriteByte('\n')
		}
		if m := topDecl.FindSubmatch(line); m != nil {
			name := string(m[1])
			lines := f.names[name]
			for _, k := range made {
				if lines == nil && k.name.MatchString(name) {
					lines = []string{"made " + k.kind, "pure"}
				}
			}
			for _, fact := range lines {
				fmt.Fprintf(&out, "//ts:%s\n", sanitizeDirective(fact))
			}
		}
		if m := topFunc.FindSubmatch(line); m != nil {
			// the line goes in the file's name: Go counts its own lines on from a directive
			name := string(m[2])
			if len(m[1]) > 0 {
				name = "" // a method: no name of the program's
			}
			if file, number, ok := strings.Cut(placed(name, at), ":"); ok {
				fmt.Fprintf(&out, "//line @/%s/%s:1\n", sanitizeDirective(number), sanitizeDirective(file))
				mapped = true
			} else if mapped {
				out.WriteString("//line go:1\n")
				mapped = false
			}
		}
		out.Write(line)
	}
	return out.Bytes()
}

// document adds human- and agent-readable contextual comments to generated Go without
// disturbing `//ts:` contract lines or `//line` directives attached to declarations.
func document(code []byte, counts map[string]int, idx *astIndex) []byte {
	var summary strings.Builder
	summary.WriteString("// Generated by TypeStrict (Stage 1: Go lowering; Stage 2: proof-based refinement; Stage 3: AST security gate).\n")
	if idx != nil {
		summary.WriteString(idx.summaryComment() + "\n")
	}
	if len(counts) > 0 {
		var keys []string
		for k, v := range counts {
			if v > 0 {
				keys = append(keys, k)
			}
		}
		slices.Sort(keys)
		if len(keys) > 0 {
			parts := make([]string, len(keys))
			for i, k := range keys {
				parts[i] = fmt.Sprintf("%s=%d", k, counts[k])
			}
			summary.WriteString("// Stage-2 proofs applied: " + strings.Join(parts, ", ") + "\n")
		}
	} else {
		summary.WriteString("// Stage-2 proofs applied: none (OPT=none or no rewrites needed)\n")
	}
	header := summary.String()
	var out bytes.Buffer
	out.Grow(len(code) + len(header) + 256)
	wroteSummary := false
	for line := range bytes.Lines(code) {
		out.Write(line)
		if !wroteSummary && bytes.HasPrefix(line, []byte("package ")) {
			out.WriteString("\n" + header)
			wroteSummary = true
			continue
		}
		trimmed := bytes.TrimSpace(line)
		switch {
		case bytes.Equal(trimmed, []byte("rt.Check(ctx__)")):
			out.WriteString("// [tco] cooperative cancellation poll at loop turn\n")
		case bytes.HasPrefix(trimmed, []byte("debug.SetMaxStack(")):
			out.WriteString("// [security] cap goroutine stack at 256 MiB against unbounded recursion\n")
		}
	}
	return out.Bytes()
}
