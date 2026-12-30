// Tests: named checks a file exports, run one after another, each in a process of its own.
package rt

import (
	"fmt"
	"io"
	"os"
	"reflect"
	"strconv"
	"strings"
	"unicode"
)

// TestCase is a named check of the program, run by `langc test`.
type TestCase struct {
	name string
	run  func(Env) Verdict
}

// Verdict is what a check found: that it holds, or why not.
type Verdict struct {
	failed bool
	why    string
}

// Test is a check that only computes.
func Test(name string, check func() Verdict) TestCase {
	return TestCase{name, func(Env) Verdict { return check() }}
}

// Testing is a check that does something to find out.
func Testing(name string, work IO[Verdict]) TestCase {
	return TestCase{name, func(env Env) Verdict {
		v, err := work(env)
		if err != nil {
			return Verdict{true, "ended with " + seen(reflect.ValueOf(&err).Elem(), 0)}
		}
		return v
	}}
}

// Expect holds where the two are equal in their data.
func Expect[T any](actual, expected T) Verdict {
	if CompareData(actual, expected) == 0 {
		return Verdict{}
	}
	return Verdict{true, "got " + seen(reflect.ValueOf(&actual).Elem(), 0) + ", expected " + seen(reflect.ValueOf(&expected).Elem(), 0)}
}

// Truth holds where the condition does.
func Truth(condition bool) Verdict {
	if condition {
		return Verdict{}
	}
	return Verdict{true, "does not hold"}
}

// Every holds where all of them do, and otherwise says which failed first.
func Every(verdicts ...Verdict) Verdict {
	for i, v := range verdicts {
		if v.failed {
			return Verdict{true, "number " + strconv.Itoa(i+1) + " of " + strconv.Itoa(len(verdicts)) + ": " + v.why}
		}
	}
	return Verdict{}
}

// trial runs one test; a trap in it is its failure, with where it happened.
func trial(env Env, t TestCase) (found Verdict) {
	defer func() {
		if p := recover(); p != nil {
			if _, stopped := p.(cancelled); stopped {
				panic(p)
			}
			found = Verdict{true, fmt.Sprint(p) + trace()}
		}
	}()
	return t.run(env)
}

// oneTest names, to a process the runner started, which test it is to run.
const oneTest = "LANG_INTERNAL_ONE_TEST"

// What such a process ends with. Any other status is a crash.
const (
	testHeld   = 10
	testFailed = 11
)

// RunTests runs each in turn, says what failed, and ends with status 1 if any did.
func RunTests(tests ...TestCase) IO[Unit] {
	return func(env Env) (Unit, any) {
		if at, err := strconv.Atoi(os.Getenv(oneTest)); err == nil && at >= 0 && at < len(tests) {
			t, status := tests[at], testHeld
			if v := trial(env, t); v.failed {
				Println("FAIL  " + t.name + ": " + v.why)
				status = testFailed
			} else {
				Println("ok    " + t.name)
			}
			endOutput()
			os.Exit(status)
		}
		failed := 0
		for i, t := range tests {
			status, said := apart(i)
			if status != testHeld {
				failed++
			}
			if status != testHeld && status != testFailed {
				Println("FAIL  " + t.name + ": " + said)
			}
		}
		Println(strconv.Itoa(len(tests)) + " tests, " + strconv.Itoa(failed) + " failed")
		if failed > 0 {
			endOutput()
			os.Exit(1)
		}
		return Unit{}, nil
	}
}

// endOutput writes what is buffered, before the process is left or another is started.
func endOutput() {
	if err := flush(); err != nil {
		warn("cannot write the output: " + err.Error())
	}
}

// apart runs one test in a process of its own, so that whatever ends it, be it a trap in a task,
// too deep a recursion or a deadlock, fails that test and no other. It gives the status, and for
// a crash what was said.
func apart(at int) (status int, said string) {
	endOutput()
	self, err := os.Executable()
	if err != nil {
		return 0, err.Error()
	}
	read, write, err := os.Pipe()
	if err != nil {
		return 0, err.Error()
	}
	defer read.Close()
	child, err := os.StartProcess(self, os.Args, &os.ProcAttr{
		Env: append(os.Environ(), oneTest+"="+strconv.Itoa(at)), Files: []*os.File{os.Stdin, os.Stdout, write}})
	write.Close()
	if err != nil {
		return 0, err.Error()
	}
	errors, _ := io.ReadAll(read)
	state, err := child.Wait()
	if err != nil {
		return 0, err.Error()
	}
	if status = state.ExitCode(); status == testHeld || status == testFailed {
		os.Stderr.Write(errors)
		return status, ""
	}
	return status, crash(string(errors))
}

// crash is what a test's process said as it died: Go's own two reports in the language's words,
// and otherwise the first block, before any list of goroutines.
func crash(report string) string {
	switch {
	case strings.Contains(report, "stack overflow"):
		return "ran out of stack: the recursion is too deep"
	case strings.Contains(report, "all goroutines are asleep"):
		return "deadlock: every task is waiting"
	}
	first, _, _ := strings.Cut(strings.TrimSpace(report), "\n\n")
	return first
}

// keyed is a value that holds others by key, for a failure to write them.
type keyed interface {
	eachSeen(each func(k, v reflect.Value))
}

func (d Dict[K, V]) eachSeen(each func(k, v reflect.Value)) {
	d.root.each(func(k K, v V) bool {
		each(reflect.ValueOf(&k).Elem(), reflect.ValueOf(&v).Elem())
		return true
	})
}

// seenItems is how many items of a list a failure writes out, and seenDepth how far into one
// value inside another it goes.
const (
	seenItems = 20
	seenDepth = 6
)

// seen writes a value much as the program would, for a failure to show.
func seen(v reflect.Value, depth int) string {
	if depth > seenDepth {
		return "..."
	}
	list := func(open string, items reflect.Value, close string) string {
		var parts []string
		for i := range min(items.Len(), seenItems) {
			parts = append(parts, seen(items.Index(i), depth+1))
		}
		if items.Len() > seenItems {
			parts = append(parts, "... "+strconv.Itoa(items.Len())+" in all")
		}
		return open + strings.Join(parts, ", ") + close
	}
	switch v.Kind() {
	case reflect.Bool:
		return strconv.FormatBool(v.Bool())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(v.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.FormatUint(v.Uint(), 10)
	case reflect.Float32, reflect.Float64:
		return numberText(v.Float())
	case reflect.String:
		return strconv.Quote(v.String())
	case reflect.Slice, reflect.Array:
		return list("[", v, "]")
	case reflect.Interface, reflect.Pointer:
		if v.IsNil() {
			return "none"
		}
		return seen(v.Elem(), depth+1)
	case reflect.Func:
		return "a function"
	case reflect.Struct:
		// RT5: NEVER reflect into a Secret[T]'s private value field in test failure messages!
		if v.CanInterface() {
			if _, secret := v.Interface().(interface{ sealedSecret() }); secret {
				return "[secret]"
			}
		}
		kind, _, _ := strings.Cut(v.Type().Name(), "[")
		// RT5: require PkgPath == "lang/rt" so user structs named Option/Result/List/Dict
		// do not crash FieldByName lookups.
		if v.Type().PkgPath() == "lang/rt" {
			switch {
			case kind == "List":
				return list("list(", v.FieldByName("Items"), ")")
			case kind == "Dict" && v.CanInterface():
				var parts []string
				v.Interface().(keyed).eachSeen(func(k, item reflect.Value) {
					if len(parts) < seenItems {
						parts = append(parts, seen(k, depth+1)+": "+seen(item, depth+1))
					}
				})
				if n := v.FieldByName("count").Int(); n > seenItems {
					parts = append(parts, "... "+strconv.FormatInt(n, 10)+" in all")
				}
				return "dict { " + strings.Join(parts, ", ") + " }"
			case kind == "Option" && v.FieldByName("Some").Bool():
				return "some(" + seen(v.FieldByName("Value"), depth+1) + ")"
			case kind == "Option":
				return "none"
			case kind == "Result" && v.FieldByName("IsErr").Bool():
				return "err(" + seen(v.FieldByName("Err"), depth+1) + ")"
			case kind == "Result":
				return "ok(" + seen(v.FieldByName("Value"), depth+1) + ")"
			}
		}
		var parts []string
		// a case of a sum is held by a type named for both
		if _, tag, found := strings.Cut(kind, "__"); found {
			parts = append(parts, "tag: "+strconv.Quote(tag))
		}
		for i := range v.NumField() {
			name := []rune(v.Type().Field(i).Name)
			name[0] = unicode.ToLower(name[0])
			parts = append(parts, string(name)+": "+seen(v.Field(i), depth+1))
		}
		return "{ " + strings.Join(parts, ", ") + " }"
	}
	return "a " + v.Kind().String()
}
