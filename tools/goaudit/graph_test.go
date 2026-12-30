package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGraphReportAndJSONOutput(t *testing.T) {
	path, err := filepath.Abs("testdata/codegraph.go")
	if err != nil {
		t.Fatal(err)
	}
	units, names, left, err := load("../../lang", []string{path}, false)
	if err != nil || left != 0 || len(units) != 1 {
		t.Fatalf("load failed: err=%v left=%d units=%d", err, left, len(units))
	}
	u := units[0]
	if u.cg == nil {
		t.Fatal("expected unit.cg callGraph to be populated")
	}

	// Verify call-graph metrics and exact JSON serialization.
	rep := buildGraphReport(units, names)
	if len(rep.Packages) != 1 {
		t.Fatalf("expected 1 package summary, got %d", len(rep.Packages))
	}
	ps := rep.Packages[0]
	if ps.Functions < 30 || ps.ResolvedCalls == 0 {
		t.Fatalf("unexpected package summary: %+v", ps)
	}
	if ps.ErrorfTotal < 2 || ps.WrapRatio < 0.99 {
		t.Fatalf("expected >=2 wrapped Errorf calls with wrapRatio ~1.0, got %+v", ps)
	}

	// Verify exact receiver-pointer-mix struct reporting.
	foundMixed := false
	for _, sm := range rep.Structs {
		if sm.Name == "MixedRecv" {
			foundMixed = sm.MixedReceivers && sm.PtrMethods == 1 && sm.ValMethods == 1
		}
	}
	if !foundMixed {
		t.Fatalf("expected MixedRecv struct with MixedReceivers=true in %+v", rep.Structs)
	}

	// Verify text and JSON rendering of -graph.
	var textBuf, jsonBuf bytes.Buffer
	if err := writeGraphReport(rep, false, &textBuf); err != nil {
		t.Fatalf("writeGraphReport text: %v", err)
	}
	if !strings.Contains(textBuf.String(), "Top Risk-Ranked Functions") {
		t.Fatalf("expected risk section in text graph report:\n%s", textBuf.String())
	}
	if err := writeGraphReport(rep, true, &jsonBuf); err != nil {
		t.Fatalf("writeGraphReport json: %v", err)
	}
	var decoded graphReport
	if err := json.Unmarshal(jsonBuf.Bytes(), &decoded); err != nil {
		t.Fatalf("invalid JSON graph report: %v\n%s", err, jsonBuf.String())
	}
	if len(decoded.TopRisk) == 0 {
		t.Fatal("expected non-empty TopRisk in decoded JSON graph report")
	}

	// Verify -json findings mode includes function, fan_in, and handler_hops metadata.
	var findBuf bytes.Buffer
	counts := auditJSON(units, names, 2, "exit-in-handler", &findBuf)
	if counts["exit-in-handler"] != 1 {
		t.Fatalf("expected 1 exit-in-handler finding, got counts=%v\n%s", counts, findBuf.String())
	}
	var fPayload struct {
		Total    int            `json:"total"`
		Counts   map[string]int `json:"counts"`
		Findings []jsonFinding  `json:"findings"`
	}
	if err := json.Unmarshal(findBuf.Bytes(), &fPayload); err != nil {
		t.Fatalf("invalid JSON findings: %v\n%s", err, findBuf.String())
	}
	if fPayload.Total != 1 || fPayload.Findings[0].Function != "fatalHelper" || fPayload.Findings[0].HandlerHops != 1 {
		t.Fatalf("expected exit-in-handler inside fatalHelper at handler_hops=1, got %+v", fPayload.Findings)
	}
	if rep.TypeStrict != nil {
		t.Fatalf("expected nil TypeStrict report for plain Go codegraph.go, got %+v", rep.TypeStrict)
	}
	if len(rep.HazardPaths) == 0 {
		t.Fatalf("expected concrete handler -> hazard shortest call paths in codegraph.go")
	}
	foundExitPath := false
	for _, hp := range rep.HazardPaths {
		if hp.Kind == "exit-in-handler" && hp.Hops >= 1 && len(hp.Chain) >= 2 {
			foundExitPath = true
		}
	}
	if !foundExitPath {
		t.Fatalf("expected exit-in-handler chain in %+v", rep.HazardPaths)
	}
}

func TestTypeStrictCodegraphReport(t *testing.T) {
	// 1. Audit TypeStrict's compiler, Stage-2 refiner, runtime, and dev tooling packages
	// using graph-only mode (fast path) and verify cross-package & partitioned multi-JSON output.
	units, names, left, err := loadMode("../../lang", []string{"./compiler", "./refine", "./rt", "./tools/dev"}, false, true)
	if err != nil || left != 0 || len(units) != 4 {
		t.Fatalf("load TypeStrict packages failed: err=%v left=%d units=%d", err, left, len(units))
	}
	rep, ws := buildGraphReportFull(units, names)
	if rep.TypeStrict == nil {
		t.Fatal("expected non-nil TypeStrict section when auditing lang/{compiler,refine,rt,tools/dev}")
	}
	// Verify cross-package dependency matrix, Tarjan SCCs, blast radius, globals, and struct layout.
	foundCrossEdge := false
	for _, d := range rep.PackageDeps {
		if strings.HasSuffix(d.From, "compiler") && strings.HasSuffix(d.To, "refine") && d.Imported && d.CallEdges > 0 {
			foundCrossEdge = true
		}
	}
	if !foundCrossEdge {
		t.Fatalf("expected cross-package lang/compiler -> lang/refine edges in %+v", rep.PackageDeps)
	}
	if len(rep.SCCs) < 5 || rep.SelfRecursive < 20 {
		t.Fatalf("expected rich Tarjan SCC cycles & self-recursion, got sccs=%d self=%d", len(rep.SCCs), rep.SelfRecursive)
	}
	if len(rep.TopBlastRadius) == 0 || rep.TopBlastRadius[0].BlastRadius < 50 {
		t.Fatalf("expected high-impact reverse blast radius functions, got %+v", rep.TopBlastRadius)
	}
	if len(rep.Globals) < 20 {
		t.Fatalf("expected >=20 tracked package globals, got %d", len(rep.Globals))
	}
	ts := rep.TypeStrict
	if len(ts.RefinePipeline) < 25 {
		t.Fatalf("expected >=25 extracted Stage-2 refine passes, got %d", len(ts.RefinePipeline))
	}
	if ts.RefinePipeline[0].Name != "inlineLocalClosures" || ts.RefinePipeline[len(ts.RefinePipeline)-1].Name != "boundStack" {
		t.Fatalf("unexpected pipeline endpoints: first=%s last=%s", ts.RefinePipeline[0].Name, ts.RefinePipeline[len(ts.RefinePipeline)-1].Name)
	}
	for _, p := range ts.RefinePipeline {
		if p.Name == "safeArith" {
			if len(p.Counters) != 1 || p.Counters[0] != "safe-arith" {
				t.Fatalf("expected safeArith to attribute only [safe-arith], got %v", p.Counters)
			}
		}
	}
	if ts.CompilerSurface == nil || ts.CompilerSurface.DistinctRTSyms < 20 {
		t.Fatalf("expected rich CompilerSurface emitted rt.* map, got %+v", ts.CompilerSurface)
	}
	if ts.RuntimeSurface == nil || ts.RuntimeSurface.TotalExportedAPIs < 50 || len(ts.RuntimeSurface.Subsystems) < 5 {
		t.Fatalf("expected rich RuntimeSurface kernel & safety map, got %+v", ts.RuntimeSurface)
	}
	if len(ts.RuntimeSurface.UnsafeSites) < 8 {
		t.Fatalf("expected >=8 audited unsafe.* call sites in lang/rt, got %d", len(ts.RuntimeSurface.UnsafeSites))
	}
	if len(ts.RuntimeSurface.FatGenericStructs) != 0 {
		t.Fatalf("lang/rt should have 0 fat generic func+value structs (Wave 10 IO[A] invariant), got %v", ts.RuntimeSurface.FatGenericStructs)
	}
	if ts.ContractDiff == nil || ts.ContractDiff.Stage1Emitted < 50 || ts.ContractDiff.Stage2Synthesized < 10 {
		t.Fatalf("expected Compiler <-> Refiner <-> Runtime ContractDiff, got %+v", ts.ContractDiff)
	}
	if len(ts.ToolingSurfaces) == 0 || len(ts.ToolingSurfaces[0].Commands) < 10 {
		t.Fatalf("expected lang/tools/dev ToolingSurface with >=10 CLI commands, got %+v", ts.ToolingSurfaces)
	}

	// Verify partitioned multi-JSON codegraph export (`-graph-out`).
	outDir := t.TempDir()
	if err := writePartitionedGraph(outDir, rep, ws); err != nil {
		t.Fatalf("writePartitionedGraph failed: %v", err)
	}
	for _, fname := range []string{"index.json", "packages.json", "functions.json", "edges.json", "types.json", "globals.json", "typestrict.json"} {
		data, err := os.ReadFile(filepath.Join(outDir, fname))
		if err != nil {
			t.Fatalf("missing partitioned graph file %s: %v", fname, err)
		}
		if !json.Valid(data) {
			t.Fatalf("invalid JSON in partitioned graph file %s", fname)
		}
	}

	var textBuf, jsonBuf bytes.Buffer
	if err := writeGraphReport(rep, false, &textBuf); err != nil {
		t.Fatalf("writeGraphReport text: %v", err)
	}
	for _, want := range []string{
		"Cross-Package Dependency & Call Matrix",
		"Top Blast-Radius Functions",
		"Recursion & Strongly Connected Components",
		"TypeStrict Stage-2 Refinement Pipeline",
		"TypeStrict Compiler <-> Refiner <-> Runtime Contract Diff",
		"TypeStrict Tooling Workflow Surface",
		"TypeStrict Stage-1 Compiler -> Runtime Surface",
		"TypeStrict Runtime Kernel & Safety Map",
	} {
		if !strings.Contains(textBuf.String(), want) {
			t.Errorf("expected %q in text graph output", want)
		}
	}
	if err := writeGraphReport(rep, true, &jsonBuf); err != nil {
		t.Fatalf("writeGraphReport json: %v", err)
	}
	var decoded graphReport
	if err := json.Unmarshal(jsonBuf.Bytes(), &decoded); err != nil {
		t.Fatalf("invalid JSON graph report: %v", err)
	}
	if decoded.TypeStrict == nil || len(decoded.TypeStrict.RefinePipeline) != len(ts.RefinePipeline) {
		t.Fatalf("JSON round-trip lost TypeStrict RefinePipeline")
	}

	// 2. Audit a TypeStrict-generated Go file (`//ts:contract`) and verify scorecard metrics.
	genPath, err := filepath.Abs("testdata/lessons_typestrict.go")
	if err != nil {
		t.Fatal(err)
	}
	genUnits, genNames, genLeft, err := load("../../lang", []string{genPath}, false)
	if err != nil || genLeft != 0 || len(genUnits) != 1 {
		t.Fatalf("load lessons_typestrict.go failed: err=%v left=%d", err, genLeft)
	}
	genRep := buildGraphReport(genUnits, genNames)
	if genRep.TypeStrict == nil || len(genRep.TypeStrict.GeneratedPrograms) != 1 {
		t.Fatalf("expected 1 GeneratedProgram scorecard, got %+v", genRep.TypeStrict)
	}
	gp := genRep.TypeStrict.GeneratedPrograms[0]
	if gp.ContractVersion != "1" || gp.Cancellable {
		t.Fatalf("unexpected generated metadata: contract=%q cancellable=%v", gp.ContractVersion, gp.Cancellable)
	}
	if gp.ProofsApplied["in-place"] != 3 || gp.ProofsApplied["safe-arith"] != 4 {
		t.Fatalf("expected parsed Stage-2 proofs applied, got %+v", gp.ProofsApplied)
	}
	if gp.PureFuncs < 2 || gp.OwnedUpdates < 2 || gp.CheckedIntOpsInLoops < 1 || gp.ResidualZipWith < 1 || gp.ResidualSha256Concat < 1 {
		t.Fatalf("unexpected generated scorecard metrics: %+v", gp)
	}
	if len(gp.Hotspots) == 0 {
		t.Fatalf("expected non-empty un-refined hotspots for lessons_typestrict.go")
	}
}
