package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// Every flag is in the usage at the head of main.go.
func TestUsage(t *testing.T) {
	source, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	usage, rest, _ := strings.Cut(string(source), "\npackage main")
	flags := regexp.MustCompile("flag\\.\\w+\\(\"(\\w+)\"").FindAllStringSubmatch(rest, -1)
	if len(flags) < 10 {
		t.Fatal("the flags were not found: ", len(flags))
	}
	for _, f := range flags {
		if !regexp.MustCompile("(?m)^//\t-" + f[1] + "\\b").MatchString(usage) {
			t.Errorf("the usage does not say what -%s does", f[1])
		}
	}
}
