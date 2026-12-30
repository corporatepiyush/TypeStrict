// A thin slice of a TypeScript-to-Go transpiler. Run: go run . <path to native tsc> <sample dir>
package main

import (
	"encoding/json"
	"fmt"
	"go/format"
	"os"
)

func main() {
	p, stop := open(os.Args[1], os.Args[2])
	defer stop()

	if len(os.Args) > 3 && os.Args[3] == "-rows" {
		rowType(p)
		return
	}
	if len(os.Args) > 3 && os.Args[3] == "-ban" {
		p.file = os.Args[4]
		for _, v := range violations(decode(p.call("getSourceFile", p.args(map[string]any{"file": p.file})))) {
			fmt.Println("not allowed:", v)
		}
		return
	}

	var diags []struct {
		Code int
		Text string
	}
	check(json.Unmarshal(p.call("getSemanticDiagnostics", p.args(nil)), &diags))
	for _, d := range diags {
		fmt.Fprintf(os.Stderr, "TS%d: %s\n", d.Code, d.Text)
	}
	if len(diags) > 0 {
		stop()
		os.Exit(1) // never emit code for a program the checker rejects
	}

	e := &emitter{program: p, variants: map[int]string{}, byTag: map[string]string{}}
	root := decode(p.call("getSourceFile", p.args(map[string]any{"file": p.file})))
	if found := violations(root); len(found) > 0 {
		for _, v := range found {
			fmt.Fprintln(os.Stderr, "not allowed:", v)
		}
		stop()
		os.Exit(1)
	}
	code := e.file(root)
	formatted, err := format.Source([]byte(code))
	check(err)
	os.Stdout.Write(formatted)
}
