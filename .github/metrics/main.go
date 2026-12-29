// Compare production findings by declaration, independent of source line shifts.
package main

import (
	"cmp"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type issue struct {
	FromLinter, Text string
	Pos              struct {
		Filename string
		Line     int
	}
}

type finding struct {
	kind        string
	value, line int
}
type scores map[string][]finding

var patterns = map[string]*regexp.Regexp{
	"complexity": regexp.MustCompile("^cognitive complexity ([0-9]+) "),
	"nesting":    regexp.MustCompile(`\(complexity: ([0-9]+)\)$`),
	"statements": regexp.MustCompile(`too many statements \(([0-9]+) >`),
	"lines":      regexp.MustCompile(`too long \(([0-9]+) >`),
}

func declaration(root string, item issue) (string, int, error) {
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, filepath.Join(root, item.Pos.Filename), nil, parser.SkipObjectResolution)
	if err != nil {
		return "", 0, err
	}
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok {
			continue
		}
		start, end := set.PositionFor(fn.Pos(), false).Line, set.PositionFor(fn.End(), false).Line
		if start <= item.Pos.Line && item.Pos.Line <= end {
			name := fn.Name.Name
			if fn.Recv != nil {
				name = types.ExprString(fn.Recv.List[0].Type) + "." + name
			}
			return item.Pos.Filename + " " + name, end - start + 1, nil
		}
	}
	return "", 0, fmt.Errorf("no function at %s:%d", item.Pos.Filename, item.Pos.Line)
}

func collect(root string, issues []issue) (scores, error) {
	result := scores{}
	for _, item := range issues {
		if strings.HasSuffix(item.Pos.Filename, "_test.go") {
			continue
		}
		if item.FromLinter == "dupl" {
			return nil, fmt.Errorf("%s:%d duplicate production block: %s", item.Pos.Filename, item.Pos.Line, item.Text)
		}
		name, lines, err := declaration(root, item)
		if err != nil {
			return nil, err
		}
		kind, value, err := metric(item)
		if err != nil {
			return nil, err
		}
		result[name] = append(result[name], finding{kind, value, item.Pos.Line})
		// funlen reports statements instead of length when both exceed their limits.
		if kind == "statements" && lines > 80 {
			result[name] = append(result[name], finding{"lines", lines, item.Pos.Line})
		}
	}
	return result, nil
}

func metric(item issue) (string, int, error) {
	for kind, pattern := range patterns {
		if match := pattern.FindStringSubmatch(item.Text); match != nil {
			n, err := strconv.Atoi(match[1])
			return kind, n, err
		}
	}
	return "", 0, fmt.Errorf("unexpected %s diagnostic: %s", item.FromLinter, item.Text)
}

func ranked(items []finding) map[string][]finding {
	groups := map[string][]finding{}
	for _, v := range items {
		groups[v.kind] = append(groups[v.kind], v)
	}
	for _, group := range groups {
		slices.SortFunc(group, func(a, b finding) int { return cmp.Compare(b.value, a.value) })
	}
	return groups
}

func regressions(before, after scores) []string {
	var failures []string
	for name, items := range after {
		prior := ranked(before[name])
		for kind, group := range ranked(items) {
			for i, v := range group {
				old := "within limit"
				if i < len(prior[kind]) {
					if v.value <= prior[kind][i].value {
						continue
					}
					old = strconv.Itoa(prior[kind][i].value)
				}
				failures = append(failures, fmt.Sprintf("%s (line %d): %s %s -> %d", name, v.line, kind, old, v.value))
			}
		}
	}
	slices.Sort(failures)
	return failures
}

func measure(root, tags string) (scores, int, error) {
	config, err := filepath.Abs(".golangci-metrics.yml")
	if err != nil {
		return nil, 0, err
	}
	cmd := exec.Command("golangci-lint", "run", "-c", config, "--build-tags="+tags,
		"--issues-exit-code=0", "--show-stats=false", "--output.json.path=stdout",
		"--output.text.path=/dev/null", "./...")
	if _, err := os.Stat(filepath.Join(root, ".github/metrics")); err == nil {
		cmd.Args = append(cmd.Args, "./.github/metrics")
	} else if !os.IsNotExist(err) {
		return nil, 0, err
	}
	cmd.Dir = root
	cmd.Stderr = os.Stderr
	output, err := cmd.Output()
	if err != nil {
		return nil, 0, err
	}
	var report struct{ Issues []issue }
	if err := json.Unmarshal(output, &report); err != nil {
		return nil, 0, err
	}
	tests := 0
	for _, item := range report.Issues {
		if strings.HasSuffix(item.Pos.Filename, "_test.go") {
			tests++
		}
	}
	result, err := collect(root, report.Issues)
	return result, tests, err
}

func count(s scores) map[string]int {
	totals := map[string]int{}
	for _, group := range s {
		for _, v := range group {
			totals[v.kind]++
		}
	}
	return totals
}

func run(base, tags string) error {
	before, oldTests, err := measure(base, tags)
	if err != nil {
		return err
	}
	after, tests, err := measure(".", tags)
	if err != nil {
		return err
	}
	old, current := count(before), count(after)
	fmt.Printf("### Maintainability (%s)\n\n", cmp.Or(tags, "default"))
	fmt.Println("| Violations | Base | Current |")
	fmt.Println("| --- | ---: | ---: |")
	for _, kind := range []string{"complexity", "lines", "statements", "nesting", "duplication"} {
		fmt.Printf("| %s | %d | %d |\n", kind, old[kind], current[kind])
	}
	fmt.Printf("| Test diagnostics (advisory) | %d | %d |\n\n", oldTests, tests)
	if problems := regressions(before, after); len(problems) > 0 {
		return fmt.Errorf("production regressions:\n%s", strings.Join(problems, "\n"))
	}
	return nil
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "expected base directory and build tags")
		os.Exit(2)
	}
	if err := run(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
