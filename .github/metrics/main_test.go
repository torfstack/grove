package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNoTradeoffs(t *testing.T) {
	base := scores{"a": {{"complexity", 35, 1}}, "b": {{"nesting", 10, 4}, {"nesting", 7, 6}}}
	for _, test := range []struct {
		name     string
		after    scores
		failures int
	}{
		{"line shift", scores{"a": {{"complexity", 35, 100}}}, 0},
		{"new despite retirement", scores{"c": {{"complexity", 26, 3}}}, 1},
		{"worse", scores{"a": {{"complexity", 36, 1}}}, 1},
		{"second nested block", scores{"b": {{"nesting", 9, 2}, {"nesting", 8, 3}}}, 1},
		{"improved", scores{"a": {{"complexity", 30, 2}}}, 0},
		{"different dimension", scores{"a": {{"lines", 81, 1}}}, 1},
	} {
		if got := regressions(base, test.after); len(got) != test.failures {
			t.Errorf("%s: %v", test.name, got)
		}
	}
	if len(regressions(scores{}, base)) != 3 {
		t.Fatal("retired findings returned")
	}
}

func TestIdentityAndDimensions(t *testing.T) {
	root := t.TempDir()
	src := "package p\nfunc (a *A) Run() {\n" + strings.Repeat("\n", 82) + "}\nfunc (b B) Run() {}\n"
	if err := os.WriteFile(filepath.Join(root, "p.go"), []byte(src), 0600); err != nil {
		t.Fatal(err)
	}
	var first, second issue
	first.FromLinter = "funlen"
	first.Text = "Function 'Run' has too many statements (62 > 50)"
	first.Pos.Filename = "p.go"
	first.Pos.Line = 2
	second = first
	second.Pos.Line = 86
	result, err := collect(root, []issue{first, second})
	if err != nil || len(result) != 2 || len(regressions(scores{}, result)) != 3 {
		t.Fatalf("%v %v", result, err)
	}
	first.Text = "unknown"
	if _, err := collect(root, []issue{first}); err == nil {
		t.Fatal("unrecognized report ignored")
	}
}

func TestDuplicationPolicy(t *testing.T) {
	var duplicate issue
	duplicate.FromLinter = "dupl"
	duplicate.Pos.Filename = "p_test.go"
	if _, err := collect(".", []issue{duplicate}); err != nil {
		t.Fatalf("test finding should be advisory: %v", err)
	}
	duplicate.Pos.Filename = "p.go"
	if _, err := collect(".", []issue{duplicate}); err == nil {
		t.Fatal("accepted duplicate production code")
	}
}
