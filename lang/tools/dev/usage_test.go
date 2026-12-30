package main

import (
	"os"
	"strings"
	"testing"
)

// Every command is in the usage at the head of main.go.
func TestUsage(t *testing.T) {
	source, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	usage, _, _ := strings.Cut(string(source), "\npackage main")
	for name := range commands {
		if !strings.Contains(usage, "go run ./tools/dev "+name+" ") && !strings.Contains(usage, "go run ./tools/dev "+name+"\n") {
			t.Errorf("the usage does not say how to run %q", name)
		}
	}
}
