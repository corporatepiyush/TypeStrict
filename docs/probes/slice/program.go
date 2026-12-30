package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
)

type program struct {
	*client
	file, source string
	snapshot     int
	project      any
}

func open(tsc, dir string) (*program, func()) {
	dir, err := filepath.Abs(dir)
	check(err)
	cmd := exec.Command(tsc, "--api", "--async", "--cwd", dir)
	in, err := cmd.StdinPipe()
	check(err)
	out, err := cmd.StdoutPipe()
	check(err)
	cmd.Stderr = os.Stderr
	check(cmd.Start())
	c := newClient(in, out)
	c.call("initialize", nil)
	var snap struct {
		Snapshot int
		Projects []struct{ Handle any }
	}
	check(json.Unmarshal(c.call("createSnapshot", map[string]any{
		"openProjects": []string{filepath.Join(dir, "tsconfig.json")},
	}), &snap))
	file := filepath.Join(dir, "main.ts")
	src, err := os.ReadFile(file)
	check(err)
	p := &program{client: c, file: file, source: string(src), snapshot: snap.Snapshot, project: snap.Projects[0].Handle}
	return p, func() { cmd.Process.Kill() }
}

func (p *program) args(extra map[string]any) map[string]any {
	m := map[string]any{"snapshot": p.snapshot, "project": p.project}
	for k, v := range extra {
		m[k] = v
	}
	return m
}

type tsType struct {
	ID    int
	Flags int
	Value any
}

func (p *program) typeAt(pos int) (t tsType) {
	check(json.Unmarshal(p.call("getTypeAtPosition", p.args(map[string]any{"file": p.file, "position": pos})), &t))
	return t
}

func (p *program) typeString(id int) (s string) {
	check(json.Unmarshal(p.call("typeToString", p.args(map[string]any{"type": id})), &s))
	return s
}
