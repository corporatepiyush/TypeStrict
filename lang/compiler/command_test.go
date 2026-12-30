package main

import (
	"debug/macho"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// failingTests is a test file in which every way of failing is met once.
const failingTests = `import { test, testing, expect, truth, every } from "std/testing";

type Shape = { tag: "square"; side: Int } | { tag: "dot" };
type Person = { name: string; tags: List<string>; age: Int };

const cube = (n: Int): Int => n * n * n;
const down = (n: Int): Int => n === 0 ? 0 : 1 + down(n - 1);
const one = dict<string, Int>().set("a", 1);

export const holds = test("holds", () => expect(1 + 1, 2));
export const ints = test("ints", () => expect(1 + 1, 3));
export const texts = test("texts", () => expect("a", "b"));
export const sums = test("sums", () => expect(list<Shape>({ tag: "square", side: 2 }), list<Shape>({ tag: "dot" })));
export const records = test("records", () =>
  expect<Person>({ name: "A", tags: list("x"), age: 3 }, { name: "A", tags: list(), age: 3 }));
export const options = test("options", () => expect(list(1, 2).find((x) => x > 1), list<Int>().find((x) => x > 1)));
export const several = test("several", () => every(truth(true), truth(false)));
export const trapped = test("traps", () => expect(cube(3000000000), 0));
export const effect = testing("effect", Do(function* () {
  yield* print("working");
  return truth(false);
}));
export const keys = test("dicts", () => expect(one.set("b", 2), one.set("b", 3)));
export const grown = test("a list with items is a list", () => expect(list(1).append(2), list(1, 2)));
export const deep = test("deep", () => expect(down(100000000), 0));
export const inTask = testing("task", Do(function* () {
  const all = yield* parallel(list(3000000000), (n) => Do(function* () { return cube(n); }));
  return expect(all.len(), 1);
}));
export const errors = testing("error", Do(function* () {
  yield* fail("no such file");
  return truth(true);
}));
export const last = test("still runs", () => truth(true));
`

// failures is what running them says, in the order written.
var failures = []string{
	"ok    holds",
	"FAIL  ints: got 2, expected 3",
	`FAIL  texts: got "a", expected "b"`,
	`FAIL  sums: got list({ tag: "square", side: 2 }), expected list({ tag: "dot" })`,
	`FAIL  records: got { name: "A", tags: list("x"), age: 3 }, expected { name: "A", tags: list(), age: 3 }`,
	"FAIL  options: got some(2), expected none",
	"FAIL  several: number 2 of 2: does not hold",
	"FAIL  traps: trap: integer overflow in mul",
	"    in cube (failing.ts:6)",
	"working",
	"FAIL  effect: does not hold",
	`FAIL  dicts: got dict { "a": 1, "b": 2 }, expected dict { "a": 1, "b": 3 }`,
	"ok    a list with items is a list",
	"FAIL  deep: ran out of stack: the recursion is too deep",
	"FAIL  task: trap: integer overflow in mul",
	"    in cube (failing.ts:6)",
	`FAIL  error: ended with "no such file"`,
	"ok    still runs",
	"15 tests, 12 failed",
}

// The commands as they are run: what `test` says and ends with when tests fail, and what
// `LANG_DEBUG` keeps in the program built.
func TestCommands(t *testing.T) {
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	langc := filepath.Join(dir, "langc")
	if said, err := exec.Command("go", "build", "-o", langc, ".").CombinedOutput(); err != nil {
		t.Fatal(string(said))
	}
	run := func(debug string, args ...string) (string, int) {
		c := exec.Command(langc, args...)
		c.Env = append(os.Environ(), "LANG_ROOT="+root, "LANG_DEBUG="+debug)
		out, err := c.Output()
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return string(out), exit.ExitCode()
		}
		if err != nil {
			t.Fatal(err)
		}
		return string(out), 0
	}
	write := func(name, text string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}

	// the tests of an imported file are its own to run
	write("lib.ts", "import { test, truth } from \"std/testing\";\nexport const double = (n: Int): Int => n * 2;\nexport const theirs = test(\"of the module\", () => truth(false));\n")
	if said, code := run("", "test", write("uses.ts", "import { test, expect } from \"std/testing\";\nimport { double } from \"./lib\";\nexport const ours = test(\"of this file\", () => expect(double(2), 4));\n")); code != 0 || said != "ok    of this file\n1 tests, 0 failed\n" {
		t.Errorf("status %d, said:\n%s", code, said)
	}

	said, code := run("", "test", write("failing.ts", failingTests))
	if want := strings.Join(failures, "\n") + "\n"; code != 1 || said != want {
		t.Errorf("status %d, said:\n%s\nwanted status 1 and:\n%s", code, said, want)
	}

	if runtime.GOOS != "darwin" {
		return // the sections read below are those of this system's programs
	}
	hello := write("hello.ts", "export const main: Main = print(\"x\");\n")
	for debug, kept := range map[string]bool{"": false, "1": true} {
		if _, code := run(debug, "run", hello); code != 0 {
			t.Fatal("hello did not run")
		}
		program, err := macho.Open(filepath.Join(runFolder(root, hello), "program"))
		if err != nil {
			t.Fatal(err)
		}
		found := program.Section("__debug_info") != nil || program.Section("__zdebug_info") != nil
		program.Close()
		if found != kept {
			t.Errorf("LANG_DEBUG=%q: debugging data kept is %v", debug, found)
		}
	}
	os.RemoveAll(runFolder(root, hello))
}
