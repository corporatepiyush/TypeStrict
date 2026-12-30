package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var writeReference = flag.Bool("write-reference", false, "write docs/reference.md from the prelude")

// docs/reference.md is the list of what the library has, made from its declarations: a method
// added without the list being written again fails here.
func TestReferenceKeepUp(t *testing.T) {
	want := libraryReference(t)
	path := filepath.Join("..", "..", "docs", "reference.md")
	if *writeReference {
		if err := os.WriteFile(path, []byte(want), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if have, _ := os.ReadFile(path); string(have) != want {
		t.Fatal("docs/reference.md is behind the prelude: go test ./compiler -run Reference -write-reference")
	}
}

// inner are declarations that serve the types, not the person writing a program.
var inner = regexp.MustCompile(`^(Array|Boolean|CallableFunction|Function|IArguments|NewableFunction|Object|RegExp|SymbolConstructor|Symbol|Iterat\w+|Generator|Do\w+|OptionMethods|ResultMethods)$`)

// spelled are the types a program writes by name that have no methods to list.
var spelled = []string{"Eq", "Ord", "Show", "Ordering", "Main", "Option", "Result", "Unit", "Natural", "NonZero", "Positive",
	"Finite", "Between", "Untrusted", "DecodeError", "FileError", "NetError", "SocketError", "Request", "Response",
	"ParseError", "Lexeme"}

// declarations splits TypeScript into its statements at this depth, each with the comment lines
// above it and the one that ends its line.
func declarations(src string) (out []string) {
	var current strings.Builder
	depth := 0
	for line := range strings.SplitSeq(src, "\n") {
		code := line
		if at := comment(line); at >= 0 {
			code = line[:at]
		}
		if strings.TrimSpace(current.String()) == "" && strings.TrimSpace(code) == "" {
			if strings.TrimSpace(line) == "" {
				current.Reset() // a comment apart from what follows is about the file
			} else {
				current.WriteString(line + "\n")
			}
			continue
		}
		current.WriteString(line + "\n")
		quote := rune(0)
		for _, c := range code {
			switch {
			case quote != 0:
				if c == quote {
					quote = 0
				}
			case c == '"' || c == '\'' || c == '`':
				quote = c
			case c == '{' || c == '(' || c == '[':
				depth++
			case c == '}' || c == ')' || c == ']':
				depth--
			}
		}
		end := strings.TrimSpace(code)
		// a `type` ends at its `;`: a line of a union may end in `}` before that
		if depth == 0 && (strings.HasSuffix(end, ";") || strings.HasSuffix(end, "}") && !aType.MatchString(current.String())) {
			out = append(out, strings.TrimRight(current.String(), "\n"))
			current.Reset()
		}
	}
	return out
}

// comment is where a line's `//` comment starts, outside text, or -1.
func comment(line string) int {
	quote := byte(0)
	for i := 0; i+1 < len(line); i++ {
		switch c := line[i]; {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'' || c == '`':
			quote = c
		case c == '/' && line[i+1] == '/':
			return i
		}
	}
	return -1
}

var aType = regexp.MustCompile(`(?m)^(?:export )?(?:declare )?type `)

var declared = regexp.MustCompile(`(?m)^declare `)

var header = regexp.MustCompile(`^(?:export )?(?:declare )?(interface|function|const|type|module) "?([\w/]+)"?`)

// libraryReference writes the list: each type with its methods, then the functions, then each module.
func libraryReference(t *testing.T) string {
	files, err := filepath.Glob(filepath.Join("..", "prelude", "*.d.ts"))
	if err != nil || len(files) == 0 {
		t.Fatal("no prelude", err)
	}
	slices.Sort(files)
	members := map[string][]string{} // by type, in order of first appearance
	var types, functions []string
	modules := map[string][]string{}
	var moduleNames []string
	shapes := map[string]string{} // the declaration of each type in `named`
	var visit func(src, module string)
	visit = func(src, module string) {
		for _, d := range declarations(src) {
			lines := strings.Split(d, "\n")
			at := slices.IndexFunc(lines, func(l string) bool { return !strings.HasPrefix(strings.TrimSpace(l), "//") })
			if at < 0 {
				continue
			}
			m := header.FindStringSubmatch(strings.TrimSpace(lines[at]))
			if m == nil {
				continue
			}
			kind, name := m[1], m[2]
			open, end := strings.Index(d, "{"), strings.LastIndex(d, "}")
			// a type written by name is shown as declared; an interface only if it is one line
			if module == "" && slices.Contains(spelled, name) && (kind == "type" || kind == "interface" && len(lines)-at == 1) && shapes[name] == "" {
				shapes[name] = declared.ReplaceAllString(strings.Join(lines[at:], "\n"), "") // the comments above are about the file
			}
			switch {
			case kind == "module":
				moduleNames = append(moduleNames, name)
				var body []string
				for l := range strings.SplitSeq(d[open+1:end], "\n") {
					body = append(body, strings.TrimPrefix(l, "  "))
				}
				visit(strings.Join(body, "\n"), name)
			case strings.HasPrefix(name, "__") || inner.MatchString(name) || strings.Contains(name, "Brand"):
			case module != "":
				modules[module] = append(modules[module], d)
			case kind == "interface":
				// a case of `Option` or `Result` has what the methods interface beside it has
				if _, seen := members[name]; !seen {
					types = append(types, name)
					members[name] = []string{}
				}
				if open < 0 || end < open {
					continue
				}
				for _, member := range declarations(strings.ReplaceAll("\n"+d[open+1:end], "\n  ", "\n") + "\n") {
					if !strings.Contains(member, "Brand]") && !strings.Contains(member, "[Symbol.") && !strings.Contains(member, "__") {
						members[name] = append(members[name], strings.TrimLeft(member, "\n "))
					}
				}
			case kind == "function" || kind == "const":
				functions = append(functions, declared.ReplaceAllString(d, ""))
			}
		}
	}
	read := func(f string) string {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		return string(src)
	}
	for _, f := range files {
		visit(read(f), "")
	}
	// the two that are written as a base of their cases
	core := read(filepath.Join("..", "prelude", "core.d.ts")) + read(filepath.Join("..", "prelude", "data.d.ts"))
	for _, d := range declarations(core) {
		for _, name := range []string{"Option", "Result"} {
			if at := strings.Index(d, "interface "+name+"Methods"); at >= 0 {
				body := d[strings.Index(d, "{")+1 : strings.LastIndex(d, "}")]
				for _, member := range declarations(strings.ReplaceAll("\n"+body, "\n  ", "\n") + "\n") {
					if !strings.Contains(member, "Brand]") {
						members[name] = append(members[name], strings.TrimLeft(member, "\n "))
					}
				}
				types = append(types, name)
			}
		}
	}
	var b strings.Builder
	b.WriteString("# What the library has\n\nMade from the declarations in `lang/prelude` (do not edit; see `lang/compiler/reference_test.go`).\nIntegers (`Int`, `Byte`, `Int32`, `Integer<\"u64\">`) are under `Integer`, floats under `Number`,\ntext under `String`.\n")
	block := func(items []string) {
		fmt.Fprintf(&b, "\n```ts\n%s\n```\n", strings.Join(items, "\n"))
	}
	b.WriteString("\n## Types to write\n")
	var written []string
	for _, name := range spelled {
		if shapes[name] == "" {
			t.Errorf("the reference names the type %s, which the prelude does not declare as expected", name)
		}
		written = append(written, shapes[name])
	}
	block(written)
	slices.Sort(types)
	for _, name := range slices.Compact(types) {
		if len(members[name]) > 0 {
			fmt.Fprintf(&b, "\n## %s\n", name)
			block(members[name])
		}
	}
	b.WriteString("\n## Functions and constants\n")
	block(functions)
	for _, name := range moduleNames {
		fmt.Fprintf(&b, "\n## `import { ... } from \"%s\"`\n", name)
		block(modules[name])
	}
	return b.String()
}

// TypeStrict.d.ts is the whole library in one file, as plain `tsc` and an editor are told of it.
func TestDefinitionsKeepUp(t *testing.T) {
	want := definitions(t)
	path := filepath.Join("..", "..", "TypeStrict.d.ts")
	if *writeReference {
		if err := os.WriteFile(path, []byte(want), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if have, _ := os.ReadFile(path); string(have) != want {
		t.Fatal("TypeStrict.d.ts is behind the prelude: go test ./compiler -run KeepUp -write-reference")
	}
}

// definitions joins what `tsc` is given: every file of the prelude but the compiler's own, then
// the editor's stand-ins for it, in the order tsconfig.json reads them, which overloads keep.
func definitions(t *testing.T) string {
	var files []string
	for _, pattern := range []string{"*.d.ts", "editor/*.d.ts"} {
		found, err := filepath.Glob(filepath.Join("..", "prelude", pattern))
		if err != nil || len(found) == 0 {
			t.Fatal("no prelude", err)
		}
		slices.Sort(found)
		files = append(files, found...)
	}
	var b strings.Builder
	b.WriteString(`// TypeStrict: everything the language declares, for TypeScript and editors.
// Made from lang/prelude (do not edit; see lang/compiler/reference_test.go).
//
// Use it with no other library, in tsconfig.json:
//   { "compilerOptions": { "strict": true, "noLib": true, "noEmit": true, "types": [],
//       "moduleDetection": "force", "target": "es2024", "module": "preserve" },
//     "files": ["TypeStrict.d.ts"], "include": ["**/*.ts"] }
// "moduleDetection": "force" keeps each program's names to its own file.
`)
	for _, f := range files {
		name, _ := filepath.Rel(filepath.Join("..", "prelude"), f)
		if name == "compiler.d.ts" {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&b, "\n// ======== %s ========\n\n%s\n", filepath.ToSlash(name), strings.TrimRight(string(src), "\n"))
	}
	return b.String()
}
