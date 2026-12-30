// Modules. tsc checks the files as written, so what a module does not export cannot be named
// outside it: that is the whole of the abstraction. What is left is to make one program of
// them: each module's top-level names are moved apart, its imports are replaced by the names
// they stand for, and the modules are joined in the order they depend on each other.
package main

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

const (
	kImportDecl      = 273
	kImportClause    = 274
	kNamespaceImport = 275
	kNamedImports    = 276
	kImportSpecifier = 277
	kQualifiedName   = 167
	kTypeQuery       = 187
	kTypeParam       = 169
)

// imported matches a name that came from an imported file: the prefix that keeps them apart.
var imported = regexp.MustCompile(`^m\d+__`)

// module is one imported file and the prefix that keeps its names apart.
type module struct {
	path      string
	view      *program // the same checker, looking at this file
	prefix    string   // "" for the program's own file
	values    map[string]bool
	types     map[string]bool
	imports   []*node
	line      int // where it starts in the bundle
	lineCount int
}

// bundler joins a program and its imports into one file, so one pass can optimise across modules.
type bundler struct {
	libraries map[string][]string // the names each takes, by library
	p         *program
	done      map[string]*module
	active    map[string]bool
	order     []*module
	errors    []string
}

// imports reports whether a program needs bundling at all.
func imports(p *program) bool {
	return slices.ContainsFunc(p.tree.root.kids, func(s *node) bool { return s.kind == kImportDecl && !fromLibrary(s) })
}

// moved is the form of a module's name in the bundle; a program's own names cannot hold `__`.
var moved = regexp.MustCompile(`\bm\d+__`)

// fail records an import error at its place in the importing file.
func (b *bundler) fail(m *module, n *node, format string, args ...any) {
	b.errors = append(b.errors, fmt.Sprintf("%s:%s error: %s", beside(b.p.path, m.path), m.view.where(n.pos), fmt.Sprintf(format, args...)))
}

// load reads one module and, first, everything it imports.
func (b *bundler) load(path string) *module {
	if m := b.done[path]; m != nil {
		return m
	}
	b.active[path] = true
	defer delete(b.active, path)
	src, err := os.ReadFile(path)
	check(err)
	view := *b.p
	view.path, view.text, view.source = path, string(src), toUnits(string(src))
	view.tree = b.p.parsed(path)
	view.types = map[int]tsType{}
	m := &module{path: path, view: &view, values: map[string]bool{}, types: map[string]bool{}}
	for _, s := range view.tree.root.kids {
		switch s.kind {
		case kVarStmt:
			if name := s.child(kVarDeclList).child(kVarDecl).kids[0]; name.kind == kIdentifier {
				m.values[name.text] = true
			}
		case kTypeAlias, kInterface:
			m.types[s.child(kIdentifier).text] = true
		case kImportDecl:
			m.imports = append(m.imports, s)
			if fromLibrary(s) {
				b.use(s)
				continue
			}
			from := s.kids[len(s.kids)-1].text
			target := filepath.Join(filepath.Dir(path), from)
			if !strings.HasSuffix(target, ".ts") {
				target += ".ts"
			}
			switch {
			case !strings.HasPrefix(from, "./") && !strings.HasPrefix(from, "../"):
				b.fail(m, s, "only your own files are imported, as `./name`")
			case b.active[target]:
				b.fail(m, s, "modules cannot import each other in a circle")
			default:
				b.load(target)
			}
		}
	}
	if len(b.active) > 1 { // every file but the one that was compiled
		m.prefix = fmt.Sprintf("m%d__", len(b.done)+1)
	}
	b.done[path] = m
	b.order = append(b.order, m)
	return m
}

// edit replaces a range of source text while modules are joined.
type edit struct {
	from, to int // UTF-16 units
	text     string
}

// rewrite gives the text of a module as it reads inside the bundle.
func (b *bundler) rewrite(m *module) string {
	values, types, spaces := map[string]string{}, map[string]string{}, map[string]*module{}
	for name := range m.values {
		values[name] = m.prefix + name
	}
	for name := range m.types {
		types[name] = m.prefix + name
	}
	var edits []edit
	for _, s := range m.imports {
		edits = append(edits, edit{s.pos, s.end, strings.Repeat("\n", strings.Count(fromUnits(m.view.source[s.pos:s.end]), "\n"))})
		if fromLibrary(s) {
			continue // written once, at the head of the bundle
		}
		target := filepath.Join(filepath.Dir(m.path), s.kids[len(s.kids)-1].text)
		if !strings.HasSuffix(target, ".ts") {
			target += ".ts"
		}
		from, clause := b.done[target], s.child(kImportClause)
		if from == nil || clause == nil {
			b.fail(m, s, "write `import { a, B } from \"./file\"` or `import * as M from \"./file\"`")
			continue
		}
		for _, k := range clause.kids {
			switch k.kind {
			case kNamespaceImport:
				spaces[k.child(kIdentifier).text] = from
			case kNamedImports:
				for _, spec := range k.kids {
					ids := slices.DeleteFunc(slices.Clone(spec.kids), func(n *node) bool { return n.kind != kIdentifier })
					local, name := ids[len(ids)-1].text, ids[0].text
					if from.values[name] {
						values[local] = from.prefix + name
					}
					if from.types[name] {
						types[local] = from.prefix + name
					}
				}
			default:
				b.fail(m, k, "there are no default imports")
			}
		}
	}
	// replace writes text in place of an identifier or a dotted name.
	replace := func(n *node, text string) {
		start := n.end - len(toUnits(m.view.sourceOf(n)))
		edits = append(edits, edit{start, n.end, text})
	}
	var walk func(n *node, inType bool, shadowed map[string]bool)
	walk = func(n *node, inType bool, shadowed map[string]bool) {
		if n.kind == kImportDecl {
			return
		}
		if slices.Contains(typeNodes, n.kind) {
			inType = n.kind != kTypeQuery
		}
		// names bound here hide the module's names below
		inner := shadowed
		hide := func(name string) {
			if len(inner) == len(shadowed) {
				inner = map[string]bool{}
				for k := range shadowed {
					inner[k] = true
				}
			}
			inner[name] = true
		}
		var bound func(pattern *node)
		bound = func(pattern *node) {
			if pattern.kind == kIdentifier {
				hide(pattern.text)
				return
			}
			for _, el := range pattern.kids {
				// C14.4: guard len(el.kids) > 0 for omitted tuple destructuring `const [, y] = p`.
				if el.kind == kBinding && len(el.kids) > 0 {
					bound(el.kids[len(el.kids)-1])
				}
			}
		}
		for _, k := range n.kids {
			switch k.kind {
			case kParameter:
				bound(k.kids[0])
			case kTypeParam:
				hide("type " + k.kids[0].text)
			}
		}
		if n.kind == kBlock {
			for _, s := range n.kids {
				if s.kind == kVarStmt {
					bound(s.child(kVarDeclList).child(kVarDecl).kids[0])
				}
			}
		}
		shadowed = inner
		switch n.kind {
		case kIdentifier:
			up := n.parent
			names, key := values, n.text
			if inType {
				names, key = types, "type "+n.text
			}
			switch {
			case up.kind == kPropAccess && up.kids[1] == n, up.kind == kPropAssign && up.kids[0] == n,
				up.kind == kPropertySig && up.kids[len(up.kids)-1] != n, up.kind == kParameter, up.kind == kBinding, up.kind == kTypeParam:
				return // a name of something else
			}
			if up.kind == kTypeAlias || up.kind == kInterface {
				names, key = types, ""
			}
			if up.kind == kVarDecl && up.kids[0] == n {
				names = values
			}
			to, found := names[n.text]
			if !found || shadowed[key] || to == n.text {
				return
			}
			if up.kind == kShorthand {
				replace(n, n.text+": "+to)
				return
			}
			replace(n, to)
			return
		case kPropAccess, kQualifiedName:
			head, member := n.kids[0], n.kids[1]
			if from := spaces[head.text]; head.kind == kIdentifier && from != nil && !shadowed[head.text] {
				start := head.end - len(toUnits(head.text))
				edits = append(edits, edit{start, member.end, from.prefix + member.text})
				return
			}
		}
		for _, k := range n.kids {
			walk(k, inType, shadowed)
		}
	}
	for _, s := range m.view.tree.root.kids {
		walk(s, false, map[string]bool{})
	}
	sort.Slice(edits, func(i, j int) bool { return edits[i].from < edits[j].from })
	var out []uint16
	at := 0
	for _, e := range edits {
		out = append(out, m.view.source[at:e.from]...)
		out = append(out, toUnits(e.text)...)
		at = e.to
	}
	return fromUnits(append(out, m.view.source[at:]...))
}

// beside names a file as seen from the folder of the program that was compiled.
func beside(entry, path string) string {
	if name, err := filepath.Rel(filepath.Dir(entry), path); err == nil {
		return name
	}
	return path
}

// forbiddenImports applies the rules that need no types to every file the program imports.
func forbiddenImports(root string, p *program) (errors []string) {
	seen := map[string]bool{p.path: true}
	var visit func(path string, tree *node)
	visit = func(path string, tree *node) {
		for _, s := range tree.kids {
			if s.kind != kImportDecl {
				continue
			}
			target := filepath.Join(filepath.Dir(path), s.kids[len(s.kids)-1].text)
			if !strings.HasSuffix(target, ".ts") {
				target += ".ts"
			}
			src, err := os.ReadFile(target)
			if err != nil || seen[target] { // tsc says what cannot be found
				continue
			}
			seen[target] = true
			view := *p
			view.path, view.text, view.source = target, string(src), toUnits(string(src))
			view.tree = p.parsed(target)
			if view.tree.root == nil {
				continue
			}
			for _, e := range forbidden(root, &view) {
				errors = append(errors, beside(p.path, target)+":"+e)
			}
			visit(target, view.tree.root)
		}
	}
	visit(p.path, p.tree.root)
	return errors
}

// bundle checks each module against the syntax rules and writes them as one program. It
// returns the file written and a function that puts a message back in terms of the files.
func bundle(p *program) (*bundler, string, func(string) string, func()) {
	b := &bundler{p: p, done: map[string]*module{}, active: map[string]bool{}}
	b.load(p.path)
	nothing := func() {}
	if len(b.errors) > 0 {
		return b, "", nil, nothing
	}
	var whole strings.Builder
	whole.WriteString(b.header())
	line := 1 + strings.Count(whole.String(), "\n")
	for _, m := range b.order {
		text := b.rewrite(m)
		if !strings.HasSuffix(text, "\n") {
			text += "\n"
		}
		m.line, m.lineCount = line, strings.Count(text, "\n")
		line += m.lineCount
		whole.WriteString(text)
	}
	if len(b.errors) > 0 {
		return b, "", nil, nothing
	}
	dir, err := os.MkdirTemp("", "lang-bundle-")
	check(err)
	file := filepath.Join(dir, filepath.Base(p.path))
	check(os.WriteFile(file, []byte(whole.String()), 0o644))
	position := regexp.MustCompile(`(^|: )(\d+):(\d+)`)
	back := func(message string) string {
		message = moved.ReplaceAllString(message, "")
		return position.ReplaceAllStringFunc(message, func(at string) string {
			groups := position.FindStringSubmatch(at)
			before, part := groups[1], []string{"", groups[2], groups[3]}
			n, _ := strconv.Atoi(part[1])
			for _, m := range b.order {
				if n >= m.line && n < m.line+m.lineCount && m.prefix != "" {
					return fmt.Sprintf("%s%s:%d:%s", before, beside(p.path, m.path), n-m.line+1, part[2])
				} else if n >= m.line && n < m.line+m.lineCount {
					return fmt.Sprintf("%s%d:%s", before, n-m.line+1, part[2])
				}
			}
			return at
		})
	}
	return b, file, back, func() { os.RemoveAll(dir) }
}

// rules applies what needs no joining to each module, on the trees as the check of the modules
// left them: an operator on integers is by then a call, and only a float's is still written.
func (b *bundler) rules(root string, checked *program) (errors []string) {
	for _, m := range b.order {
		view := *m.view
		view.snapshot, view.project = checked.snapshot, checked.project
		view.tree = checked.parsed(m.path)
		view.types = map[int]tsType{}
		c := &ruleChecker{program: &view, reserved: reservedNames(root)}
		c.directives()
		c.syntax(view.tree.root)
		for _, e := range c.errors {
			errors = append(errors, beside(checked.path, m.path)+":"+e)
		}
	}
	return errors
}

// use notes the names a module takes from a library.
func (b *bundler) use(s *node) {
	from := s.kids[len(s.kids)-1].text
	var names func(n *node)
	names = func(n *node) {
		if n.kind == kImportSpecifier {
			if b.libraries == nil {
				b.libraries = map[string][]string{}
			}
			if name := n.child(kIdentifier).text; !slices.Contains(b.libraries[from], name) {
				b.libraries[from] = append(b.libraries[from], name)
			}
			return
		}
		for _, k := range n.kids {
			names(k)
		}
	}
	names(s)
}

// header imports for the whole bundle what its modules import from libraries.
func (b *bundler) header() string {
	var out strings.Builder
	for _, from := range slices.Sorted(maps.Keys(b.libraries)) {
		fmt.Fprintf(&out, "import { %s } from %q;\n", strings.Join(b.libraries[from], ", "), from)
	}
	return out.String()
}
