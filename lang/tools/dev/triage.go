// Compiles and runs every program of a folder at two levels and groups what fails by what was
// said, so that one cause is looked at once.
package main

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

// noisy is what differs between two reports of one failure.
var noisy = regexp.MustCompile(`g\d{5}_\w+|\d+:\d+|:\d+:\d+|record\d+|convert\d+__c|main\.go`)

// triage runs a folder of programs, each with its expected output beside it.
func triage(root string, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("triage needs a folder of programs")
	}
	langc, err := compiler(root)
	if err != nil {
		return err
	}
	files, err := filepath.Glob(filepath.Join(args[0], "*.ts"))
	if err != nil {
		return err
	}
	// a temporary build lives inside the module, so that it finds the runtime
	r := runner{root: root, build: filepath.Join(root, ".build"), langc: langc, opts: []string{"refined", "none"}, matrix: true}
	defer r.ownCache()()
	problems := make([]string, len(files))
	each(len(files), func(i int) { problems[i], _ = r.one(files[i]) })
	groups := map[string][]string{}
	failed := 0
	for i, problem := range problems {
		if problem == "" {
			continue
		}
		failed++
		first := cut(problem, 200)
		for line := range strings.SplitSeq(problem, "\n") {
			if strings.Contains(line, "error") || strings.Contains(line, "cannot") || strings.Contains(line, "trap") {
				first = line
				break
			}
		}
		key := cut(noisy.ReplaceAllString(first, ""), 170)
		groups[key] = append(groups[key], filepath.Base(files[i]))
	}
	fmt.Println(len(files), "programs,", failed, "failing,", len(groups), "kinds")
	report(args[0], groups, 40)
	return nil
}
