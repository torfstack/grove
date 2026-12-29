package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEveryProductionFindingFails(t *testing.T) {
	if got := violations(scores{}); len(got) != 0 {
		t.Fatal(got)
	}
	current := scores{"a": {{"complexity", 26, 100}}, "b": {{"nesting", 9, 2}, {"nesting", 6, 3}}}
	if got := violations(current); len(got) != 3 || got[0] != "a (line 100): complexity 26" {
		t.Fatal(got)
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
	if err != nil || len(result) != 2 || len(violations(result)) != 3 {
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
	if got, err := collect(".", []issue{duplicate}); err != nil || len(violations(got)) != 0 {
		t.Fatalf("test finding should be advisory: %v", err)
	}
	duplicate.Pos.Filename = "p.go"
	if got, err := collect(".", []issue{duplicate}); err != nil || count(got)["duplication"] != 1 || len(violations(got)) != 1 {
		t.Fatal("accepted duplicate production code")
	}
}
