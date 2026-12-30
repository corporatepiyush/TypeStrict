// The checks that need no expected output, and the gate that runs everything before a commit.
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

// accept checks that every example is accepted or refused as it should be, that the guide
// compiles, that the generated files are current and that plain tsc agrees.
func accept(root string, args []string) error {
	langc, err := compiler(root)
	if err != nil {
		return err
	}
	passed, err := loadPasses(root, langc, slices.Contains(args, "--all"))
	if err != nil {
		return err
	}
	// key names a check of a program, "" when what it depends on cannot be read
	key := func(what, src string) string {
		if own := sources(src, map[string]bool{}); own != "" {
			return stamp(what, passed.front, own)
		}
		return ""
	}
	accepted, err := filepath.Glob(filepath.Join(root, "examples", "*.ts"))
	if err != nil {
		return err
	}
	// these open a local port, which a sandbox refuses: they are checked here and not run
	network, err := filepath.Glob(filepath.Join(root, "examples", "network", "*.ts"))
	if err != nil {
		return err
	}
	accepted = append(accepted, network...)
	rejected, err := filepath.Glob(filepath.Join(root, "examples", "reject", "*.ts"))
	if err != nil {
		return err
	}
	said := make([]string, len(accepted)+len(rejected))
	each(len(said), func(i int) {
		if i < len(accepted) {
			k := key("accepted", accepted[i])
			if passed.has(k) {
				return
			}
			if out, err := command(root, []string{"LANG_ROOT=" + root}, langc, "check", accepted[i]); err != nil {
				said[i] = "FAIL " + accepted[i] + "\n" + head(out, 3)
				return
			}
			passed.add(k)
			return
		}
		src := rejected[i-len(accepted)]
		k := key("rejected", src)
		if passed.has(k) {
			return
		}
		data, err := os.ReadFile(src)
		if err != nil {
			said[i] = "FAIL " + src + ": " + err.Error()
			return
		}
		first, _, _ := strings.Cut(string(data), "\n")
		if problem := refusal(langc, root, src, strings.TrimPrefix(first, "// expect: ")); problem != "" {
			said[i] = "FAIL " + src + " " + problem
			return
		}
		passed.add(k)
	})
	if err := passed.save(); err != nil {
		return err
	}
	failed := 0
	for _, line := range said {
		if line != "" {
			fmt.Println(line)
			failed++
		}
	}
	fmt.Printf("%d accepted and %d refused examples checked, %d wrong\n", len(accepted), len(rejected), failed)
	if err := guide(root, args); err != nil {
		failed++
	}
	// plain tsc is given TypeStrict.d.ts, so that file and the reference must match the prelude
	if out, err := command(root, nil, "go", "test", "./compiler", "-run", "KeepUp"); err != nil {
		fmt.Println("FAIL generated files\n" + head(out, 20))
		failed++
	}
	tsc := os.Getenv("TSC")
	if tsc == "" {
		tsc = filepath.Join(root, "node_modules", ".bin", "tsc")
	}
	if out, err := command(root, nil, tsc, "-p", "../tsconfig.json", "--pretty", "false"); err != nil {
		fmt.Println("FAIL plain tsc\n" + head(out, 20))
		failed++
	}
	if failed > 0 {
		return fmt.Errorf("%d checks failed", failed)
	}
	return nil
}

// block finds the programs of the guide: every ```ts block is a whole one.
var block = regexp.MustCompile("(?ms)^```ts$\n(.*?)^```$")

// guide compiles and runs every program in docs/guide.md.
func guide(root string, args []string) error {
	langc, err := compiler(root)
	if err != nil {
		return err
	}
	passed, err := loadPasses(root, langc, slices.Contains(args, "--all"))
	if err != nil {
		return err
	}
	text, err := os.ReadFile(filepath.Join(root, "..", "docs", "guide.md"))
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "guide-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	blocks := block.FindAllStringSubmatch(string(text), -1)
	said := make([]string, len(blocks))
	each(len(blocks), func(i int) {
		k := stamp("guide", passed.front, blocks[i][1])
		if passed.has(k) {
			return
		}
		name := fmt.Sprintf("block%d.ts", i+1)
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(blocks[i][1]), 0o644); err != nil {
			said[i] = "FAIL guide " + name + ": " + err.Error()
			return
		}
		defer func() { // what `run` built
			built, _ := filepath.Glob(filepath.Join(root, ".build", "run", strings.TrimSuffix(name, ".ts")+"-*"))
			for _, dir := range built {
				_ = os.RemoveAll(dir)
			}
		}()
		if out, err := command(dir, []string{"LANG_ROOT=" + root}, langc, "run", path); err != nil {
			said[i] = "FAIL guide " + name + "\n" + head(out, 6)
			return
		}
		passed.add(k)
	})
	if err := passed.save(); err != nil {
		return err
	}
	failed := 0
	for _, line := range said {
		if line != "" {
			fmt.Println(line)
			failed++
		}
	}
	fmt.Printf("%d programs of the guide, %d failed\n", len(blocks), failed)
	if failed > 0 {
		return fmt.Errorf("%d programs of the guide failed", failed)
	}
	return nil
}

// verify runs the checks, the cheap ones first, and stops at the first stage that fails. Unit
// tests run beside the accept checks; the examples and the corpus skip what has not changed.
func verify(root string, args []string) error {
	fast, all, network := false, []string{}, []string{}
	for _, a := range args {
		switch a {
		case "--network":
			network = []string{"--network"}
		case "--fast":
			fast = true
		case "--all":
			all = []string{"--all"}
		default:
			return fmt.Errorf("verify takes --fast, --all and --network, not %s", a)
		}
	}
	begun := time.Now()
	// stage runs one stage and says how long it took
	stage := func(name string, do func() error) error {
		fmt.Printf("\n== %s\n", name)
		from := time.Now()
		if err := do(); err != nil {
			return fmt.Errorf("stopped at %q: %w", name, err)
		}
		fmt.Printf("(%s)\n", time.Since(from).Round(time.Second))
		return nil
	}
	if err := stage("nothing left over in the repository", func() error { return leftovers(root) }); err != nil {
		return err
	}
	if err := stage("format and vet", func() error {
		out, err := command(root, nil, "gofmt", "-l", "compiler", "rt", "refine", "tools")
		if err != nil || strings.TrimSpace(out) != "" {
			return fmt.Errorf("not gofmt'ed: %s", out)
		}
		return show(root, "go", "vet", "./compiler", "./rt", "./refine/...", "./tools/...")
	}); err != nil {
		return err
	}
	if err := stage("unit tests, beside the accept and refuse checks, the guide and plain tsc", func() error {
		var said string
		var failed error
		var wg sync.WaitGroup
		every := []string{"test", "./compiler", "./rt", "./refine/...", "./tools/..."} // Go keeps the result of what did not change
		if len(all) > 0 {
			every = append(every, "-count=1")
		}
		wg.Go(func() { said, failed = command(root, nil, "go", every...) })
		err := accept(root, all)
		wg.Wait()
		fmt.Print(said)
		return errors.Join(failed, err)
	}); err != nil {
		return err
	}
	if err := stage("examples at every optimization level", func() error { return runExamples(root, append(network, all...)) }); err != nil {
		return err
	}
	if !fast {
		if err := stage("the corpus", func() error { return runExamples(root, append([]string{"--matrix"}, all...)) }); err != nil {
			return err
		}
	}
	if err := tidy(root); err != nil {
		return fmt.Errorf("removing what was built: %w", err)
	}
	fmt.Printf("\nall checks passed in %s\n", time.Since(begun).Round(time.Second))
	return nil
}

// show runs a command and prints what it said.
func show(dir, name string, args ...string) error {
	out, err := command(dir, nil, name, args...)
	fmt.Print(out)
	return err
}
