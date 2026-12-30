// Stage 2: read the Go that stage 1 wrote, rewrite what can be proved safe, and check
// the result.
package refine

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/printer"
	"go/token"
	"go/types"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
)

// Generated programs may use nothing else: no unsafe, no reflect, no processes.
var allowedImports = []string{`"lang/rt"`, `"strings"`, `"runtime/debug"`}

// refiner holds one checked file and counts what each stage-two optimisation did to it.
type refiner struct {
	fset   *token.FileSet
	info   *types.Info
	counts map[string]int
	temps  int
}

// failure carries an error out of a pass or a helper.
type failure struct{ error }

// fatal abandons this refinement; the compiler then keeps the unrefined program.
func fatal(format string, args ...any) { panic(failure{fmt.Errorf(format, args...)}) }

// Libraries says where the compiled packages the written program imports are.
type Libraries func() (map[string]string, error)

// Prepare finds them at once, beside the checking of the program. Asking the go command takes
// longer than the rest of compiling a small program, and the answer changes only with the
// runtime library and with Go itself, so it is kept.
func Prepare(root string) Libraries {
	found := sync.OnceValues(func() (map[string]string, error) {
		kept := filepath.Join(root, ".build", "exports")
		key := libraryKey(root)
		if files := keptExports(kept, key); files != nil {
			return files, nil
		}
		list := exec.Command("go", "list", "-export", "-deps", "-f", "{{.ImportPath}}={{.Export}}", "lang/rt", "strings", "runtime/debug")
		list.Dir = root
		out, err := list.Output()
		if err != nil {
			var exit *exec.ExitError
			if errors.As(err, &exit) {
				return nil, fmt.Errorf("go list: %w\n%s", err, exit.Stderr)
			}
			return nil, fmt.Errorf("go list: %w", err)
		}
		files := map[string]string{}
		for line := range strings.SplitSeq(string(out), "\n") {
			if path, file, ok := strings.Cut(line, "="); ok {
				files[path] = file
			}
		}
		keepExports(kept, key, files)
		return files, nil
	})
	go found()
	return found
}

// libraryKey names what the export data depends on: the runtime library's sources, and the
// go command that compiles them.
func libraryKey(root string) string {
	h := sha256.New()
	if goCommand, err := exec.LookPath("go"); err == nil {
		if resolved, err := filepath.EvalSymlinks(goCommand); err == nil {
			goCommand = resolved
		}
		if info, err := os.Stat(goCommand); err == nil {
			fmt.Fprintln(h, goCommand, info.Size(), info.ModTime().UnixNano())
		}
	}
	sources, _ := filepath.Glob(filepath.Join(root, "rt", "*.go"))
	for _, path := range append(sources, filepath.Join(root, "go.mod")) {
		data, _ := os.ReadFile(path)
		fmt.Fprintln(h, filepath.Base(path), len(data))
		h.Write(data)
	}
	return fmt.Sprintf("%x %s %s", h.Sum(nil), runtime.Version(),
		strings.Join([]string{
			os.Getenv("GOOS"), os.Getenv("GOARCH"), os.Getenv("CGO_ENABLED"),
			os.Getenv("GOFLAGS"), os.Getenv("GOEXPERIMENT"), os.Getenv("GOCACHE"),
		}, " "))
}

// keptExports reads what was kept for this key, if every file it names is still there: the go
// command empties its cache of what has not been used for a while.
func keptExports(path, key string) map[string]string {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if lines[0] != key {
		return nil
	}
	files := map[string]string{}
	for _, line := range lines[1:] {
		name, file, ok := strings.Cut(line, "=")
		if !ok {
			return nil
		}
		if file != "" {
			if _, err := os.Stat(file); err != nil {
				return nil
			}
		}
		files[name] = file
	}
	return files
}

// keepExports writes them whole or not at all: compilations run side by side. Failing to is
// only slower next time.
func keepExports(path, key string, files map[string]string) {
	var b strings.Builder
	b.WriteString(key + "\n")
	for _, name := range slices.Sorted(maps.Keys(files)) {
		b.WriteString(name + "=" + files[name] + "\n")
	}
	if os.MkdirAll(filepath.Dir(path), 0o755) != nil {
		return
	}
	temporary, err := os.CreateTemp(filepath.Dir(path), "exports-*")
	if err != nil {
		return
	}
	_, written := temporary.WriteString(b.String())
	if temporary.Close() != nil || written != nil || os.Rename(temporary.Name(), path) != nil {
		os.Remove(temporary.Name())
	}
}

// typecheck gives every expression of the generated Go its type, which the rewrites below decide by.
func typecheck(importing types.Importer, fset *token.FileSet, file *ast.File, last *types.Info) (*types.Info, error) {
	// each pass changes little: maps grown once cost half of maps grown by doubling
	var sized types.Info
	if last != nil {
		sized = *last
	}
	info := &types.Info{
		Types:      make(map[ast.Expr]types.TypeAndValue, len(sized.Types)),
		Selections: make(map[*ast.SelectorExpr]*types.Selection, len(sized.Selections)),
		Defs:       make(map[*ast.Ident]types.Object, len(sized.Defs)),
		Uses:       make(map[*ast.Ident]types.Object, len(sized.Uses)),
		Implicits:  make(map[ast.Node]types.Object, len(sized.Implicits)),
	}
	conf := types.Config{Importer: importing, GoVersion: "go1.27"}
	_, err := conf.Check("main", fset, []*ast.File{file}, info)
	return info, err
}

// parse reads the Go that stage one wrote, so stage two can rewrite its syntax tree.
// Import validation runs immediately after parsing and BEFORE typecheck (`R18`) so
// an unapproved import can never invoke the type importer or open arbitrary files.
func parse(src []byte) (*token.FileSet, *ast.File) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "main.go", src, parser.SkipObjectResolution)
	if err != nil {
		fatal("%v", err)
	}
	for _, imp := range file.Imports {
		if !slices.Contains(allowedImports, imp.Path.Value) {
			fatal("security: generated code imports %s", imp.Path.Value)
		}
	}
	return fset, file
}

// Source rewrites a program stage one wrote, and reports what was rewritten.
func Source(libraries Libraries, src []byte) (out []byte, counts map[string]int, err error) {
	defer func() {
		switch p := recover().(type) {
		case nil:
		case failure:
			err = p.error
		default:
			panic(p)
		}
	}()
	files, err := libraries()
	if err != nil {
		return nil, nil, err
	}
	counts = map[string]int{}
	// One importer for all passes: the library is read once.
	importing := importer.ForCompiler(token.NewFileSet(), "gc", func(path string) (io.ReadCloser, error) { return os.Open(files[path]) })
	// Each pass sees true types and positions of the code as it is. Parsing and checking are
	// most of the time, so what is known is kept: a pass that changes nothing leaves it
	// standing, and the check that accepts a pass's output serves the next.
	var fset *token.FileSet
	var file *ast.File
	var info *types.Info
	var last *types.Info
	read := func(code []byte) (*token.FileSet, *ast.File, *types.Info, error) {
		set, parsed := parse(code)
		checked, err := typecheck(importing, set, parsed, last)
		last = checked
		return set, parsed, checked, err
	}
	// Stage-2 refinement pipeline order:
	//   1. constGlobals: promote immutable single-init setup vars to real Go `const`s.
	//   2. chains / prefixes / tags / fastReads / fastGrammar: local expression normalisations
	//      (flatten Bytes.Concat, Option-free ByteAt/TextOr/GetOr/Parse*Or, zero-position LL(1)
	//      token combinators when Lexeme line/column are unread).
	//   3. propagateCopies / scalarFields: drop aliases and record wrappers so ownership
	//      sees true single-holder paths.
	//   4. accumulators / numbers / countedLoops / preallocate: loop-level lowering.
	//   5. inlineLeaves / safeArith / flattenClosures: inline tiny pure helpers, prove integer
	//      intervals, hoist conditional IIFEs, and inline synchronous Result/Option lambdas so
	//      `inPlace` sees ownership straight through monadic chains.
	//   6. inPlace / firstCopy / upsert / fastDictReads / fieldwise / joins: whole-program
	//      ownership and in-place mutation proofs.
	//   7. replaceChains / sinkBuilders: collapse constant Replace chains into *rt.ReplaceSeq
	//      and specialize recursive string-building trees into single-buffer `*rt.Builder` sinks.
	//   8. directWrites / elideChecks: turn loop-carried SetOwned/SwapOwned into direct
	//      slice writes so slice headers stay in registers, and strip dead rt.Check(ctx__)
	//      polls in proven non-cancellable programs.
	for _, pass := range []func(*refiner, *ast.File){
		(*refiner).constGlobals,
		(*refiner).inlineLocalClosures, // inline non-escaping single-return local lambdas (e.g. base64.decode) before fastReads
		(*refiner).chains, (*refiner).prefixes, (*refiner).tags, (*refiner).fastReads, (*refiner).fastGrammar,
		(*refiner).propagateCopies, (*refiner).scalarFields,
		(*refiner).accumulators, (*refiner).numbers, (*refiner).countedLoops, (*refiner).preallocate,
		(*refiner).inlineLeaves, (*refiner).safeArith, (*refiner).flattenClosures, (*refiner).inlineLeaves, (*refiner).safeArith,
		(*refiner).cse, (*refiner).sinkDefs, (*refiner).simplifyConds, (*refiner).freshSeedGlobals, // eliminate duplicate pure calls, single-branch aliases, dead branches & shared constant seed globals before ownership
		(*refiner).inPlaceQuiet,         // round 1 ownership before firstCopy
		(*refiner).firstCopy,            // what that could not: a copy made once, inside (List & Dict)
		(*refiner).inPlace,              // round 2 cascade: unlock callers whose callees now copy-on-write via firstCopy
		(*refiner).linearContainers,     // whole-program linear Dict-value & recursive-tree ownership
		(*refiner).upsert,               // needs to know which updates are in place
		(*refiner).fastDictReads,        // Dict.Get(k).OrElse(def) -> GetOr after upsert
		(*refiner).fieldwise,            // likewise
		(*refiner).joins,                // only what none of those took
		(*refiner).replaceChains,        // nested constant rt.Replace -> *rt.ReplaceSeq
		(*refiner).fastBytes,            // PackBytes(Generate/Filled), zeros->RepeatBytes, JoinBytes(ListOf)->Builder
		(*refiner).fastKernels,          // fuse ZipWith/SumFloats/Mean/Maximum/DotFloats -> 4x-unrolled multi-core rt kernels
		(*refiner).sinkListAccumulators, // TCO List[string]/List[U8]/List[Bytes] accumulators -> local rt.Builder
		(*refiner).sinkBuilders,         // single-buffer Destination-Passing Style for serializers
		(*refiner).directWrites,         // lift SetOwned/SwapOwned/UpdateOwned loop writes to direct slice ops
		(*refiner).fastIndex,            // prove List.At & directWrites bounds -> direct xs.Items[i] + SSA BCE hints
		(*refiner).stackFilled,          // stack-promote small fixed-size rt.Filled(constN, 0) -> new([N]T)[:]
		(*refiner).elideChecks,          // remove rt.Check(ctx__) when no cancellable rt API is used
	} {
		if file == nil {
			if fset, file, info, err = read(src); err != nil {
				fatal("input does not type-check: %v", err)
			}
		}
		for _, imp := range file.Imports {
			if !slices.Contains(allowedImports, imp.Path.Value) {
				fatal("security: generated code imports %s", imp.Path.Value)
			}
		}
		before := maps.Clone(counts)
		pass(&refiner{fset: fset, info: info, counts: counts}, file)
		if maps.Equal(before, counts) {
			continue // every change is counted: nothing was changed
		}
		var b bytes.Buffer
		b.Grow(len(src) + len(src)/4) // about what comes out: not grown by doubling
		// only the next check reads this, so no column alignment
		if err := (&printer.Config{Mode: printer.RawFormat}).Fprint(&b, fset, file); err != nil {
			fatal("%v", err)
		}
		// Keep a pass only if its output still type-checks.
		f2, file2, info2, err := read(b.Bytes())
		if err != nil {
			counts["rejected"]++
			fmt.Fprintf(os.Stderr, "refine: a pass was discarded: %v\n", err)
			file = nil // it was changed: read what stands again
			continue
		}
		src, fset, file, info = b.Bytes(), f2, file2, info2
	}
	// last, once nothing else will read the code: take out what only made it compile
	if file == nil {
		if fset, file, info, err = read(src); err != nil {
			fatal("output does not type-check: %v", err)
		}
	}
	before := counts["tidied"]
	if tidied := tidy(file, info); tidied > 0 {
		counts["tidied"] = tidied
	}
	// one statement added to `main`: it needs no types, so no check of its own
	(&refiner{fset: fset, info: info, counts: counts}).boundStack(file)
	if counts["tidied"] > before || counts["stack-limit"] > 0 {
		var b bytes.Buffer
		if err := (&printer.Config{Mode: printer.RawFormat}).Fprint(&b, fset, file); err != nil {
			fatal("%v", err)
		}
		src = b.Bytes()
	}
	return src, counts, nil // not formatted: whoever shows it to a person formats it
}
