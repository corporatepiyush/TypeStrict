// TypeStrict-specific codegraph intelligence and generated-Go refinement diagnostics.
//
// When auditing TypeStrict's own compiler packages (lang/compiler, lang/refine, lang/rt)
// or any TypeStrict-generated Go program (identified by `//ts:contract` or `"lang/rt"`),
// goaudit enriches `-graph` / `-json` with architecture-aware summaries:
//   - Stage-2 pass pipeline extraction & counter/AST-mutation mapping (lang/refine)
//   - Stage-1 compiler -> lang/rt emitted runtime surface map (lang/compiler)
//   - Runtime subsystem, compute kernel, unsafe, sync.Pool, and Trap audit (lang/rt)
//   - Generated-Go Stage-2 proof scorecard, ownership ratio, BCE/safeArith/kernel
//     coverage, and per-function refinement hotspot ranking (`//ts:contract` programs)
//
// Plus five targeted `ts` checks (gated strictly to TypeStrict-generated Go files so
// non-TypeStrict code sees zero noise) encoding real Stage-2 optimization gaps found
// while profiling the 123-program JetStream 3 + extended benchmark suite (Waves 7-10).
package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"io"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// ---- TypeStrict Role Detection & Comment Directives ----

// cancellableRT mirrors lang/refine/loops.go's exact set of lang/rt entrypoints that
// can construct a cancellable rt.Env (verified by lang/rt/cancel_test.go).
var cancellableRT = map[string]bool{
	"Both":         true,
	"Fork":         true,
	"Listening":    true,
	"Parallel":     true,
	"Scope":        true,
	"Scoped":       true,
	"Serve":        true,
	"Timeout_":     true,
	"Together":     true,
	"WithListener": true,
	"WithServer":   true,
}

// ownedContainerMethods are in-place mutating methods introduced by Stage-2 ownership
// proofs (lang/refine/unique.go, containers.go) and linear builder/list accumulators.
var ownedContainerMethods = map[string]bool{
	"AppendOwned":   true,
	"DropLastOwned": true,
	"InsertAtOwned": true,
	"Push":          true,
	"PushAll":       true,
	"Put":           true,
	"RemoveAtOwned": true,
	"RemoveOwned":   true,
	"ReverseOwned":  true,
	"SetOwned":      true,
	"SliceOwned":    true,
	"SortByOwned":   true,
	"SortedOwned":   true,
	"SwapOwned":     true,
	"TakeOwned":     true,
	"UpdateOwned":   true,
}

// copyingContainerMethods are persistent copying container methods on rt.List, rt.Dict,
// and rt.Bytes that Stage-2 ownership or byte-sinking passes aim to eliminate on hot paths.
var copyingContainerMethods = map[string]bool{
	"rt.List.Append":   true,
	"rt.List.Concat":   true,
	"rt.List.DropLast": true,
	"rt.List.InsertAt": true,
	"rt.List.RemoveAt": true,
	"rt.List.Reverse":  true,
	"rt.List.Set":      true,
	"rt.List.SortBy":   true,
	"rt.List.Swap":     true,
	"rt.List.Take":     true,
	"rt.List.Update":   true,
	"rt.Dict.Set":      true,
	"rt.Dict.Remove":   true,
	"rt.Bytes.Concat":  true,
}

// computeKernelCalls are the 4x-unrolled / zero-closure / stack-allocated compute,
// crypto, and datalog kernels added across lang/rt (Waves 8-10).
var computeKernelCalls = map[string]bool{
	"rt.AddFloats":        true,
	"rt.SubFloats":        true,
	"rt.MulFloats":        true,
	"rt.DivFloats":        true,
	"rt.MulAddFloats":     true,
	"rt.MulSubFloats":     true,
	"rt.DotFloats":        true,
	"rt.DotInts":          true,
	"rt.SumFloats":        true,
	"rt.SumInts":          true,
	"rt.SumMul3Floats":    true,
	"rt.MeanMul3Floats":   true,
	"rt.SumMagSqFloats":   true,
	"rt.SumSqDiffFloats":  true,
	"rt.MaxAbsDiffFloats": true,
	"rt.Mean":             true,
	"rt.Minimum":          true,
	"rt.Maximum":          true,
	"rt.AddInts":          true,
	"rt.SubInts":          true,
	"rt.RunningSumFloats": true,
	"rt.RunningSumInts":   true,
	"rt.SortedOwned":      true,
	"rt.SortedNumbers":    true,
	"rt.Sha256Concat2":    true,
	"rt.Sha256Concat3":    true,
	"rt.HmacSha256":       true,
	"rt.Bytes2":           true,
	"rt.Bytes3":           true,
	"rt.Bytes4":           true,
	"rt.GenerateBytes":    true,
	"rt.RepeatBytes":      true,
	"rt.ConcatBytes":      true,
	"rt.JoinOn":           true,
	"rt.Fixpoint":         true,
}

var checkedIntMethods = map[string]bool{
	"rt.Int.Add": true,
	"rt.Int.Sub": true,
	"rt.Int.Mul": true,
	"rt.Int.Div": true,
	"rt.Int.Mod": true,
}

// isTypeStrictGenerated reports whether u is a TypeStrict-generated Go program.
// It requires `//ts:contract` in a file header comment OR importing `"lang/rt"` in a
// non-compiler, non-refine, non-runtime, non-goaudit package.
func (u *unit) isTypeStrictGenerated() bool {
	if u.hasTSContract() {
		return true
	}
	if u.pkg != nil {
		name := u.pkg.Name()
		path := u.pkg.Path()
		if name == "rt" || name == "refine" || strings.HasSuffix(path, "/compiler") || strings.HasSuffix(path, "/refine") || strings.HasSuffix(path, "/rt") {
			return false
		}
	}
	// Do not misclassify goaudit's own non-contract testdata files (e.g. cases.go) unless
	// they carry `//ts:contract` or `var ctx__ rt.Env`.
	hasRTImport := false
	hasCtxGlobal := false
	for _, f := range u.files {
		for _, imp := range f.Imports {
			if imp.Path.Value == `"lang/rt"` {
				hasRTImport = true
			}
		}
		for _, d := range f.Decls {
			gd, ok := d.(*ast.GenDecl)
			if !ok || gd.Tok != token.VAR {
				continue
			}
			for _, sp := range gd.Specs {
				vs, ok := sp.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for _, id := range vs.Names {
					if id.Name == "ctx__" {
						hasCtxGlobal = true
					}
				}
			}
		}
	}
	return hasRTImport && hasCtxGlobal
}

func (u *unit) hasTSContract() bool {
	return u.tsContractVersion() != ""
}

func (u *unit) tsContractVersion() string {
	for _, f := range u.files {
		for _, cg := range f.Comments {
			for _, c := range cg.List {
				if rest, ok := strings.CutPrefix(strings.TrimSpace(c.Text), "//ts:contract"); ok {
					v := strings.TrimSpace(rest)
					if v == "" {
						return "1"
					}
					return v
				}
			}
		}
	}
	return ""
}

// unitHasCancellableRT reports whether any file in u invokes a cancellable lang/rt API
// (matching lang/refine/loops.go's elideChecks soundness predicate).
func (u *unit) unitHasCancellableRT() bool {
	cancellable := false
	for _, f := range u.files {
		ast.Inspect(f, func(n ast.Node) bool {
			if cancellable || n == nil {
				return false
			}
			sel, ok := n.(*ast.SelectorExpr)
			if !ok || !cancellableRT[sel.Sel.Name] {
				return true
			}
			if id, ok := sel.X.(*ast.Ident); ok {
				if pkg, ok := u.info.Uses[id].(*types.PkgName); ok && pkg.Imported().Path() == "lang/rt" {
					cancellable = true
					return false
				}
			}
			if sel.Sel.Name == "Fork" && typeName(u.typeOf(sel.X)) == "rt.Scope" {
				cancellable = true
				return false
			}
			return true
		})
	}
	return cancellable
}

// funcTSMeta extracts `//ts:pure` and `//ts:from <line>` attached above a FuncDecl.
// Note that Stage 1 may place `//line @/...` between `//ts:` lines and `func`, so we also
// scan comment groups ending shortly before `decl.Pos()`.
func (u *unit) funcTSMeta(decl *ast.FuncDecl) (pure bool, from string) {
	checkGroup := func(cg *ast.CommentGroup) {
		if cg == nil {
			return
		}
		for _, c := range cg.List {
			t := strings.TrimSpace(c.Text)
			if t == "//ts:pure" {
				pure = true
			} else if rest, ok := strings.CutPrefix(t, "//ts:from "); ok {
				from = strings.TrimSpace(rest)
			}
		}
	}
	checkGroup(decl.Doc)
	if pure && from != "" {
		return pure, from
	}
	// Check comments in the same file immediately preceding decl (across `//line` directives).
	declLine := u.fset.PositionFor(decl.Pos(), false).Line
	for _, f := range u.files {
		if decl.Pos() < f.Pos() || decl.Pos() > f.End() {
			continue
		}
		for _, cg := range f.Comments {
			endLine := u.fset.PositionFor(cg.End(), false).Line
			if endLine <= declLine && declLine-endLine <= 6 {
				checkGroup(cg)
			}
		}
	}
	return pure, from
}

// tsRole classifies a loaded unit inside the TypeStrict ecosystem, or "" for general Go.
func tsRole(u *unit, pkgName string) string {
	if u.pkg != nil {
		p := u.pkg.Path()
		if p == "lang/refine" || strings.HasSuffix(p, "/refine") || u.pkg.Name() == "refine" {
			if u.pkg.Scope().Lookup("Source") != nil && u.pkg.Scope().Lookup("refiner") != nil {
				return "refine"
			}
		}
		if p == "lang/rt" || strings.HasSuffix(p, "/rt") || u.pkg.Name() == "rt" {
			if u.pkg.Scope().Lookup("List") != nil && u.pkg.Scope().Lookup("Bytes") != nil {
				return "runtime"
			}
		}
		if p == "lang/compiler" || strings.HasSuffix(p, "/compiler") || pkgName == "./compiler" {
			if u.pkg.Scope().Lookup("emitter") != nil {
				return "compiler"
			}
		}
		if u.pkg.Scope().Lookup("emitter") != nil && u.pkg.Scope().Lookup("program") != nil {
			return "compiler"
		}
		if p == "lang/tools/dev" || strings.HasSuffix(p, "/tools/dev") || p == "lang/refine/tool" || strings.HasSuffix(p, "/refine/tool") || p == "goaudit" {
			return "tooling"
		}
	}
	if u.isTypeStrictGenerated() {
		return "generated"
	}
	return ""
}

// ---- TypeStrict Codegraph Report Types ----

type namedCount struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type refinePassMetric struct {
	Order               int      `json:"order"`
	Name                string   `json:"name"`
	File                string   `json:"file"`
	Line                int      `json:"line"`
	SLOC                int      `json:"sloc"`
	Cyclomatic          int      `json:"cyclomatic"`
	Cognitive           int      `json:"cognitive"`
	HelpersCalled       int      `json:"helpers_called"`
	Counters            []string `json:"counters,omitempty"`
	MutatesASTList      bool     `json:"mutates_ast_list,omitempty"`
	HandlesGenericIndex bool     `json:"handles_generic_index,omitempty"`
}

type compilerFileMetric struct {
	File           string `json:"file"`
	Functions      int    `json:"functions"`
	SLOC           int    `json:"sloc"`
	TotalCognitive int    `json:"total_cognitive"`
	EmittedRTCount int    `json:"emitted_rt_count"`
	DistinctRTSyms int    `json:"distinct_rt_syms"`
}

type compilerSurfaceMetric struct {
	Package        string               `json:"package"`
	Files          []compilerFileMetric `json:"files"`
	TotalEmittedRT int                  `json:"total_emitted_rt"`
	DistinctRTSyms int                  `json:"distinct_rt_syms"`
	TopEmittedRT   []namedCount         `json:"top_emitted_rt"`
}

type rtSubsystemMetric struct {
	Subsystem    string   `json:"subsystem"`
	Files        []string `json:"files"`
	ExportedAPIs int      `json:"exported_apis"`
	TrapSites    int      `json:"trap_sites,omitempty"`
	PoolSites    int      `json:"pool_sites,omitempty"`
	UnsafeSites  int      `json:"unsafe_sites,omitempty"`
}

type rtSite struct {
	File string `json:"file"`
	Line int    `json:"line"`
	Func string `json:"func"`
	Op   string `json:"op"`
}

type runtimeSurfaceMetric struct {
	Package           string              `json:"package"`
	Subsystems        []rtSubsystemMetric `json:"subsystems"`
	TotalExportedAPIs int                 `json:"total_exported_apis"`
	TotalTrapSites    int                 `json:"total_trap_sites"`
	TotalPoolSites    int                 `json:"total_pool_sites"`
	UnsafeSites       []rtSite            `json:"unsafe_sites,omitempty"`
	GenericTypes      int                 `json:"generic_types"`
	FatGenericStructs []string            `json:"fat_generic_structs,omitempty"`
}

type generatedFuncHotspot struct {
	Name             string `json:"name"`
	Line             int    `json:"line"`
	TSFrom           string `json:"ts_from,omitempty"`
	Pure             bool   `json:"pure,omitempty"`
	CalledInLoop     bool   `json:"called_in_loop,omitempty"`
	CopyInLoop       int    `json:"copy_in_loop,omitempty"`
	CheckedIntInLoop int    `json:"checked_int_in_loop,omitempty"`
	ListAtInLoop     int    `json:"list_at_in_loop,omitempty"`
	ResidualIIFE     int    `json:"residual_iife,omitempty"`
	CheckPollInLoop  int    `json:"check_poll_in_loop,omitempty"`
	Score            int    `json:"score"`
}

type generatedProgramMetric struct {
	Package               string                 `json:"package"`
	ContractVersion       string                 `json:"contract_version,omitempty"`
	Cancellable           bool                   `json:"cancellable"`
	ProofsApplied         map[string]int         `json:"proofs_applied,omitempty"`
	TotalFuncs            int                    `json:"total_funcs"`
	PureFuncs             int                    `json:"pure_funcs"`
	LoopCalledFuncs       int                    `json:"loop_called_funcs"`
	SumTypes              int                    `json:"sum_types"`
	SumCases              int                    `json:"sum_cases"`
	TypeSwitches          int                    `json:"type_switches"`
	MonadMethods          int                    `json:"monad_methods"`
	NonIIFEClosures       int                    `json:"non_iife_closures"`
	OwnedUpdates          int                    `json:"owned_updates"`
	CopyingUpdates        int                    `json:"copying_updates"`
	CopyingUpdatesInLoops int                    `json:"copying_updates_in_loops"`
	OwnershipRatio        float64                `json:"ownership_ratio"`
	DirectSliceReads      int                    `json:"direct_slice_reads"`
	DirectSliceWrites     int                    `json:"direct_slice_writes"`
	CheckedListReads      int                    `json:"checked_list_reads"`
	CheckedIntOps         int                    `json:"checked_int_ops"`
	CheckedIntOpsInLoops  int                    `json:"checked_int_ops_in_loops"`
	CheckPollsTotal       int                    `json:"check_polls_total"`
	CheckPollsInLoops     int                    `json:"check_polls_in_loops"`
	ResidualIIFEs         int                    `json:"residual_iifes"`
	ResidualZipWith       int                    `json:"residual_zipwith"`
	ResidualSha256Concat  int                    `json:"residual_sha256_concat"`
	GlobalSeedMutators    int                    `json:"global_seed_mutators"`
	ComputeKernelsUsed    []namedCount           `json:"compute_kernels_used,omitempty"`
	Hotspots              []generatedFuncHotspot `json:"hotspots,omitempty"`
}

type tsContractDiff struct {
	RTExportedCount   int      `json:"rt_exported_count"`
	Stage1Emitted     int      `json:"stage1_emitted_count"`
	Stage2Synthesized int      `json:"stage2_synthesized_count"`
	BothStages        int      `json:"both_stages_count"`
	MissingInRT       []string `json:"missing_in_rt,omitempty"`
	Stage2OnlyKernels []string `json:"stage2_only_kernels,omitempty"`
}

type toolingSurfaceMetric struct {
	Package      string       `json:"package"`
	Commands     []string     `json:"commands,omitempty"`
	Subprocesses []namedCount `json:"subprocesses,omitempty"`
	FileIOSites  int          `json:"file_io_sites"`
}

type typestrictReport struct {
	Roles               map[string]string        `json:"roles"`
	RefinePipeline      []refinePassMetric       `json:"refine_pipeline,omitempty"`
	UnwiredRefinePasses []string                 `json:"unwired_refine_passes,omitempty"`
	CompilerSurface     *compilerSurfaceMetric   `json:"compiler_surface,omitempty"`
	RuntimeSurface      *runtimeSurfaceMetric    `json:"runtime_surface,omitempty"`
	ContractDiff        *tsContractDiff          `json:"contract_diff,omitempty"`
	ToolingSurfaces     []toolingSurfaceMetric   `json:"tooling_surfaces,omitempty"`
	GeneratedPrograms   []generatedProgramMetric `json:"generated_programs,omitempty"`
}

// buildTypeStrictReport constructs project-specific codegraph metrics whenever any loaded
// unit belongs to TypeStrict (compiler, refine, rt, tooling, or generated Go). Returns nil otherwise.
func buildTypeStrictReport(units []*unit, names []string, fnMetrics map[*ast.FuncDecl]funcMetric) *typestrictReport {
	roles := map[string]string{}
	for idx, u := range units {
		if r := tsRole(u, names[idx]); r != "" {
			roles[names[idx]] = r
		}
	}
	if len(roles) == 0 {
		return nil
	}
	rep := &typestrictReport{Roles: roles}
	var stage1Syms, stage2Syms, rtExported map[string]bool
	for idx, u := range units {
		pkgName := names[idx]
		switch roles[pkgName] {
		case "refine":
			var unwired []string
			rep.RefinePipeline, unwired = analyzeRefinePipeline(u, fnMetrics)
			rep.UnwiredRefinePasses = unwired
			stage2Syms = collectRefineRTSymbols(u)
		case "compiler":
			rep.CompilerSurface, stage1Syms = analyzeCompilerSurface(u, pkgName, fnMetrics)
		case "runtime":
			rep.RuntimeSurface, rtExported = analyzeRuntimeSurface(u, pkgName)
		case "tooling":
			rep.ToolingSurfaces = append(rep.ToolingSurfaces, analyzeToolingSurface(u, pkgName))
		case "generated":
			rep.GeneratedPrograms = append(rep.GeneratedPrograms, analyzeGeneratedProgram(u, pkgName))
		}
	}
	if rtExported != nil && (stage1Syms != nil || stage2Syms != nil) {
		rep.ContractDiff = computeTSContractDiff(stage1Syms, stage2Syms, rtExported)
	}
	return rep
}

// ---- 1. Stage-2 Refiner Pipeline Extractor (lang/refine) ----

func analyzeRefinePipeline(u *unit, fnMetrics map[*ast.FuncDecl]funcMetric) ([]refinePassMetric, []string) {
	// Locate `func Source(...)` and extract the ordered `[]func(*refiner, *ast.File){ ... }` pass list.
	var sourceDecl *ast.FuncDecl
	methods := map[string]*ast.FuncDecl{}
	for _, decl := range u.funcs {
		if decl.Recv == nil && decl.Name.Name == "Source" {
			sourceDecl = decl
		}
		if decl.Recv != nil && len(decl.Recv.List) > 0 && strings.Contains(text(decl.Recv.List[0].Type), "refiner") {
			methods[decl.Name.Name] = decl
		}
	}
	if sourceDecl == nil || sourceDecl.Body == nil {
		return nil, nil
	}
	var passNames []string
	ast.Inspect(sourceDecl.Body, func(n ast.Node) bool {
		lit, ok := n.(*ast.CompositeLit)
		if !ok {
			return true
		}
		arr, isArr := lit.Type.(*ast.ArrayType)
		if !isArr || len(lit.Elts) < 5 {
			return true
		}
		// Support both batched `[]passBatch{ {..., passes: []func(*refiner, *ast.File){...}}, ... }`
		// and legacy flat `[]func(*refiner, *ast.File){ (*refiner).passA, ... }`.
		if id, ok := arr.Elt.(*ast.Ident); ok && id.Name == "passBatch" {
			var names []string
			for _, elt := range lit.Elts {
				batchLit, ok := elt.(*ast.CompositeLit)
				if !ok {
					continue
				}
				for _, field := range batchLit.Elts {
					kv, ok := field.(*ast.KeyValueExpr)
					if !ok || text(kv.Key) != "passes" {
						continue
					}
					passSlice, ok := kv.Value.(*ast.CompositeLit)
					if !ok {
						continue
					}
					for _, pElt := range passSlice.Elts {
						if sel, ok := pElt.(*ast.SelectorExpr); ok && strings.Contains(text(sel.X), "refiner") {
							names = append(names, sel.Sel.Name)
						}
					}
				}
			}
			if len(names) > len(passNames) {
				passNames = names
			}
			return false
		}
		var names []string
		for _, elt := range lit.Elts {
			if sel, ok := elt.(*ast.SelectorExpr); ok && strings.Contains(text(sel.X), "refiner") {
				names = append(names, sel.Sel.Name)
			}
		}
		if len(names) > len(passNames) {
			passNames = names
		}
		return true
	})

	// Helper to collect statically reachable declarations and their lexically nested
	// function literals from a pass method inside lang/refine. Skipping dynamic callback
	// edges (e.g. `eachList` invoking other passes' closures) keeps each pass's helper
	// and counter attribution razor-sharp.
	collectReachable := func(root *ast.FuncDecl) []fnBody {
		if u.cg == nil || root == nil {
			return nil
		}
		seen := map[fnBody]bool{root: true}
		queue := []fnBody{root}
		addLexicalLits := func(b fnBody) {
			body := bodyOf(b)
			if body == nil {
				return
			}
			ast.Inspect(body, func(n ast.Node) bool {
				if lit, ok := n.(*ast.FuncLit); ok && lit.Body != nil && !seen[lit] {
					seen[lit] = true
					queue = append(queue, lit)
				}
				return true
			})
		}
		addLexicalLits(root)
		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]
			for _, e := range u.cg.out[cur] {
				if e.isDynamic {
					continue
				}
				if !seen[e.to] {
					seen[e.to] = true
					queue = append(queue, e.to)
					addLexicalLits(e.to)
				}
			}
		}
		out := make([]fnBody, 0, len(seen))
		for b := range seen {
			out = append(out, b)
		}
		return out
	}

	var out []refinePassMetric
	for i, name := range passNames {
		decl := methods[name]
		if decl == nil {
			continue
		}
		p := u.fset.PositionFor(decl.Pos(), false)
		fm := fnMetrics[decl]
		reach := collectReachable(decl)
		counterSet := map[string]bool{}
		mutatesList := false
		handlesGeneric := false
		helpers := 0
		for _, b := range reach {
			if b != fnBody(decl) {
				if _, isDecl := b.(*ast.FuncDecl); isDecl {
					helpers++
				}
			}
			body := bodyOf(b)
			if body == nil {
				continue
			}
			ast.Inspect(body, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.IndexExpr:
					// Match `r.counts["key"]`
					if sel, ok := x.X.(*ast.SelectorExpr); ok && sel.Sel.Name == "counts" {
						if lit, ok := x.Index.(*ast.BasicLit); ok && lit.Kind == token.STRING {
							if s, err := strconv.Unquote(lit.Value); err == nil {
								counterSet[s] = true
							}
						}
					}
				case *ast.CallExpr:
					if u.named(x, "slices.Delete", "slices.DeleteFunc", "slices.Insert", "slices.Replace", "eachList") {
						mutatesList = true
					}
					if u.named(x, "rtCallName") {
						handlesGeneric = true
					}
				case *ast.TypeAssertExpr:
					tStr := text(x.Type)
					if strings.Contains(tStr, "IndexExpr") || strings.Contains(tStr, "IndexListExpr") {
						handlesGeneric = true
					}
				case *ast.CaseClause:
					for _, ce := range x.List {
						tStr := text(ce)
						if strings.Contains(tStr, "IndexExpr") || strings.Contains(tStr, "IndexListExpr") {
							handlesGeneric = true
						}
					}
				}
				return true
			})
		}
		var counters []string
		for k := range counterSet {
			counters = append(counters, k)
		}
		slices.Sort(counters)
		out = append(out, refinePassMetric{
			Order:               i + 1,
			Name:                name,
			File:                filepath.Base(p.Filename),
			Line:                p.Line,
			SLOC:                fm.SLOC,
			Cyclomatic:          fm.Cyclomatic,
			Cognitive:           fm.Cognitive,
			HelpersCalled:       helpers,
			Counters:            counters,
			MutatesASTList:      mutatesList,
			HandlesGenericIndex: handlesGeneric,
		})
	}
	// Detect any `func (*refiner) pass(file *ast.File)` method never wired into Source and
	// never called by any wired pass or Source.
	wired := map[string]bool{}
	for _, name := range passNames {
		wired[name] = true
	}
	var unwired []string
	for name, decl := range methods {
		if wired[name] {
			continue
		}
		// Match top-level pass signature: `func (r *refiner) X(file *ast.File)` (1 param *ast.File, 0 results).
		if decl.Type.Results != nil && len(decl.Type.Results.List) > 0 {
			continue
		}
		if decl.Type.Params == nil || len(decl.Type.Params.List) != 1 || len(decl.Type.Params.List[0].Names) > 1 {
			continue
		}
		if typeName(u.typeOf(decl.Type.Params.List[0].Type)) != "ast.File" {
			continue
		}
		if u.cg != nil && u.cg.fanIn[decl] == 0 {
			unwired = append(unwired, name)
		}
	}
	slices.Sort(unwired)
	return out, unwired
}

// collectRefineRTSymbols scans Stage-2 (`lang/refine`) for all `rt.<Sym>` runtime symbols
// synthesized into rewritten ASTs (via `&ast.SelectorExpr{X: ident("rt"), Sel: ident("Sym")}`,
// `rtCall("Sym")`, or string constants).
func collectRefineRTSymbols(u *unit) map[string]bool {
	syms := map[string]bool{}
	for _, f := range u.files {
		fname := filepath.Base(u.fset.PositionFor(f.Pos(), false).Filename)
		if strings.HasSuffix(fname, "_test.go") {
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.CompositeLit:
				// Match `&ast.SelectorExpr{X: ident("rt"), Sel: ident("RepeatBytes")}`
				if !strings.HasSuffix(text(x.Type), "SelectorExpr") {
					return true
				}
				var isRT bool
				var selName string
				for _, elt := range x.Elts {
					kv, ok := elt.(*ast.KeyValueExpr)
					if !ok {
						continue
					}
					k, ok := kv.Key.(*ast.Ident)
					if !ok {
						continue
					}
					if k.Name == "X" && isIdentLitCall(kv.Value, "rt") {
						isRT = true
					}
					if k.Name == "Sel" {
						selName = identLitArg(kv.Value)
					}
				}
				if isRT && len(selName) > 0 && selName[0] >= 'A' && selName[0] <= 'Z' {
					syms[selName] = true
				}
			case *ast.CallExpr:
				if fn := u.name(x); (fn == "rtCall" || fn == "rtSel") && len(x.Args) > 0 {
					if lit, ok := x.Args[0].(*ast.BasicLit); ok && lit.Kind == token.STRING {
						if s, err := strconv.Unquote(lit.Value); err == nil && len(s) > 0 && s[0] >= 'A' && s[0] <= 'Z' {
							syms[s] = true
						}
					}
				}
			}
			return true
		})
	}
	return syms
}

func isIdentLitCall(e ast.Expr, want string) bool {
	return identLitArg(e) == want
}

func identLitArg(e ast.Expr) string {
	c, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok || len(c.Args) != 1 {
		return ""
	}
	lit, ok := c.Args[0].(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return ""
	}
	s, err := strconv.Unquote(lit.Value)
	if err != nil {
		return ""
	}
	return s
}

func computeTSContractDiff(stage1, stage2, rtExported map[string]bool) *tsContractDiff {
	diff := &tsContractDiff{
		RTExportedCount:   len(rtExported),
		Stage1Emitted:     len(stage1),
		Stage2Synthesized: len(stage2),
	}
	allEmitted := map[string]bool{}
	for s := range stage1 {
		allEmitted[s] = true
		if stage2[s] {
			diff.BothStages++
		}
	}
	for s := range stage2 {
		allEmitted[s] = true
		if !stage1[s] && rtExported[s] {
			diff.Stage2OnlyKernels = append(diff.Stage2OnlyKernels, "rt."+s)
		}
	}
	for s := range allEmitted {
		if !rtExported[s] {
			diff.MissingInRT = append(diff.MissingInRT, "rt."+s)
		}
	}
	slices.Sort(diff.MissingInRT)
	slices.Sort(diff.Stage2OnlyKernels)
	return diff
}

// analyzeToolingSurface maps CLI subcommands, external subprocess targets, and file I/O
// density in TypeStrict tooling packages (`lang/tools/dev`, `tools/goaudit`, `lang/refine/tool`).
func analyzeToolingSurface(u *unit, pkgName string) toolingSurfaceMetric {
	m := toolingSurfaceMetric{Package: pkgName}
	subprocs := map[string]int{}
	cmdSet := map[string]bool{}
	for _, f := range u.files {
		fname := filepath.Base(u.fset.PositionFor(f.Pos(), false).Filename)
		if strings.HasSuffix(fname, "_test.go") {
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.ValueSpec:
				for i, id := range x.Names {
					if id.Name == "commands" && i < len(x.Values) {
						if lit, ok := x.Values[i].(*ast.CompositeLit); ok {
							for _, elt := range lit.Elts {
								if kv, ok := elt.(*ast.KeyValueExpr); ok {
									if bl, ok := kv.Key.(*ast.BasicLit); ok && bl.Kind == token.STRING {
										if s, err := strconv.Unquote(bl.Value); err == nil {
											cmdSet[s] = true
										}
									}
								}
							}
						}
					}
				}
			case *ast.CallExpr:
				callee := u.name(x)
				switch callee {
				case "exec.Command", "exec.CommandContext":
					argIdx := 0
					if callee == "exec.CommandContext" {
						argIdx = 1
					}
					if argIdx < len(x.Args) {
						subprocs[procArgLabel(x.Args[argIdx])]++
					}
				case "command", "execute":
					// dev harness helpers: command(dir, env, name, ...) / execute(dir, env, limit, stdin, name, ...)
					argIdx := 2
					if callee == "execute" {
						argIdx = 4
					}
					if argIdx < len(x.Args) {
						subprocs[procArgLabel(x.Args[argIdx])]++
					}
				case "os.ReadFile", "os.WriteFile", "os.Open", "os.Create", "os.OpenFile", "os.Stat", "os.ReadDir", "os.RemoveAll", "os.MkdirAll":
					m.FileIOSites++
				}
			}
			return true
		})
	}
	m.Commands = sortedKeys(cmdSet)
	m.Subprocesses = sortedNamedCounts(subprocs, 12)
	return m
}

func procArgLabel(e ast.Expr) string {
	if lit, ok := ast.Unparen(e).(*ast.BasicLit); ok && lit.Kind == token.STRING {
		if s, err := strconv.Unquote(lit.Value); err == nil && s != "" {
			return filepath.Base(s)
		}
	}
	return "<dynamic:" + text(e) + ">"
}

// ---- 2. Stage-1 Compiler -> Runtime Surface Extractor (lang/compiler) ----

var rtSymbolPattern = regexp.MustCompile(`\brt\.([A-Z][A-Za-z0-9_]*)\b`)

func analyzeCompilerSurface(u *unit, pkgName string, fnMetrics map[*ast.FuncDecl]funcMetric) (*compilerSurfaceMetric, map[string]bool) {
	fileStats := map[string]*compilerFileMetric{}
	fileSyms := map[string]map[string]bool{}
	globalSyms := map[string]int{}
	plainSyms := map[string]bool{}
	totalEmitted := 0

	for _, f := range u.files {
		fname := filepath.Base(u.fset.PositionFor(f.Pos(), false).Filename)
		if strings.HasSuffix(fname, "_test.go") {
			continue
		}
		fs := &compilerFileMetric{File: fname}
		fileStats[fname] = fs
		fileSyms[fname] = map[string]bool{}

		for _, d := range f.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Body != nil {
				fs.Functions++
				fm := fnMetrics[fn]
				fs.SLOC += fm.SLOC
				fs.TotalCognitive += fm.Cognitive
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			s, err := strconv.Unquote(lit.Value)
			if err != nil || !strings.Contains(s, "rt.") {
				return true
			}
			for _, m := range rtSymbolPattern.FindAllStringSubmatch(s, -1) {
				sym := "rt." + m[1]
				globalSyms[sym]++
				plainSyms[m[1]] = true
				fileSyms[fname][sym] = true
				fs.EmittedRTCount++
				totalEmitted++
			}
			return true
		})
		fs.DistinctRTSyms = len(fileSyms[fname])
	}

	var files []compilerFileMetric
	for _, fs := range fileStats {
		files = append(files, *fs)
	}
	slices.SortFunc(files, func(a, b compilerFileMetric) int {
		if a.TotalCognitive != b.TotalCognitive {
			return b.TotalCognitive - a.TotalCognitive
		}
		return strings.Compare(a.File, b.File)
	})
	if len(files) > 15 {
		files = files[:15]
	}

	topRT := sortedNamedCounts(globalSyms, 20)
	return &compilerSurfaceMetric{
		Package:        pkgName,
		Files:          files,
		TotalEmittedRT: totalEmitted,
		DistinctRTSyms: len(globalSyms),
		TopEmittedRT:   topRT,
	}, plainSyms
}

// ---- 3. Runtime Kernel & Safety Audit Extractor (lang/rt) ----

func classifyRTSubsystem(filename string) string {
	switch filename {
	case "kernels.go", "sort.go", "generate.go":
		return "compute-kernels"
	case "collections.go", "dict.go", "pool.go":
		return "collections"
	case "bytes.go", "builder.go", "text.go", "secret.go":
		return "bytes-crypto"
	case "stream.go":
		return "streams"
	case "datalog.go", "logic.go":
		return "datalog-logic"
	case "effects.go", "env.go", "files.go", "files_extra.go", "time.go", "net.go", "socket.go", "routes.go":
		return "effects-io"
	case "tasks.go":
		return "concurrency-stm"
	case "grammar.go", "lex.go", "parse.go", "regex.go", "show.go":
		return "grammar-lex-parse"
	case "ints.go", "bits.go", "math.go", "number.go", "narrow.go":
		return "ints-math-bits"
	case "testing.go", "trace.go":
		return "testing-trace"
	default:
		return "core-types"
	}
}

func analyzeRuntimeSurface(u *unit, pkgName string) (*runtimeSurfaceMetric, map[string]bool) {
	subs := map[string]*rtSubsystemMetric{}
	getSub := func(name string) *rtSubsystemMetric {
		if subs[name] == nil {
			subs[name] = &rtSubsystemMetric{Subsystem: name}
		}
		return subs[name]
	}
	res := &runtimeSurfaceMetric{Package: pkgName}
	exported := map[string]bool{}
	if u.pkg != nil {
		for _, name := range u.pkg.Scope().Names() {
			if len(name) > 0 && name[0] >= 'A' && name[0] <= 'Z' {
				exported[name] = true
			}
		}
	}

	for _, f := range u.files {
		fname := filepath.Base(u.fset.PositionFor(f.Pos(), false).Filename)
		if strings.HasSuffix(fname, "_test.go") {
			continue
		}
		subName := classifyRTSubsystem(fname)
		sub := getSub(subName)
		sub.Files = append(sub.Files, fname)

		for _, d := range f.Decls {
			switch x := d.(type) {
			case *ast.FuncDecl:
				if x.Name.IsExported() {
					sub.ExportedAPIs++
					res.TotalExportedAPIs++
				}
			case *ast.GenDecl:
				if x.Tok != token.TYPE {
					continue
				}
				for _, sp := range x.Specs {
					ts, ok := sp.(*ast.TypeSpec)
					if !ok {
						continue
					}
					if ts.Name.IsExported() {
						sub.ExportedAPIs++
						res.TotalExportedAPIs++
					}
					if ts.TypeParams != nil && len(ts.TypeParams.List) > 0 {
						res.GenericTypes++
						if isFatGenericEffectStruct(u, ts) {
							res.FatGenericStructs = append(res.FatGenericStructs, ts.Name.Name)
						}
					}
				}
			}
		}

		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.CallExpr:
				if u.named(x, "Trap", "rt.Trap") {
					sub.TrapSites++
					res.TotalTrapSites++
				}
				if isUnsafeCall(u, x) || isUnsafePointerConv(u, x) {
					sub.UnsafeSites++
					p := u.fset.PositionFor(x.Pos(), false)
					fn := ""
					if enc := u.function(x); enc != nil {
						fn = u.bodyName(enc)
					}
					op := unsafeOpName(u, x)
					res.UnsafeSites = append(res.UnsafeSites, rtSite{
						File: fname, Line: p.Line, Func: fn, Op: op,
					})
				}
			case *ast.CompositeLit:
				if typeName(u.typeOf(x)) == "sync.Pool" {
					sub.PoolSites++
					res.TotalPoolSites++
				}
			}
			return true
		})
	}

	for _, s := range subs {
		slices.Sort(s.Files)
		res.Subsystems = append(res.Subsystems, *s)
	}
	slices.SortFunc(res.Subsystems, func(a, b rtSubsystemMetric) int {
		if a.ExportedAPIs != b.ExportedAPIs {
			return b.ExportedAPIs - a.ExportedAPIs
		}
		return strings.Compare(a.Subsystem, b.Subsystem)
	})
	slices.Sort(res.FatGenericStructs)
	return res, exported
}

// isUnsafeCall reports calls into Go's `unsafe` package builtins (unsafe.Slice,
// unsafe.String, unsafe.StringData, unsafe.SliceData, unsafe.Add), excluding pure
// compile-time queries Sizeof/Alignof/Offsetof.
func isUnsafeCall(u *unit, c *ast.CallExpr) bool {
	sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr)
	if !ok {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	if !ok {
		return false
	}
	pkg, ok := u.info.Uses[id].(*types.PkgName)
	if !ok || pkg.Imported().Path() != "unsafe" {
		return false
	}
	switch sel.Sel.Name {
	case "Slice", "String", "StringData", "SliceData", "Add":
		return true
	}
	return false
}

func unsafeOpName(u *unit, c *ast.CallExpr) string {
	if sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr); ok {
		if id, ok := sel.X.(*ast.Ident); ok {
			if pkg, ok := u.info.Uses[id].(*types.PkgName); ok && pkg.Imported().Path() == "unsafe" {
				return "unsafe." + sel.Sel.Name
			}
		}
	}
	return text(c.Fun)
}

// ---- 4. Generated-Go Refinement Scorecard Extractor (`//ts:contract`) ----

var proofsAppliedPrefix = "// Stage-2 proofs applied:"

func parseStage2Proofs(u *unit) map[string]int {
	proofs := map[string]int{}
	for _, f := range u.files {
		for _, cg := range f.Comments {
			for _, c := range cg.List {
				rest, ok := strings.CutPrefix(strings.TrimSpace(c.Text), proofsAppliedPrefix)
				if !ok {
					continue
				}
				for part := range strings.SplitSeq(rest, ",") {
					k, v, ok := strings.Cut(strings.TrimSpace(part), "=")
					if !ok {
						continue
					}
					if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
						proofs[strings.TrimSpace(k)] = n
					}
				}
			}
		}
	}
	if len(proofs) == 0 {
		return nil
	}
	return proofs
}

func analyzeGeneratedProgram(u *unit, pkgName string) generatedProgramMetric {
	displayName := pkgName
	if len(u.files) == 1 {
		if fname := filepath.Base(u.fset.PositionFor(u.files[0].Pos(), false).Filename); fname != "" && fname != "." {
			displayName = fname
		}
	}
	gp := generatedProgramMetric{
		Package:         displayName,
		ContractVersion: u.tsContractVersion(),
		Cancellable:     u.unitHasCancellableRT(),
		ProofsApplied:   parseStage2Proofs(u),
	}
	kernelCounts := map[string]int{}

	// Count sum types and sum cases via `//ts:sum` and `//ts:case`.
	for _, f := range u.files {
		for _, cg := range f.Comments {
			for _, c := range cg.List {
				t := strings.TrimSpace(c.Text)
				if strings.HasPrefix(t, "//ts:sum ") {
					gp.SumTypes++
				} else if strings.HasPrefix(t, "//ts:case ") {
					gp.SumCases++
				}
			}
		}
	}

	// Compute functions called inside loops of callers (transitive loop hotness).
	loopCalled := map[*ast.FuncDecl]bool{}
	if u.cg != nil {
		for _, b := range u.cg.bodies {
			for _, e := range u.cg.out[b] {
				if e.inLoop {
					if d, ok := e.to.(*ast.FuncDecl); ok {
						loopCalled[d] = true
					}
				}
			}
		}
	}

	var hotspots []generatedFuncHotspot
	for _, f := range u.files {
		for _, d := range f.Decls {
			decl, ok := d.(*ast.FuncDecl)
			if !ok || decl.Body == nil {
				continue
			}
			// Skip compiler-generated boilerplate methods (`isU__*`, `Tag__()`, `Rank__()`) from hotspot totals.
			if decl.Recv != nil && (strings.HasPrefix(decl.Name.Name, "isU__") || decl.Name.Name == "Tag__" || decl.Name.Name == "Rank__") {
				continue
			}
			if decl.Recv != nil && len(decl.Recv.List) > 0 && strings.Contains(text(decl.Recv.List[0].Type), "__monad") {
				gp.MonadMethods++
			}
			gp.TotalFuncs++
			pure, from := u.funcTSMeta(decl)
			if pure {
				gp.PureFuncs++
			}
			inHotCaller := loopCalled[decl]
			if inHotCaller {
				gp.LoopCalledFuncs++
			}
			hs := generatedFuncHotspot{
				Name:         u.bodyName(decl),
				Line:         u.fset.PositionFor(decl.Pos(), false).Line,
				TSFrom:       from,
				Pure:         pure,
				CalledInLoop: inHotCaller,
			}

			ast.Inspect(decl.Body, func(n ast.Node) bool {
				if n == nil {
					return false
				}
				switch x := n.(type) {
				case *ast.TypeSwitchStmt:
					gp.TypeSwitches++
				case *ast.FuncLit:
					if call, isCall := u.parent[x].(*ast.CallExpr); !isCall || ast.Unparen(call.Fun) != x {
						gp.NonIIFEClosures++
					}
				case *ast.CallExpr:
					hot := u.inLoop(x) || inHotCaller
					callee := u.name(x)
					// Check immediately-invoked FuncLit (residual IIFE).
					if _, isLit := ast.Unparen(x.Fun).(*ast.FuncLit); isLit {
						gp.ResidualIIFEs++
						hs.ResidualIIFE++
					}
					if _, method := methodOn(x); method != "" && ownedContainerMethods[method] {
						gp.OwnedUpdates++
					}
					if copyingContainerMethods[callee] {
						gp.CopyingUpdates++
						if hot {
							gp.CopyingUpdatesInLoops++
							hs.CopyInLoop++
						}
					}
					if callee == "rt.List.At" || callee == "rt.List.Get" {
						gp.CheckedListReads++
						if hot {
							hs.ListAtInLoop++
						}
					}
					if checkedIntMethods[callee] {
						gp.CheckedIntOps++
						if hot {
							gp.CheckedIntOpsInLoops++
							hs.CheckedIntInLoop++
						}
					}
					if computeKernelCalls[callee] {
						kernelCounts[callee]++
					}
					if callee == "rt.Check" {
						gp.CheckPollsTotal++
						if hot {
							gp.CheckPollsInLoops++
							hs.CheckPollInLoop++
						}
					}
					if isUnfusedZipWithKernel(u, x) {
						gp.ResidualZipWith++
					}
					if isUnfusedSha256Concat(u, x) {
						gp.ResidualSha256Concat++
					}
					if isGlobalSeedToMutatorCall(u, x) {
						gp.GlobalSeedMutators++
					}
				case *ast.IndexExpr:
					// Count direct `xs.Items[i]` slice reads vs writes (from Stage-2 BCE & directWrites).
					if sel, ok := ast.Unparen(x.X).(*ast.SelectorExpr); ok && sel.Sel.Name == "Items" {
						if isIndexAssigned(u, x) {
							gp.DirectSliceWrites++
						} else {
							gp.DirectSliceReads++
						}
					}
				}
				return true
			})

			hs.Score = hs.CopyInLoop*10 + hs.ResidualIIFE*6 + hs.CheckedIntInLoop*4 + hs.CheckPollInLoop*3 + hs.ListAtInLoop*2
			if hs.Score > 0 {
				hotspots = append(hotspots, hs)
			}
		}
	}

	if totalUpd := gp.OwnedUpdates + gp.CopyingUpdates; totalUpd > 0 {
		gp.OwnershipRatio = float64(gp.OwnedUpdates) / float64(totalUpd)
	}
	gp.ComputeKernelsUsed = sortedNamedCounts(kernelCounts, 12)
	slices.SortFunc(hotspots, func(a, b generatedFuncHotspot) int {
		if a.Score != b.Score {
			return b.Score - a.Score
		}
		return strings.Compare(a.Name, b.Name)
	})
	if len(hotspots) > 10 {
		hotspots = hotspots[:10]
	}
	gp.Hotspots = hotspots
	return gp
}

func isIndexAssigned(u *unit, idx *ast.IndexExpr) bool {
	if a, ok := u.parent[idx].(*ast.AssignStmt); ok {
		for _, l := range a.Lhs {
			if l == ast.Expr(idx) {
				return true
			}
		}
	}
	return false
}

func sortedNamedCounts(m map[string]int, limit int) []namedCount {
	out := make([]namedCount, 0, len(m))
	for k, v := range m {
		out = append(out, namedCount{Name: k, Count: v})
	}
	slices.SortFunc(out, func(a, b namedCount) int {
		if a.Count != b.Count {
			return b.Count - a.Count
		}
		return strings.Compare(a.Name, b.Name)
	})
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}

// ---- Human-Readable TypeStrict `-graph` Rendering ----

func writeTypeStrictReport(ts *typestrictReport, out io.Writer) {
	if ts == nil {
		return
	}
	if len(ts.RefinePipeline) > 0 {
		fmt.Fprintln(out, "\n== TypeStrict Stage-2 Refinement Pipeline (lang/refine) ==")
		fmt.Fprintf(out, "%3s %-22s %-14s %5s %5s %4s %4s %s\n",
			"#", "pass", "file", "cogn", "cyclo", "hlp", "mut", "counters")
		for _, p := range ts.RefinePipeline {
			mut := ""
			if p.MutatesASTList {
				mut = "ast"
			}
			fmt.Fprintf(out, "%3d %-22s %-14s %5d %5d %4d %4s %s\n",
				p.Order, p.Name, p.File, p.Cognitive, p.Cyclomatic, p.HelpersCalled, mut, strings.Join(p.Counters, ", "))
		}
		if len(ts.UnwiredRefinePasses) > 0 {
			fmt.Fprintf(out, "  [WARNING] unwired (*refiner) passes: %s\n", strings.Join(ts.UnwiredRefinePasses, ", "))
		}
	}
	if cd := ts.ContractDiff; cd != nil {
		fmt.Fprintf(out, "\n== TypeStrict Compiler <-> Refiner <-> Runtime Contract Diff ==\n")
		fmt.Fprintf(out, "  lang/rt exported: %d | Stage-1 emitted: %d | Stage-2 synthesized: %d | shared: %d\n",
			cd.RTExportedCount, cd.Stage1Emitted, cd.Stage2Synthesized, cd.BothStages)
		if len(cd.Stage2OnlyKernels) > 0 {
			fmt.Fprintf(out, "  Stage-2 optimization-only rt.* kernels (%d): %s\n",
				len(cd.Stage2OnlyKernels), strings.Join(cd.Stage2OnlyKernels[:min(12, len(cd.Stage2OnlyKernels))], ", "))
		}
		if len(cd.MissingInRT) > 0 {
			fmt.Fprintf(out, "  [WARNING] emitted rt.* missing from lang/rt (%d): %s\n",
				len(cd.MissingInRT), strings.Join(cd.MissingInRT, ", "))
		} else {
			fmt.Fprintln(out, "  contract status: OK (every emitted/synthesized rt.* symbol exists in lang/rt)")
		}
	}
	for _, tl := range ts.ToolingSurfaces {
		fmt.Fprintf(out, "\n== TypeStrict Tooling Workflow Surface (%s: %d file-IO sites) ==\n", tl.Package, tl.FileIOSites)
		if len(tl.Commands) > 0 {
			fmt.Fprintf(out, "  CLI commands (%d): %s\n", len(tl.Commands), strings.Join(tl.Commands, ", "))
		}
		if len(tl.Subprocesses) > 0 {
			var parts []string
			for _, sp := range tl.Subprocesses {
				parts = append(parts, fmt.Sprintf("%s(%d)", sp.Name, sp.Count))
			}
			fmt.Fprintf(out, "  subprocesses: %s\n", strings.Join(parts, ", "))
		}
	}
	if cs := ts.CompilerSurface; cs != nil {
		fmt.Fprintf(out, "\n== TypeStrict Stage-1 Compiler -> Runtime Surface (%s: %d emitted rt.* refs, %d distinct) ==\n",
			cs.Package, cs.TotalEmittedRT, cs.DistinctRTSyms)
		fmt.Fprintf(out, "%-18s %5s %6s %6s %7s %7s\n", "file", "funcs", "sloc", "cogn", "rtRefs", "rtSyms")
		for _, f := range cs.Files {
			fmt.Fprintf(out, "%-18s %5d %6d %6d %7d %7d\n",
				f.File, f.Functions, f.SLOC, f.TotalCognitive, f.EmittedRTCount, f.DistinctRTSyms)
		}
		if len(cs.TopEmittedRT) > 0 {
			var parts []string
			for _, nc := range cs.TopEmittedRT[:min(10, len(cs.TopEmittedRT))] {
				parts = append(parts, fmt.Sprintf("%s(%d)", nc.Name, nc.Count))
			}
			fmt.Fprintf(out, "  top emitted rt.*: %s\n", strings.Join(parts, ", "))
		}
	}
	if rs := ts.RuntimeSurface; rs != nil {
		fmt.Fprintf(out, "\n== TypeStrict Runtime Kernel & Safety Map (%s: %d APIs, %d traps, %d pools, %d unsafe, %d generic types) ==\n",
			rs.Package, rs.TotalExportedAPIs, rs.TotalTrapSites, rs.TotalPoolSites, len(rs.UnsafeSites), rs.GenericTypes)
		fmt.Fprintf(out, "%-18s %5s %5s %5s %6s %s\n", "subsystem", "apis", "traps", "pools", "unsafe", "files")
		for _, s := range rs.Subsystems {
			fmt.Fprintf(out, "%-18s %5d %5d %5d %6d %s\n",
				s.Subsystem, s.ExportedAPIs, s.TrapSites, s.PoolSites, s.UnsafeSites, strings.Join(s.Files, ", "))
		}
		if len(rs.UnsafeSites) > 0 {
			fmt.Fprintln(out, "  unsafe sites:")
			for _, site := range rs.UnsafeSites {
				fmt.Fprintf(out, "    %s:%d in %s: %s\n", site.File, site.Line, site.Func, site.Op)
			}
		}
		if len(rs.FatGenericStructs) > 0 {
			fmt.Fprintf(out, "  [WARNING] fat generic func+value structs: %s\n", strings.Join(rs.FatGenericStructs, ", "))
		}
	}
	for _, gp := range ts.GeneratedPrograms {
		fmt.Fprintf(out, "\n== TypeStrict Generated-Go Refinement Scorecard (%s, contract=%s, cancellable=%v) ==\n",
			gp.Package, gp.ContractVersion, gp.Cancellable)
		fmt.Fprintf(out, "  funcs: %d (%d pure, %d loop-called) | ADTs: %d sums / %d cases / %d type-switches | monads: %d | closures: %d\n",
			gp.TotalFuncs, gp.PureFuncs, gp.LoopCalledFuncs, gp.SumTypes, gp.SumCases, gp.TypeSwitches, gp.MonadMethods, gp.NonIIFEClosures)
		fmt.Fprintf(out, "  ownership: %d owned vs %d copying (%d in loops) -> %.1f%% owned\n",
			gp.OwnedUpdates, gp.CopyingUpdates, gp.CopyingUpdatesInLoops, gp.OwnershipRatio*100)
		fmt.Fprintf(out, "  indexing: %d direct reads, %d direct writes vs %d checked List.At/Get\n",
			gp.DirectSliceReads, gp.DirectSliceWrites, gp.CheckedListReads)
		fmt.Fprintf(out, "  arithmetic & polls: %d checked rt.Int ops (%d in loops) | %d rt.Check polls (%d in loops)\n",
			gp.CheckedIntOps, gp.CheckedIntOpsInLoops, gp.CheckPollsTotal, gp.CheckPollsInLoops)
		fmt.Fprintf(out, "  residual gaps: %d IIFEs, %d unfused ZipWith, %d unfused Sha256(Concat), %d global-seed mutators\n",
			gp.ResidualIIFEs, gp.ResidualZipWith, gp.ResidualSha256Concat, gp.GlobalSeedMutators)
		if len(gp.ProofsApplied) > 0 {
			var keys []string
			for k := range gp.ProofsApplied {
				keys = append(keys, k)
			}
			slices.Sort(keys)
			var parts []string
			for _, k := range keys {
				parts = append(parts, fmt.Sprintf("%s=%d", k, gp.ProofsApplied[k]))
			}
			fmt.Fprintf(out, "  Stage-2 proofs applied: %s\n", strings.Join(parts, ", "))
		}
		if len(gp.ComputeKernelsUsed) > 0 {
			var parts []string
			for _, nc := range gp.ComputeKernelsUsed {
				parts = append(parts, fmt.Sprintf("%s(%d)", nc.Name, nc.Count))
			}
			fmt.Fprintf(out, "  rt kernels used: %s\n", strings.Join(parts, ", "))
		}
		if len(gp.Hotspots) > 0 {
			fmt.Fprintln(out, "  top un-refined hotspots:")
			fmt.Fprintf(out, "    %5s %5s %5s %5s %5s %5s  %s\n", "score", "cpyLp", "intLp", "atLp", "iife", "chkLp", "function (ts line)")
			for _, hs := range gp.Hotspots {
				loc := fmt.Sprintf("go:%d", hs.Line)
				if hs.TSFrom != "" {
					loc = "ts:" + hs.TSFrom + " / " + loc
				}
				fmt.Fprintf(out, "    %5d %5d %5d %5d %5d %5d  %s (%s)\n",
					hs.Score, hs.CopyInLoop, hs.CheckedIntInLoop, hs.ListAtInLoop, hs.ResidualIIFE, hs.CheckPollInLoop, hs.Name, loc)
			}
		}
	}
}

// ---- TypeStrict Generated-Go Checks (`ts` group) ----
// Every check below is strictly gated on `u.isTypeStrictGenerated()` so general Go code
// sees zero noise. Each check directly encodes a real Stage-2 optimization cliff we hit
// while profiling the 123-program TypeStrict benchmark suite (Waves 7-10).

// isPackageSeedVar reports a package-level `var` initialized directly by `rt.Filled`,
// `rt.ListOf`, or `rt.NewDict` (the exact Wave 10 sha512 218MB / protobuf_varint 31MB
// pattern where a shared global empty/zero seed blocked Stage-2 `inPlace` ownership!).
func (u *unit) isPackageSeedVar(o types.Object) bool {
	if o == nil || u.pkg == nil || o.Parent() != u.pkg.Scope() {
		return false
	}
	v, ok := o.(*types.Var)
	if !ok {
		return false
	}
	for _, f := range u.files {
		for _, d := range f.Decls {
			gd, ok := d.(*ast.GenDecl)
			if !ok || gd.Tok != token.VAR {
				continue
			}
			for _, sp := range gd.Specs {
				vs, ok := sp.(*ast.ValueSpec)
				if !ok || len(vs.Values) == 0 {
					continue
				}
				for i, name := range vs.Names {
					if u.info.Defs[name] == v && i < len(vs.Values) {
						if c, ok := ast.Unparen(vs.Values[i]).(*ast.CallExpr); ok {
							if u.named(c, "rt.Filled", "rt.ListOf", "rt.NewDict", "rt.ListOf_") {
								return true
							}
						}
					}
				}
			}
		}
	}
	return false
}

// isGlobalSeedToMutatorCall reports passing a package-level rt.Filled/rt.ListOf/rt.NewDict
// seed directly into a copying container update OR into a callee that updates that parameter.
func isGlobalSeedToMutatorCall(u *unit, c *ast.CallExpr) bool {
	// Case 1: global seed is receiver of a copying update (`seed.Set(...)`, `seed.Append(...)`).
	if copyingContainerMethods[u.name(c)] {
		if recv, _ := methodOn(c); recv != nil {
			if o := u.object(recv); u.isPackageSeedVar(o) {
				return true
			}
		}
	}
	// Case 2: global seed passed as arg `i` to a local function whose param `i` undergoes
	// a copying or owned container update (so passing a global defeats Stage-2 ownership!).
	callee := u.own(c)
	if callee == nil {
		return false
	}
	decl := u.funcs[callee]
	if decl == nil || decl.Body == nil {
		return false
	}
	params := u.parameters(decl)
	for i, arg := range c.Args {
		if i >= len(params) || params[i] == nil {
			continue
		}
		o := u.object(arg)
		if !u.isPackageSeedVar(o) {
			continue
		}
		param := params[i]
		if paramIsContainerUpdated(u, decl.Body, param) {
			return true
		}
	}
	return false
}

func paramIsContainerUpdated(u *unit, body *ast.BlockStmt, param types.Object) bool {
	return contains(body, func(n ast.Node) bool {
		c, ok := n.(*ast.CallExpr)
		if !ok {
			return false
		}
		recv, method := methodOn(c)
		if recv == nil || u.root(recv) != param {
			return false
		}
		return copyingContainerMethods[u.name(c)] || ownedContainerMethods[method]
	})
}

// isUnfusedSha256Concat reports `rt.Sha256(a.Concat(b))` or `rt.Sha256(rt.JoinBytes(...))`,
// which allocates a temporary byte buffer instead of streaming through `rt.Sha256Concat2/3`.
func isUnfusedSha256Concat(u *unit, c *ast.CallExpr) bool {
	if !u.named(c, "rt.Sha256") || len(c.Args) != 1 {
		return false
	}
	arg, ok := ast.Unparen(c.Args[0]).(*ast.CallExpr)
	return ok && u.named(arg, "rt.Bytes.Concat", "rt.JoinBytes", "rt.ConcatBytes")
}

// isUnfusedZipWithKernel reports `rt.ZipWith(a, b, func(x, y T) T { return x <op> y })`
// on float64/rt.Int with simple `+`/`-`/`*`/`/` arithmetic that Stage-2 `fastKernels`
// can lower into a 4x-unrolled zero-closure compute kernel (`rt.AddFloats`, `rt.SubFloats`, etc.).
func isUnfusedZipWithKernel(u *unit, c *ast.CallExpr) bool {
	if !u.named(c, "rt.ZipWith") || len(c.Args) != 3 {
		return false
	}
	lit, ok := ast.Unparen(c.Args[2]).(*ast.FuncLit)
	if !ok || lit.Body == nil || len(lit.Body.List) != 1 || lit.Type.Params == nil {
		return false
	}
	ret, ok := lit.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return false
	}
	var pnames []types.Object
	for _, f := range lit.Type.Params.List {
		for _, n := range f.Names {
			pnames = append(pnames, u.info.Defs[n])
		}
	}
	if len(pnames) != 2 || pnames[0] == nil || pnames[1] == nil {
		return false
	}
	// Check float64 or rt.Int simple binary arithmetic `x + y`, `x - y`, `x * y`, `x / y`
	// or `x.Add(y)` / `x.Sub(y)`.
	switch expr := ast.Unparen(ret.Results[0]).(type) {
	case *ast.BinaryExpr:
		switch expr.Op {
		case token.ADD, token.SUB, token.MUL, token.QUO:
			ox, oy := u.object(expr.X), u.object(expr.Y)
			if (ox == pnames[0] && oy == pnames[1]) || (ox == pnames[1] && oy == pnames[0]) {
				t := u.typeOf(expr)
				return isFloat64OrRTInt(t)
			}
		}
	case *ast.CallExpr:
		if u.named(expr, "rt.Int.Add", "rt.Int.Sub") && len(expr.Args) == 1 {
			recv, _ := methodOn(expr)
			if recv != nil {
				ox, oy := u.object(recv), u.object(expr.Args[0])
				return (ox == pnames[0] && oy == pnames[1]) || (ox == pnames[1] && oy == pnames[0])
			}
		}
	}
	return false
}

func isFloat64OrRTInt(t types.Type) bool {
	if t == nil {
		return false
	}
	if b, ok := t.Underlying().(*types.Basic); ok && b.Kind() == types.Float64 {
		return true
	}
	return typeName(t) == "rt.Int"
}

func init() {
	on("ts", "ts-global-seed-to-mutator",
		"package-level rt.Filled/ListOf seed passed to a mutating function forces defensive copies: clone at call site (freshSeedGlobals)",
		func(u *unit, c *ast.CallExpr) bool {
			return u.isTypeStrictGenerated() && isGlobalSeedToMutatorCall(u, c)
		})

	on("ts", "ts-checked-int-in-loop",
		"residual checked rt.Int arithmetic method inside a loop: Stage-2 safeArith could not prove bounds",
		func(u *unit, c *ast.CallExpr) bool {
			return u.isTypeStrictGenerated() && u.inLoop(c) && checkedIntMethods[u.name(c)]
		})

	on("ts", "ts-unfused-sha256-concat",
		"rt.Sha256 over Bytes.Concat/JoinBytes allocates an intermediate buffer: use rt.Sha256Concat2/3",
		func(u *unit, c *ast.CallExpr) bool {
			return u.isTypeStrictGenerated() && isUnfusedSha256Concat(u, c)
		})

	on("ts", "ts-unfused-zipwith-kernel",
		"rt.ZipWith with simple binary arithmetic invokes a closure per element: fuse to rt.AddFloats/SubFloats/MulFloats/AddInts",
		func(u *unit, c *ast.CallExpr) bool {
			return u.isTypeStrictGenerated() && isUnfusedZipWithKernel(u, c)
		})

	on("ts", "ts-check-in-pure-loop",
		"rt.Check(ctx__) still polls inside a //ts:pure loop of a non-cancellable program (elideChecks missed)",
		func(u *unit, c *ast.CallExpr) bool {
			if !u.isTypeStrictGenerated() || !u.named(c, "rt.Check") || !u.inLoop(c) || u.unitHasCancellableRT() {
				return false
			}
			decl, ok := u.function(c).(*ast.FuncDecl)
			if !ok {
				return false
			}
			pure, _ := u.funcTSMeta(decl)
			return pure
		})
}
