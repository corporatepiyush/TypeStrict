package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// joined is a program made one file from its modules, checked while the modules still are.
type joined struct {
	done        chan struct{} // closed when the check of the whole has ended
	modules     *bundler      // what was joined, and why it could not be
	restore     func(string) string
	whole       *program
	diagnostics []diagnostic
	failed      any // a panic of that check, raised again by the one who waits
	clean, stop func()
}

// wait ends the check of the whole, which the caller then reads.
func (j *joined) wait() {
	<-j.done
	if j.failed != nil {
		panic(j.failed)
	}
}

// close lets the check end, wanted or not, and removes what it made.
func (j *joined) close() {
	<-j.done
	j.stop()
	j.clean()
}

// joinEarly starts on the whole as soon as the files parse. It returns nil for a program with no
// imports, or one whose imports the checker has to explain first.
func joinEarly(root string, p *program) (j *joined) {
	// a shape the joining does not expect is one the rules refuse: they speak first
	defer func() {
		if recover() != nil {
			j = nil
		}
	}()
	view := *p
	view.tree = p.parsed(p.path)
	if view.tree.root == nil || !imports(&view) || !followable(&view) {
		return nil
	}
	p.partial = true // only its diagnostics are wanted
	return startJoined(root, &view)
}

// refused says what keeps the modules from being one program, once they have been checked.
func (j *joined) refused(root string, checked *program) []string {
	loading := j.modules.errors
	if rules := j.modules.rules(root, checked); len(rules) > 0 {
		return append(slices.Clip(loading), rules...)
	}
	return loading
}

// startJoined joins the modules, then checks the result in a checker of its own.
func startJoined(root string, p *program) *joined {
	modules, file, restore, clean := bundle(p)
	j := &joined{done: make(chan struct{}), modules: modules, restore: restore, clean: clean, stop: func() {}}
	if len(modules.errors) > 0 {
		close(j.done)
		return j
	}
	go func() {
		defer close(j.done)
		defer func() { j.failed = recover() }()
		done := phase("check-joined")
		j.whole, j.diagnostics, j.stop = load(root, file, nil)
		done()
	}()
	return j
}

// followable reports that every import names a file that is there, none in a circle.
func followable(p *program) bool {
	open, seen := map[string]bool{}, map[string]bool{}
	var visit func(path string, tree *node) bool
	visit = func(path string, tree *node) bool {
		open[path] = true
		defer delete(open, path)
		for _, s := range tree.kids {
			if s.kind != kImportDecl || fromLibrary(s) {
				continue
			}
			from := s.kids[len(s.kids)-1].text
			target := filepath.Join(filepath.Dir(path), from)
			if !strings.HasSuffix(target, ".ts") {
				target += ".ts"
			}
			if !strings.HasPrefix(from, "./") && !strings.HasPrefix(from, "../") || open[target] {
				return false
			}
			if seen[target] {
				continue
			}
			seen[target] = true
			if _, err := os.Stat(target); err != nil {
				return false
			}
			if t := p.parsed(target); t.root == nil || !visit(target, t.root) {
				return false
			}
		}
		return true
	}
	return visit(p.path, p.tree.root)
}
