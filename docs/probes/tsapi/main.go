// A Go program asking TypeScript's own checker about a program, over `tsc --api`.
// Run: go run . <path to the native tsc binary>
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type client struct {
	in  io.Writer
	out *bufio.Reader
	id  int
}

// call sends one JSON-RPC request with Content-Length framing and reads the reply.
func (c *client) call(method string, params any) json.RawMessage {
	c.id++
	body, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": c.id, "method": method, "params": params})
	check(err)
	_, err = fmt.Fprintf(c.in, "Content-Length: %d\r\n\r\n%s", len(body), body)
	check(err)
	length := 0
	for {
		line, err := c.out.ReadString('\n')
		check(err)
		if line = strings.TrimSpace(line); line == "" {
			break
		}
		if v, ok := strings.CutPrefix(line, "Content-Length: "); ok {
			length, err = strconv.Atoi(v)
			check(err)
		}
	}
	buf := make([]byte, length)
	_, err = io.ReadFull(c.out, buf)
	check(err)
	var reply struct {
		Result json.RawMessage
		Error  *struct{ Message string }
	}
	check(json.Unmarshal(buf, &reply))
	if reply.Error != nil {
		check(fmt.Errorf("%s: %s", method, reply.Error.Message))
	}
	return reply.Result
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func main() {
	dir, err := filepath.Abs("sample")
	check(err)
	file := filepath.Join(dir, "main.ts")
	cmd := exec.Command(os.Args[1], "--api", "--async", "--cwd", dir)
	in, err := cmd.StdinPipe()
	check(err)
	out, err := cmd.StdoutPipe()
	check(err)
	cmd.Stderr = os.Stderr
	check(cmd.Start())
	defer cmd.Process.Kill()
	c := &client{in: in, out: bufio.NewReader(out)}

	c.call("initialize", nil)
	var snap struct {
		Snapshot int
		Projects []map[string]any
	}
	check(json.Unmarshal(c.call("createSnapshot", map[string]any{
		"openProjects": []string{filepath.Join(dir, "tsconfig.json")},
	}), &snap))
	project := snap.Projects[0]["handle"]
	base := func(extra map[string]any) map[string]any {
		m := map[string]any{"snapshot": snap.Snapshot, "project": project}
		for k, v := range extra {
			m[k] = v
		}
		return m
	}

	var diags []struct {
		Code int
		Text string
	}
	check(json.Unmarshal(c.call("getSemanticDiagnostics", base(nil)), &diags))
	for _, d := range diags {
		fmt.Printf("diagnostic TS%d: %s\n", d.Code, d.Text)
	}

	src, err := os.ReadFile(file)
	check(err)
	for _, name := range []string{"area", "s:"} {
		var typ struct{ ID any }
		pos := strings.Index(string(src), name)
		check(json.Unmarshal(c.call("getTypeAtPosition", base(map[string]any{"file": file, "position": pos})), &typ))
		var text string
		check(json.Unmarshal(c.call("typeToString", base(map[string]any{"type": typ.ID})), &text))
		fmt.Printf("type of %s = %s\n", strings.TrimSuffix(name, ":"), text)
	}

	// cost of one question per round trip
	at := map[string]any{"file": file, "position": strings.Index(string(src), "area")}
	start := time.Now()
	for range 2000 {
		c.call("getTypeAtPosition", base(at))
	}
	fmt.Printf("2000 type queries: %v each\n", (time.Since(start) / 2000).Round(time.Microsecond))

	ast := c.call("getSourceFile", base(map[string]any{"file": file}))
	fmt.Printf("syntax tree: %d bytes of reply, starts %.40s\n", len(ast), ast)
}
