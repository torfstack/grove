package syncengine

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

type ignoreRules []*regexp.Regexp

func compileIgnore(text string) (ignoreRules, error) {
	if len(text) > 16384 || !utf8.ValidString(text) {
		return nil, errors.New("use at most 16 KiB of UTF-8 ignore rules")
	}
	var rules ignoreRules
	for n, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		invalid := fmt.Errorf("unsupported ignore pattern on line %d", n+1)
		if strings.HasPrefix(line, "!") || strings.ContainsAny(line, "[]\\\x00\r") || len(line) > 512 || len(rules) >= 128 {
			return nil, invalid
		}
		re, err := compilePattern(line, invalid)
		if err != nil {
			return nil, invalid
		}
		rules = append(rules, re)
	}
	return rules, nil
}

func compilePattern(line string, invalid error) (*regexp.Regexp, error) {
	dir := strings.HasSuffix(line, "/")
	line = strings.TrimSuffix(line, "/")
	prefix := "(^|/)"
	if strings.Contains(line, "/") {
		prefix = "^"
	}
	parts := strings.Split(strings.TrimPrefix(line, "/"), "/")
	var b strings.Builder
	b.WriteString(prefix)
	for i, part := range parts {
		if part == "" || part == "." || part == ".." {
			return nil, invalid
		}
		if part == "**" {
			if i == len(parts)-1 {
				b.WriteString("(?s:.+)")
			} else {
				b.WriteString("([^/]+/)*")
			}
			continue
		}
		if strings.Contains(part, "**") {
			return nil, invalid
		}
		p := regexp.QuoteMeta(part)
		p = strings.ReplaceAll(p, "\\*", "[^/]*")
		if part == "*" {
			p = "[^/]+"
		}
		b.WriteString(strings.ReplaceAll(p, "\\?", "[^/]"))
		if i < len(parts)-1 {
			b.WriteString("/")
		}
	}
	if dir {
		b.WriteString("/")
	} else {
		b.WriteString("(/|$)")
	}
	return regexp.Compile(b.String())
}
func (rules ignoreRules) matches(path string, dir bool) bool {
	if dir {
		path += "/"
	}
	for _, rule := range rules {
		if rule.MatchString(path) {
			return true
		}
	}
	return false
}

func (s State) rules() ignoreRules {
	if s.Selection == nil {
		return nil
	}
	// Profile loading and edits validate the text before any scan.
	rules, _ := compileIgnore(s.Selection.Ignore)
	return rules
}

func (s State) filtered() bool { return s.partial() || len(s.rules()) > 0 }

type IgnorePreview struct {
	Rules    string
	Revision uint64
	Paths    []string
}

// PreviewIgnore lists the first excluded path in each branch without reading file contents.
func (s Service) PreviewIgnore(ctx context.Context, profile string, expected Binding, draft *string) (view IgnorePreview, err error) {
	opts, state, lock, err := existingProfile(ctx, profile)
	if err != nil {
		return view, err
	}
	defer closeResult(lock.Close, &err)
	if state.Binding != expected {
		return view, errors.New("profile binding changed")
	}
	view.Revision = state.selectionRevision()
	if state.Selection != nil {
		view.Rules = state.Selection.Ignore
	}
	if draft == nil {
		return view, nil
	}
	if state.Pending != nil || state.Transaction != nil || state.ProbePath != "" || !state.PopulationComplete || len(state.Conflicts) > 0 {
		return view, errors.New("finish recovery and resolve conflicts before previewing rules")
	}
	view.Rules = *draft
	rules, err := compileIgnore(view.Rules)
	if err != nil {
		return view, err
	}
	open := s.OpenAPI
	if open == nil {
		open = s.defaultOpenAPI
	}
	api, closeAPI, err := open(ctx, opts.TokenFile, "read-only")
	if err != nil {
		return view, err
	}
	defer closeResult(closeAPI, &err)
	paths := map[string]bool{}
	match := func(path string, dir bool) bool {
		if !rules.matches(path, dir) {
			return false
		}
		paths[path] = true
		return true
	}
	snapshot, err := state.scanWithFilter(ctx, api, opts.RemoteRoot, scanPolicy{ignore: match, skipUnsupported: s.SkipUnsupportedDownloads})
	if err != nil {
		return view, err
	}
	includes := state.folderScope(snapshot)
	root, err := os.OpenRoot(opts.LocalDir)
	if err != nil {
		return view, errors.New("cannot open sync destination")
	}
	defer closeResult(root.Close, &err)
	err = previewLocal(ctx, root, includes, match)
	if err != nil {
		return view, err
	}
	for path := range paths {
		view.Paths = append(view.Paths, path)
	}
	slices.Sort(view.Paths)
	return view, nil
}

func previewLocal(ctx context.Context, root *os.Root, includes func(string) bool, match func(string, bool) bool) error {
	return fs.WalkDir(root.FS(), ".", func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return errors.New("cannot preview local paths")
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if path == "." {
			return nil
		}
		if (includes != nil && !includes(path)) || match(path, d.IsDir()) {
			if d.IsDir() {
				return fs.SkipDir
			}
		}
		return nil
	})

}

// ReplaceManagedIgnore requires the same daemon settings lease as folder edits.
func (s Service) ReplaceManagedIgnore(ctx context.Context, profile string, expected Binding, view IgnorePreview) (err error) {
	current, err := s.PreviewIgnore(ctx, profile, expected, &view.Rules)
	if err != nil {
		return err
	}
	if current.Revision != view.Revision || !slices.Equal(current.Paths, view.Paths) {
		return errors.New("matching paths changed, preview again")
	}
	_, state, lock, err := existingProfile(ctx, profile)
	if err != nil {
		return err
	}
	defer closeResult(lock.Close, &err)
	if state.Binding != expected || state.selectionRevision() != view.Revision || view.Revision == ^uint64(0) {
		return errors.New("selection changed, preview again")
	}
	if !state.PopulationComplete || state.sharedRecovery() || state.Pending != nil || state.Transaction != nil || state.ProbePath != "" || len(state.Conflicts) != 0 {
		return errors.New("finish recovery and resolve conflicts before editing rules")
	}
	rules, err := compileIgnore(view.Rules)
	if err != nil {
		return err
	}
	var ids []string
	if state.partial() {
		ids = append([]string{}, state.Selection.FolderIDs...)
	}
	old := state.rules()
	next := nextSelection(state, ids)
	next.Ignore = view.Rules
	for _, rule := range old {
		if !slices.ContainsFunc(rules, func(r *regexp.Regexp) bool { return r.String() == rule.String() }) {
			next.IgnorePending = true
			break
		}
	}
	for _, c := range state.Completed {
		if c.Kind == "file" && old.matches(c.Path, false) && !rules.matches(c.Path, false) {
			next.RestorePaths = append(next.RestorePaths, c.Path)
		}
	}
	state.resetSharedWrites()
	state.Selection = next
	if _, err = validateState(state, state.Binding); err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	return saveState(profile, state)
}
