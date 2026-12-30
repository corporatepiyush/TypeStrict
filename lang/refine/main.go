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

// libraryKey names what the export data depends on: the runtime library's sources, the
// go command that compiles them, and the full build target tuple (GOOS/GOARCH/CGO/toolchain).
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
	slices.Sort(sources)
	for _, path := range append(sources, filepath.Join(root, "go.mod")) {
		data, _ := os.ReadFile(path)
		fmt.Fprintln(h, filepath.Base(path), len(data))
		h.Write(data)
	}
	return fmt.Sprintf("%x %s %s", h.Sum(nil), runtime.Version(),
		strings.Join([]string{
			os.Getenv("GOOS"), os.Getenv("GOARCH"), os.Getenv("CGO_ENABLED"),
			os.Getenv("GOTOOLCHAIN"), os.Getenv("GOFLAGS"), os.Getenv("GOEXPERIMENT"), os.Getenv("GOCACHE"),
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

// passBatch groups one or more AST passes that operate on disjoint syntax patterns and
// share a single typecheck round (`OPT-T2`).
//
// In-memory refinement: most Stage-2 passes never inspect `token.Pos`/`End()` spans, so
// after mutating `*ast.File` we run `go/types.Config.Check` directly in memory WITHOUT
// printing or re-parsing Go text. Only batches marked `needsPos: true` (the 6 passes
// that compare AST source spans) serialize+reparse if the AST was dirtied since the last
// Pos checkpoint. On any type-check failure, Source cleanly restores the last checkpoint
// and replays committed passes before isolating the failing pass (`R13`).
type passBatch struct {
	name     string
	needsPos bool
	passes   []func(*refiner, *ast.File)
}

func (r *refiner) tidyPass(file *ast.File) {
	if n := tidy(file, r.info); n > 0 {
		r.counts["tidied"] += n
	}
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

	var fset *token.FileSet
	var file *ast.File
	var info *types.Info
	var last *types.Info
	var buf bytes.Buffer

	// checkpointSrc always holds valid, cleanly-parsed Go text representing the state
	// before `committed` in-memory passes ran. `dirtyAST` tracks whether `file` has
	// in-memory mutations not yet serialized into `checkpointSrc`.
	checkpointSrc := src
	dirtyAST := false
	var committed []func(*refiner, *ast.File)

	read := func(code []byte) (*token.FileSet, *ast.File, *types.Info, error) {
		set, parsed := parse(code)
		checked, err := typecheck(importing, set, parsed, last)
		last = checked
		return set, parsed, checked, err
	}
	printFile := func() []byte {
		buf.Reset()
		if buf.Cap() < len(checkpointSrc)+len(checkpointSrc)/4 {
			buf.Grow(len(checkpointSrc) + len(checkpointSrc)/4)
		}
		if err := (&printer.Config{Mode: printer.RawFormat}).Fprint(&buf, fset, file); err != nil {
			fatal("%v", err)
		}
		return slices.Clone(buf.Bytes())
	}
	// syncPos serializes and re-parses the AST so every fabricated node receives valid,
	// monotonic `token.Pos` spans before a span-comparing pass runs.
	syncPos := func() {
		if file == nil {
			if fset, file, info, err = read(checkpointSrc); err != nil {
				fatal("input does not type-check: %v", err)
			}
			dirtyAST = false
			committed = committed[:0]
			return
		}
		if !dirtyAST {
			return
		}
		nextSrc := printFile()
		f2, file2, info2, rerr := read(nextSrc)
		if rerr != nil {
			fatal("checkpoint sync failed: %v", rerr)
		}
		checkpointSrc, fset, file, info = nextSrc, f2, file2, info2
		dirtyAST = false
		committed = committed[:0]
	}
	// rollback restores the exact AST+types state prior to a rejected pass/batch by
	// reparsing `checkpointSrc` and replaying the already-verified `committed` passes.
	rollback := func() {
		var rerr error
		if fset, file, info, rerr = read(checkpointSrc); rerr != nil {
			fatal("checkpoint restore failed: %v", rerr)
		}
		scratch := map[string]int{}
		for _, p := range committed {
			p(&refiner{fset: fset, info: info, counts: scratch}, file)
			checked, cerr := typecheck(importing, fset, file, last)
			if cerr != nil {
				fatal("checkpoint replay failed: %v", cerr)
			}
			last, info = checked, checked
		}
		dirtyAST = len(committed) > 0
	}
	ensureParsed := func(needsPos bool) {
		if needsPos {
			syncPos()
		} else if file == nil {
			if fset, file, info, err = read(checkpointSrc); err != nil {
				fatal("input does not type-check: %v", err)
			}
		}
	}
	runOne := func(pass func(*refiner, *ast.File), needsPos, nextNeedsPos bool) {
		ensureParsed(needsPos)
		before := maps.Clone(counts)
		pass(&refiner{fset: fset, info: info, counts: counts}, file)
		if maps.Equal(before, counts) {
			return
		}
		if nextNeedsPos {
			// Fuse print+parse+typecheck into ONE round instead of in-memory typecheck
			// followed immediately by syncPos()'s print+parse+typecheck!
			nextSrc := printFile()
			f2, file2, info2, cerr := read(nextSrc)
			if cerr != nil {
				clear(counts)
				maps.Copy(counts, before)
				counts["rejected"]++
				fmt.Fprintf(os.Stderr, "refine: a pass was discarded: %v\n", cerr)
				rollback()
				return
			}
			checkpointSrc, fset, file, info = nextSrc, f2, file2, info2
			dirtyAST = false
			committed = committed[:0]
			return
		}
		// Type-check directly in memory without printing or re-parsing!
		checked, cerr := typecheck(importing, fset, file, last)
		if cerr != nil {
			// R13: restore counts on rollback so discarded passes are never misreported.
			clear(counts)
			maps.Copy(counts, before)
			counts["rejected"]++
			fmt.Fprintf(os.Stderr, "refine: a pass was discarded: %v\n", cerr)
			rollback()
			return
		}
		last, info = checked, checked
		dirtyAST = true
		committed = append(committed, pass)
	}
	runBatch := func(b passBatch, nextNeedsPos bool) {
		if len(b.passes) == 1 {
			runOne(b.passes[0], b.needsPos, nextNeedsPos)
			return
		}
		ensureParsed(b.needsPos)
		before := maps.Clone(counts)
		ref := &refiner{fset: fset, info: info, counts: counts}
		for _, pass := range b.passes {
			pass(ref, file)
		}
		if maps.Equal(before, counts) {
			return
		}
		if nextNeedsPos {
			nextSrc := printFile()
			f2, file2, info2, cerr := read(nextSrc)
			if cerr != nil {
				clear(counts)
				maps.Copy(counts, before)
				rollback()
				for i, pass := range b.passes {
					runOne(pass, b.needsPos, nextNeedsPos && i == len(b.passes)-1)
				}
				return
			}
			checkpointSrc, fset, file, info = nextSrc, f2, file2, info2
			dirtyAST = false
			committed = committed[:0]
			return
		}
		checked, cerr := typecheck(importing, fset, file, last)
		if cerr != nil {
			// Automatic fallback: restore clean state and isolate passes one-by-one.
			clear(counts)
			maps.Copy(counts, before)
			rollback()
			for _, pass := range b.passes {
				runOne(pass, b.needsPos, false)
			}
			return
		}
		last, info = checked, checked
		dirtyAST = true
		committed = append(committed, b.passes...)
	}

	// Stage-2 refinement pipeline architecture (in-memory typecheck + fused Pos sync):
	//   Phase 1  local-closure inlining (`needsPos` on initial parse = 0 cost) & const-globals.
	//   Phase 2  local-normalize [BATCHED]: disjoint local rewrites (chains, prefixes, tags,
	//            fastReads, fastGrammar).
	//   Phase 3  alias-cleanup: propagateCopies (`needsPos`), scalarFields.
	//   Phase 4  loop-lowering: accumulators, [numbers + countedLoops], preallocate.
	//   Phase 5  inline-and-arith: inlineLeaves, safeArith, flattenClosures (2 rounds),
	//            cse, sinkDefs, [simplifyConds + freshSeedGlobals].
	//   Phase 6  ownership-and-mutation: inPlaceQuiet (`needsPos`) -> firstCopy ->
	//            inPlace (`needsPos`) -> linearContainers (`needsPos`) -> upsert ->
	//            fastDictReads -> fieldwise (`needsPos`).
	//   Phase 7  post-local-1 [BATCHED]: joins, replaceChains, fastBytes, fastKernels.
	//   Phase 8  specialized-sinks: sinkListAccumulators (`needsPos`), sinkBuilders,
	//            directWrites, fastIndex, [stackFilled + elideChecks].
	//   Phase 9  verified-cleanup [BATCHED, inside rollback (`R9`, `R16`)]:
	//            tidyPass + boundStack (256 MiB goroutine stack cap).
	pipeline := []passBatch{
		{name: "inline-local-closures", needsPos: true, passes: []func(*refiner, *ast.File){(*refiner).inlineLocalClosures}},
		{name: "local-normalize", passes: []func(*refiner, *ast.File){
			(*refiner).constGlobals, (*refiner).chains, (*refiner).prefixes, (*refiner).tags, (*refiner).fastReads, (*refiner).fastGrammar,
		}},
		{name: "propagate-copies", needsPos: true, passes: []func(*refiner, *ast.File){(*refiner).propagateCopies}},
		{name: "scalar-fields", passes: []func(*refiner, *ast.File){(*refiner).scalarFields, (*refiner).fastGetChecks}},
		{name: "accumulators", passes: []func(*refiner, *ast.File){(*refiner).accumulators}},
		{name: "numbers-counted", passes: []func(*refiner, *ast.File){(*refiner).numbers, (*refiner).countedLoops}},
		{name: "preallocate", passes: []func(*refiner, *ast.File){(*refiner).preallocate}},
		{name: "inline-leaves-1", passes: []func(*refiner, *ast.File){(*refiner).inlineLeaves}},
		{name: "safe-arith-1", passes: []func(*refiner, *ast.File){(*refiner).safeArith}},
		{name: "flatten-closures", passes: []func(*refiner, *ast.File){(*refiner).flattenClosures}},
		{name: "direct-state-vec", passes: []func(*refiner, *ast.File){(*refiner).directState, (*refiner).vecPointUpdate}},
		{name: "inline-leaves-2", passes: []func(*refiner, *ast.File){(*refiner).inlineLeaves}},
		{name: "safe-arith-2", passes: []func(*refiner, *ast.File){(*refiner).safeArith}},
		{name: "cse", passes: []func(*refiner, *ast.File){(*refiner).cse}},
		{name: "sink-defs", passes: []func(*refiner, *ast.File){(*refiner).sinkDefs}},
		{name: "conds-seeds", passes: []func(*refiner, *ast.File){(*refiner).simplifyConds, (*refiner).freshSeedGlobals}},
		{name: "in-place-1", needsPos: true, passes: []func(*refiner, *ast.File){(*refiner).inPlaceQuiet}},
		{name: "first-copy", passes: []func(*refiner, *ast.File){(*refiner).firstCopy}},
		{name: "in-place-2", needsPos: true, passes: []func(*refiner, *ast.File){(*refiner).inPlace}},
		{name: "linear-containers", needsPos: true, passes: []func(*refiner, *ast.File){(*refiner).linearContainers}},
		{name: "upsert", passes: []func(*refiner, *ast.File){(*refiner).upsert}},
		{name: "fast-dict-reads", passes: []func(*refiner, *ast.File){(*refiner).fastDictReads}},
		{name: "fieldwise", needsPos: true, passes: []func(*refiner, *ast.File){(*refiner).fieldwise}},
		{name: "post-local-1", passes: []func(*refiner, *ast.File){
			(*refiner).joins, (*refiner).replaceChains, (*refiner).fastBytes, (*refiner).fastKernels,
		}},
		{name: "sink-list-acc", needsPos: true, passes: []func(*refiner, *ast.File){(*refiner).sinkListAccumulators}},
		{name: "sink-builders", passes: []func(*refiner, *ast.File){(*refiner).sinkBuilders}},
		{name: "direct-writes", passes: []func(*refiner, *ast.File){(*refiner).directWrites, (*refiner).hoistLoopInvariants}},
		{name: "fast-index", passes: []func(*refiner, *ast.File){(*refiner).fastIndex}},
		{name: "post-local-2", passes: []func(*refiner, *ast.File){
			(*refiner).branchlessBitOps, (*refiner).stackFilled, (*refiner).elideChecks,
		}},
		{name: "verified-cleanup", passes: []func(*refiner, *ast.File){
			(*refiner).tidyPass, (*refiner).boundStack,
		}},
	}
	for i, batch := range pipeline {
		nextNeedsPos := i+1 < len(pipeline) && pipeline[i+1].needsPos
		runBatch(batch, nextNeedsPos)
	}
	if dirtyAST {
		return printFile(), counts, nil
	}
	return checkpointSrc, counts, nil // not formatted: whoever shows it to a person formats it
}
