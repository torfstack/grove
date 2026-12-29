package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEnginePaths(t *testing.T) {
	for _, target := range []string{"internal/desktop", "internal/daemon", "internal/tray", "internal/cli", "github.com/spf13/cobra", "github.com/wailsapp/wails/v3/pkg/application"} {
		if strings.HasPrefix(target, "internal/") {
			target = modulePath + target
		}
		graph := packages{enginePath: {Imports: []string{"bridge"}}, "bridge": {Imports: []string{target}}}
		if err := checkEngine(graph); err == nil || !strings.Contains(err.Error(), "bridge -> "+target) {
			t.Errorf("missing path to %s: %v", target, err)
		}
		graph[enginePath] = goPackage{Imports: []string{target}}
		if err := checkEngine(graph); err == nil {
			t.Errorf("direct import allowed: %s", target)
		}
	}
	if err := checkEngine(packages{enginePath: {Imports: []string{modulePath + "internal/desktopkit", "github.com/spf13/cobras"}}}); err != nil {
		t.Fatal(err)
	}
	if err := checkEngine(packages{}); err == nil {
		t.Fatal("missing engine accepted")
	}
}

func TestArchitectureBuildSelection(t *testing.T) {
	t.Setenv("GOWORK", "off")
	t.Setenv("GOPROXY", "off")
	dir := t.TempDir()
	write := func(name, code string) {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(code), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module github.com/torfstack/grove\n\ngo 1.27.2\n")
	write("internal/syncengine/a.go", "package syncengine\nimport _ \"github.com/torfstack/grove/internal/bridge\"\n")
	write("internal/bridge/b.go", "package bridge\ntype Item[T any] struct{}\nfunc (Item[T]) A(){}\nfunc (*Item[T]) B(){}\n")
	write("internal/bridge/tag.go", "//go:build grove_desktop\n\npackage bridge\nimport _ \"github.com/torfstack/grove/internal/desktop\"\n")
	write("internal/desktop/ui.go", "package desktop\n")
	write("internal/desktopkit/ok.go", "package desktopkit\nimport _ \"github.com/torfstack/grove/internal/desktop\"\n")
	write("internal/bridge/b_test.go", "package bridge\nimport _ \"github.com/torfstack/grove/internal/desktop\"\n")
	graph, err := loadPackages(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := checkEngine(graph); err != nil {
		t.Fatal(err)
	}
	report, err := structure(graph)
	if err != nil || !strings.Contains(report, "internal/bridge.Item</code> | 2 |") || !strings.Contains(report, "File lines | <code>internal/bridge/b.go</code> | 4 |") || strings.Contains(report, "_test.go") {
		t.Fatalf("bad structural report %v %s", err, report)
	}
	tagged, err := loadPackages(dir, "grove_desktop")
	if err != nil {
		t.Fatal(err)
	}
	if err := checkEngine(tagged); err == nil || !strings.Contains(err.Error(), "internal/bridge -> "+modulePath+"internal/desktop") {
		t.Fatalf("missing tagged path: %v", err)
	}
	write("internal/bridge/missing.go", "package bridge\nimport _ \"github.com/torfstack/grove/internal/missing\"\n")
	if _, err := loadPackages(dir, ""); err == nil {
		t.Fatal("partial package graph accepted")
	}
}
