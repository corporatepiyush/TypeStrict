// A checked TypeScript program: our prelude plus one user file, no other library.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// program is one loaded project: its source, syntax tree and the checker that answers for it.
type program struct {
	*client
	facts    facts     // gathered while emitting, written into the Go at the end
	index    *astIndex // whole-program AST knowledge graph (built once on demand)
	source   []uint16  // positions on the wire count UTF-16 code units
	text     string
	path     string
	snapshot int
	project  any
	tree     tree
	shifts   map[string]shift // for each file the checker read changed
	types    map[int]tsType
	texts    map[[2]int]string // a type's text, by id and flags
	unions   map[int][]tsType  // a union's branches, by id: asked for again and again
	partial  bool              // checked for its diagnostics alone: another program is compiled
	lines    []int             // where each line of the source starts
	linesOf  *uint16           // the text the index was made from, and its length
	linesLen int
}

// tsType is a type as the checker describes it.
type tsType struct {
	ID    int
	Flags int
}

const (
	flagAny          = 1
	flagUnknown      = 2
	flagUndefined    = 4
	flagNull         = 8
	flagVoid         = 16
	flagUnion        = 1 << 27
	flagIntersection = 1 << 28
)

// diagnostic is one error reported by the checker.
type diagnostic struct {
	Code     int
	Text     string
	Pos      int
	FileName string
	Chain    []diagnostic `json:"messageChain"`
	Related  []diagnostic `json:"relatedInformation"`
}

// load starts the checker on a file, applying the rewrites the language's syntax needs.
func load(root, file string, parsed func(*program)) (*program, []diagnostic, func()) {
	file, err := filepath.Abs(file)
	check(err)
	file, err = filepath.EvalSymlinks(file)
	check(err)
	src, err := os.ReadFile(file)
	check(err)
	dir, err := os.MkdirTemp("", "lang-check-")
	check(err)
	prelude, err := filepath.Glob(filepath.Join(root, "prelude", "*.d.ts"))
	check(err)
	config, err := json.Marshal(map[string]any{
		"compilerOptions": map[string]any{
			"strict": true, "noEmit": true, "noLib": true, "types": []string{}, "moduleDetection": "force",
			"noUnusedLocals": true, "noImplicitReturns": true, "noUncheckedIndexedAccess": true,
			"exactOptionalPropertyTypes": true,
			"allowUnreachableCode":       false, "allowUnusedLabels": false, "noPropertyAccessFromIndexSignature": true, "target": "es2024", "module": "preserve",
		},
		"files": append(prelude, file),
	})
	check(err)
	check(os.WriteFile(filepath.Join(dir, "tsconfig.json"), config, 0o644))

	tsc := os.Getenv("TSC")
	if tsc == "" {
		found, _ := filepath.Glob(filepath.Join(root, "node_modules", "@typescript", "typescript-*", "lib", "tsc"))
		if len(found) == 0 {
			check(fmt.Errorf("no TypeScript compiler: run `npm install` in %s, or set TSC", root))
		}
		tsc = found[0]
	}
	cmd := exec.Command(tsc, "--api", "--async", "--cwd", dir)
	// the checker is a Go program, on Go's default of 100: at 200 it spends a quarter less
	// processor time for a few megabytes more, where 400 would take twenty more. GOGC overrides.
	if os.Getenv("GOGC") == "" {
		cmd.Env = append(os.Environ(), "GOGC=200")
	}
	in, err := cmd.StdinPipe()
	check(err)
	var out io.Reader
	out, err = cmd.StdoutPipe()
	check(err)
	cmd.Stderr = os.Stderr
	check(cmd.Start())
	stop := func() { cmd.Process.Kill(); os.RemoveAll(dir) }

	c := newClient(in, out)
	c.call("initialize", nil)
	var snap struct {
		Snapshot int
		Projects []struct{ Handle any }
	}
	project := filepath.Join(dir, "tsconfig.json")
	// what the checker is given in place of what is on disk
	read := map[string]string{}
	written := reachable(file)
	for path, text := range written {
		read[path] = underscored(text)
	}
	layer := func() map[string]any { return map[string]any{"kind": "layer", "files": read} }
	check(json.Unmarshal(c.call("createSnapshot", map[string]any{"openProjects": []string{project}, "fileSystem": layer()}), &snap))
	p := &program{client: c, source: toUnits(string(src)), text: string(src), path: file, shifts: map[string]shift{},
		snapshot: snap.Snapshot, project: snap.Projects[0].Handle, types: map[int]tsType{}, texts: map[[2]int]string{}}

	var syntactic, semantic []diagnostic
	check(json.Unmarshal(c.call("getSyntacticDiagnostics", p.args(nil)), &syntactic))
	if len(syntactic) > 0 {
		return p, syntactic, stop
	}
	if parsed != nil {
		parsed(p) // the files parse, and nothing has been put into them yet
	}
	// The whole numbers, and then the operators on integers, can be found only in the syntax
	// trees and the types, so the files are read, changed where those are, and read again.
	rewritings := map[string]*rewriting{}
	marks := map[string]map[span]bool{} // the numbers already marked, by place
	encoded := map[string][]uint16{}    // each file as the checker has it, until it changes
	given := func(path string) []uint16 {
		units, ok := encoded[path]
		if !ok {
			units = toUnits(read[path])
			encoded[path] = units
		}
		return units
	}
	publish := func(changed []string) {
		for _, path := range changed {
			read[path], p.shifts[path] = rewritings[path].render()
			delete(encoded, path)
		}
		var next struct {
			Snapshot int
			Projects []struct{ Handle any }
		}
		check(json.Unmarshal(c.call("updateSnapshot", map[string]any{"snapshot": p.snapshot, "changes": map[string]any{
			"openProjects": []string{project}, "fileSystem": layer(), "fileNotifications": map[string]any{"changed": changed},
		}}), &next))
		p.snapshot = next.Snapshot
		if len(next.Projects) > 0 {
			p.project = next.Projects[0].Handle
		}
		p.types, p.texts, p.unions = map[int]tsType{}, map[[2]int]string{}, nil // ids last one snapshot
	}
	var changed []string
	for path, text := range written {
		units := toUnits(text)
		view := program{source: units}
		tree := c.readTree(path, "getSourceFile", p.args(map[string]any{"file": path}))
		if tree.root == nil {
			continue
		}
		rewritings[path] = &rewriting{base: given(path)}
		marks[path] = map[span]bool{}
		for _, n := range wholeNumbers(tree.root, units, view.skipTrivia) {
			rewritings[path].number(n)
			marks[path][span{from: n.from, to: n.to}] = true
		}
		callees, kinds := widened(tree.root)
		for i, callee := range callees {
			from := view.skipTrivia(callee.pos)
			rewritings[path].edits = append(rewritings[path].edits, insertion{callee.end, closes, callee.end - from, kinds[i]})
		}
		for _, call := range literalCalls(tree.root, "regex") {
			if groups, wrong := readRegex(call.kids[1].text); wrong == "" {
				callee := call.kids[0]
				from := view.skipTrivia(callee.pos)
				rewritings[path].edits = append(rewritings[path].edits, insertion{from, opens, callee.end - from, "__"},
					insertion{callee.end, closes, callee.end - from, "<" + regexType(groups) + ">"})
			}
		}
		for _, c := range constantSums(tree.root, units, view.skipTrivia) {
			rewritings[path].wrap(c, constantOpen, literalClose)
		}
		for _, callee := range wildcards(tree.root) {
			from := view.skipTrivia(callee.pos)
			rewritings[path].edits = append(rewritings[path].edits, insertion{from, opens, callee.end - from, "__"})
		}
		if len(rewritings[path].edits) > 0 {
			changed = append(changed, path)
		}
	}
	if len(changed) > 0 {
		publish(changed)
	}
	// each round types at least one more link of a chain of names bound to sums
	settled := false
	rounds := 0
	defer func() {
		if timing {
			fmt.Fprintln(os.Stderr, "timing rounds", rounds)
		}
	}()
	for range 1000 {
		rounds++
		changed = nil
		for path, w := range rewritings {
			tree := c.readTree(path, "getSourceFile", p.args(map[string]any{"file": path}))
			if tree.root == nil {
				continue
			}
			o := &operatorPass{p: p, file: tree.file, shift: p.shifts[path], view: &program{source: given(path)},
				kinds: map[*node]operandKind{}, types: map[int]tsType{}, done: map[*node]bool{}, wrapped: marks[path], telling: numberTags(tree.root), literals: map[*node]bool{}}
			if o.rewrite(tree.root, w, settled) {
				changed = append(changed, path)
			}
		}
		if len(changed) > 0 {
			publish(changed)
		} else if settled {
			break
		}
		settled = len(changed) == 0
	}
	p.tree = p.parsed(file)
	if !p.partial {
		defer func() { p.prefetch(); p.printAll() }() // the rules and the emitter ask for most of them
	}
	check(json.Unmarshal(c.call("getSemanticDiagnostics", p.args(nil)), &semantic))
	var restore func(list []diagnostic)
	restore = func(list []diagnostic) {
		for i := range list {
			if s, ok := p.shifts[list[i].FileName]; ok {
				list[i].Pos = s.start(list[i].Pos)
			}
			restore(list[i].Related)
		}
	}
	restore(semantic)
	return p, slices.DeleteFunc(semantic, func(d diagnostic) bool { return d.Code == 6133 && declaresCheck(written, d) }), stop
}

var checkDeclaration = regexp.MustCompile(`^\w+\s*=\s*newtype\b[^;]*?\(\s*"[^"]*"\s*,`)

// declaresCheck reports an "unused" name that is the check of a `newtype`: a schema of the
// checked type runs it, though nothing names it.
func declaresCheck(read map[string]string, d diagnostic) bool {
	for path, text := range read {
		if strings.EqualFold(path, d.FileName) {
			units := toUnits(text)
			return d.Pos < len(units) && checkDeclaration.MatchString(fromUnits(units[d.Pos:]))
		}
	}
	return false
}

// reachable is the text of a file and of every file it imports, by path. The imports are
// found by their text, which is enough: one that is not there is for the checker to report.
func reachable(file string) map[string]string {
	out := map[string]string{}
	var visit func(path string)
	visit = func(path string) {
		if _, seen := out[path]; seen {
			return
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return
		}
		out[path] = string(src)
		for _, m := range importedFrom.FindAllStringSubmatch(stripTSComments(string(src)), -1) {
			target := filepath.Join(filepath.Dir(path), m[1])
			if !strings.HasSuffix(target, ".ts") {
				target += ".ts"
			}
			visit(target)
		}
	}
	visit(file)
	return out
}

var importedFrom = regexp.MustCompile(`\bfrom\s+["'](\.[^"']*)["']`)

// parsed is a file's syntax tree, with its positions as written and each marked number made
// one node again.
func (p *program) parsed(path string) tree {
	t := p.syntaxTree("getSourceFile", p.args(map[string]any{"file": path}))
	s := p.shifts[path] // nothing was put in where there is none
	if t.root == nil {
		return t
	}
	var visit func(n *node)
	visit = func(n *node) {
		// `__c(24 * 60)` was only there to ask what the constant is
		for i, k := range n.kids {
			if k.kind == kCall && len(k.kids) == 2 && k.kids[0].kind == kIdentifier && k.kids[0].text == "__c" {
				n.kids[i] = k.kids[1]
				k.kids[1].parent = n
			}
		}
		n.pos, n.end = s.start(n.pos), s.original(n.end)
		if n.kind == kCall && len(n.kids) >= 2 && n.kids[0].kind == kIdentifier && (n.kids[0].text == "__n" || n.kids[0].text == "__i") {
			// its place is the number's own: before it may lie the blanks of an operator; its
			// size, where the operand on the left was told one, stands between
			written := n.kids[len(n.kids)-1]
			n.pos, n.end = s.start(written.pos), s.original(written.end)
			n.kind, n.kids = kWhole, nil
			return
		}
		if n.kind == kIdentifier && n.text == "__match" {
			n.text = "match"
		}
		// `match(v)` with no arms begins a chain of patterns: it is not the `match` of cases
		if opensChain(n) {
			n.kids[0].text = chainOpener
		}
		for _, k := range n.kids {
			visit(k)
		}
	}
	visit(t.root)
	return t
}

// args adds the snapshot and project every checker request carries.
func (p *program) args(extra map[string]any) map[string]any {
	m := map[string]any{"snapshot": p.snapshot, "project": p.project}
	maps.Copy(m, extra)
	return m
}

// typeOf asks the checker what it knows about one node.
func (p *program) typeOf(n *node) tsType {
	if t, ok := p.types[n.index]; ok {
		return t
	}
	var t tsType
	handle := fmt.Sprintf("%d.%s", n.index, p.tree.file)
	check(json.Unmarshal(p.call("getTypeAtLocation", p.args(map[string]any{"location": handle})), &t))
	p.types[n.index] = t
	return t
}

// How a type is printed: in full, never truncated, and as what an alias stands for.
const (
	printFull     = 1
	printExpanded = 1 | 1<<23
)

// typeString prints a checker type in full.
func (p *program) typeString(id int) string {
	return p.print(id, printFull)
}

var moduleQualifier = regexp.MustCompile(`import\("[^"]*"\)\.`)

// print asks for a type's text once: a program mentions the same few types over and over.
func (p *program) print(id, flags int) (s string) {
	key := [2]int{id, flags}
	if s, ok := p.texts[key]; ok {
		return s
	}
	check(json.Unmarshal(p.call("typeToString", p.args(map[string]any{"type": id, "flags": flags})), &s))
	s = moduleQualifier.ReplaceAllString(s, "") // `import("std/time").Instant` is `Instant`
	p.texts[key] = s
	return s
}

// expanded prints what an alias stands for, not its name.
func (p *program) expanded(id int) string {
	return p.print(id, printExpanded)
}

// prefetch asks for the type of every name and expression of a file at once. Asked one at a
// time, the round trips to the checker are most of the compile time of a large program.
func (p *program) prefetch() {
	var wanted []*node
	var visit func(n *node)
	visit = func(n *node) {
		if slices.Contains(typeNodes, n.kind) {
			return
		}
		switch n.kind {
		case kCall, kIdentifier, kPropAccess, kConditional, kBinary, kParen, kObjectLit, kPrefixUnary, kArrowFn, kWhole:
			wanted = append(wanted, n)
		}
		for _, k := range n.kids {
			visit(k)
		}
	}
	visit(p.tree.root)
	const batch = 4096
	for len(wanted) > 0 {
		some := wanted[:min(batch, len(wanted))]
		wanted = wanted[len(some):]
		locations := make([]string, len(some))
		for i, n := range some {
			locations[i] = fmt.Sprintf("%d.%s", n.index, p.tree.file)
		}
		var types []tsType
		check(json.Unmarshal(p.call("getTypeAtLocations", p.args(map[string]any{"locations": locations})), &types))
		for i, t := range types {
			if t.ID != 0 && i < len(some) {
				p.types[some[i].index] = t
			}
		}
	}

}

// printAll asks for the text of every type the file's nodes have, all at once: the checks and
// the emitter ask for most of them, one by one.
func (p *program) printAll() {
	p.printBatch(slices.Collect(maps.Values(p.types)), 1)
}

// printBatch asks in one trip for the texts not yet known of some types.
func (p *program) printBatch(types []tsType, flags int) {
	var ids []int
	for _, t := range types {
		if _, ok := p.texts[[2]int{t.ID, flags}]; !ok && t.ID != 0 {
			p.texts[[2]int{t.ID, flags}] = "" // once
			ids = append(ids, t.ID)
		}
	}
	if len(ids) == 0 {
		return
	}
	slices.Sort(ids) // the types come from a map, and the checker is asked the same way each time
	asked := make([]any, len(ids))
	for i, id := range ids {
		asked[i] = p.args(map[string]any{"type": id, "flags": flags})
	}
	for i, reply := range p.callAll("typeToString", asked) {
		var s string
		check(json.Unmarshal(reply, &s))
		p.texts[[2]int{ids[i], flags}] = moduleQualifier.ReplaceAllString(s, "")
	}
}

// warm asks at once for what classifying these types reads: their names, plain and expanded,
// the members of the unions among them, and theirs. Asked as met, each is a trip of its own.
func (p *program) warm(types []tsType) {
	if p.unions == nil {
		p.unions = map[int][]tsType{}
	}
	for len(types) > 0 {
		p.printBatch(types, printFull)
		p.printBatch(types, printExpanded)
		var unions []tsType
		var asked []any
		for _, t := range types {
			if _, ok := p.unions[t.ID]; !ok && t.ID != 0 && t.Flags&flagUnion != 0 {
				p.unions[t.ID] = nil // once
				unions = append(unions, t)
			}
		}
		slices.SortFunc(unions, func(a, b tsType) int { return a.ID - b.ID })
		for _, t := range unions {
			asked = append(asked, p.args(map[string]any{"objectId": t.ID}))
		}
		types = nil
		if len(asked) == 0 {
			return
		}
		for i, reply := range p.callAll("getTypesOfType", asked) {
			var members []tsType
			check(json.Unmarshal(reply, &members))
			p.unions[unions[i].ID] = members
			types = append(types, members...)
		}
	}
}

// members lists the branches of a union type.
func (p *program) members(t tsType) (out []tsType) {
	if t.Flags&flagUnion != 0 {
		if known, ok := p.unions[t.ID]; ok {
			return slices.Clip(known)
		}
		check(json.Unmarshal(p.call("getTypesOfType", p.args(map[string]any{"objectId": t.ID})), &out))
		if p.unions == nil {
			p.unions = map[int][]tsType{}
		}
		p.unions[t.ID] = out
		return slices.Clip(out)
	}
	return []tsType{t}
}

// skipTrivia is the first position at or after pos that is neither space nor comment.
func (p *program) skipTrivia(pos int) int {
	at := func(i int) rune {
		if i < len(p.source) {
			return rune(p.source[i])
		}
		return 0
	}
	for pos < len(p.source) {
		switch {
		case strings.ContainsRune(" \t\r\n", at(pos)):
			pos++
		case at(pos) == '/' && at(pos+1) == '/':
			for pos < len(p.source) && at(pos) != '\n' {
				pos++
			}
		case at(pos) == '/' && at(pos+1) == '*':
			for pos += 2; pos < len(p.source) && !(at(pos) == '*' && at(pos+1) == '/'); pos++ {
			}
			pos += 2
		default:
			return pos
		}
	}
	return len(p.source)
}

// where turns a wire position into line:column, skipping the white space before a node.
func (p *program) where(pos int) string {
	pos = min(p.skipTrivia(pos), len(p.source))
	// found once for a text: every declaration is asked about, and a file is long
	if len(p.source) > 0 && (p.linesOf != &p.source[0] || p.linesLen != len(p.source)) {
		p.lines, p.linesOf, p.linesLen = p.lines[:0], &p.source[0], len(p.source)
		p.lines = append(p.lines, 0)
		for i, unit := range p.source {
			if unit == '\n' {
				p.lines = append(p.lines, i+1)
			}
		}
	}
	line, found := slices.BinarySearch(p.lines, pos)
	if !found {
		line-- // the line that started before it
	}
	start := 0
	if line >= 0 && line < len(p.lines) {
		start = p.lines[line]
	}
	// the column counts bytes, so the line so far is converted, and only that
	return fmt.Sprintf("%d:%d", line+1, len(fromUnits(p.source[start:pos]))+1)
}

// expected is the type the checker expects at a node, if it has an opinion.
func (p *program) expected(n *node) (string, bool) {
	var t tsType
	handle := fmt.Sprintf("%d.%s", n.index, p.tree.file)
	check(json.Unmarshal(p.call("getContextualType", p.args(map[string]any{"location": handle})), &t))
	if t.ID == 0 {
		return "", false
	}
	return p.typeString(t.ID), true
}

// source returns the text of a node, stripping comments using a lexer-aware scanner so
// string and template literals containing `//` or `/*...*/` are never corrupted (`C3`).
func (p *program) sourceOf(n *node) string {
	text := fromUnits(p.source[n.pos:n.end])
	if strings.IndexByte(text, '/') >= 0 {
		text = stripTSComments(text)
	}
	return strings.TrimSpace(text)
}

// from returns the source starting at a position, past any space.
func (p *program) from(pos int) string {
	return strings.TrimLeft(fromUnits(p.source[min(pos, len(p.source)):]), " \t\r\n")
}
