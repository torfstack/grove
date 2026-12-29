package main

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"html"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

const modulePath = "github.com/torfstack/grove/"
const enginePath = modulePath + "internal/syncengine"

type goPackage struct {
	ImportPath, Dir            string
	GoFiles, CgoFiles, Imports []string
}
type packages map[string]goPackage

func loadPackages(dir, tags string) (packages, error) {
	cmd := exec.Command("go", "list", "-deps", "-json=ImportPath,Dir,GoFiles,CgoFiles,Imports", "-tags="+tags, "./...")
	cmd.Dir = dir
	cmd.Stderr = os.Stderr
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("list production dependencies: %w", err)
	}
	graph := packages{}
	dec := json.NewDecoder(bytes.NewReader(output))
	for dec.More() {
		var p goPackage
		if err := dec.Decode(&p); err != nil {
			return nil, err
		}
		graph[p.ImportPath] = p
	}
	return graph, nil
}

func forbiddenDependency(name string) bool {
	for _, prefix := range []string{
		modulePath + "internal/cli", modulePath + "internal/desktop",
		modulePath + "internal/tray", modulePath + "internal/daemon",
		"github.com/spf13/cobra", "github.com/wailsapp/wails",
	} {
		if name == prefix || strings.HasPrefix(name, prefix+"/") {
			return true
		}
	}
	return false
}

func checkEngine(graph packages) error {
	if _, ok := graph[enginePath]; !ok {
		return fmt.Errorf("missing package %s", enginePath)
	}
	paths := map[string]string{enginePath: enginePath}
	queue := []string{enginePath}
	for len(queue) > 0 {
		name := queue[0]
		queue = queue[1:]
		for _, dep := range graph[name].Imports {
			if _, seen := paths[dep]; seen {
				continue
			}
			paths[dep] = paths[name] + " -> " + dep
			if forbiddenDependency(dep) {
				return fmt.Errorf("forbidden sync dependency: %s", paths[dep])
			}
			queue = append(queue, dep)
		}
	}
	return nil
}

type counts map[string]int

func (c counts) leaders(out *strings.Builder, metric string) {
	names := slices.Sorted(maps.Keys(c))
	slices.SortStableFunc(names, func(a, b string) int { return cmp.Compare(c[b], c[a]) })
	for _, name := range names[:min(3, len(names))] {
		fmt.Fprintf(out, "| %s | <code>%s</code> | %d |\n", metric, html.EscapeString(name), c[name])
	}
}

func receiverName(expr ast.Expr) string {
	switch x := expr.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.ParenExpr:
		return receiverName(x.X)
	case *ast.StarExpr:
		return receiverName(x.X)
	case *ast.IndexExpr:
		return receiverName(x.X)
	case *ast.IndexListExpr:
		return receiverName(x.X)
	default:
		return ""
	}
}

func inspectSource(pkg, dir, name string, lines, methods counts) error {
	path := filepath.Join(dir, name)
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, path, data, parser.SkipObjectResolution)
	if err != nil {
		return err
	}
	lines[pkg+"/"+name] = set.File(file.Pos()).LineCount()
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if ok && fn.Recv != nil {
			methods[pkg+"."+receiverName(fn.Recv.List[0].Type)]++
		}
	}
	return nil
}

func structure(graph packages) (string, error) {
	lines, methods, incoming, outgoing := counts{}, counts{}, counts{}, counts{}
	for name, p := range graph {
		pkg, local := strings.CutPrefix(name, modulePath)
		if !local {
			continue
		}
		for _, dep := range p.Imports {
			if target, ok := strings.CutPrefix(dep, modulePath); ok {
				outgoing[pkg]++
				incoming[target]++
			}
		}
		for _, file := range slices.Concat(p.GoFiles, p.CgoFiles) {
			if err := inspectSource(pkg, p.Dir, file, lines, methods); err != nil {
				return "", err
			}
		}
	}
	var out strings.Builder
	out.WriteString("#### Production structure (advisory)\n\n| Top three by measure | Source | Count |\n| --- | --- | ---: |\n")
	incoming.leaders(&out, "Local importers")
	outgoing.leaders(&out, "Local imports")
	methods.leaders(&out, "Declared methods")
	lines.leaders(&out, "File lines")
	return out.String(), nil
}

func architecture(tags string) error {
	graph, err := loadPackages(".", tags)
	if err != nil {
		return err
	}
	if err = checkEngine(graph); err != nil {
		return err
	}
	report, err := structure(graph)
	if err != nil {
		return err
	}
	fmt.Print(report)
	return nil
}
