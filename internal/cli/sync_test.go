package cli

import (
	"bytes"
	"context"
	"errors"
	"github.com/torfstack/grove/internal/fixture"
	"github.com/torfstack/grove/internal/syncengine"
	"reflect"
	"strings"
	"testing"
)

func TestSyncFlags(t *testing.T) {
	for _, args := range [][]string{{"sync"}, {"sync", "--profile-dir", "p"}, {"sync", "--profile-dir", "p", "--remote-root", "r", "--local-dir", "l", "--token-file", "t"}, {"sync", "--profile-dir", "p", "--remote-root", "r", "--local-dir", "l", "--token-file", "t", "extra"}} {
		called := false
		services := Services{Sync: func(_ context.Context, o syncengine.Options) (syncengine.Result, error) {
			called = true
			if o.ProfileDir != "p" || o.RemoteRoot != "r" || o.LocalDir != "l" || o.TokenFile != "t" {
				t.Fatal("wrong options")
			}
			return syncengine.Result{Downloaded: 2}, nil
		}}
		root := NewRoot(services)
		root.SetArgs(args)
		root.SetOut(&bytes.Buffer{})
		err := root.ExecuteContext(context.Background())
		valid := len(args) == 9
		if (err == nil) != valid || called != valid {
			t.Fatalf("args %v err %v", args, err)
		}
	}
}

func TestSyncTwoWayFlag(t *testing.T) {
	called := false
	root := NewRoot(Services{Sync: func(_ context.Context, opts syncengine.Options) (syncengine.Result, error) {
		called = true
		if !opts.TwoWay {
			t.Fatal("--two-way was not forwarded")
		}
		return syncengine.Result{}, nil
	}})
	root.SetArgs([]string{"sync", "--profile-dir", "p", "--remote-root", "r", "--local-dir", "l", "--token-file", "t", "--two-way"})
	root.SetOut(&bytes.Buffer{})
	if err := root.ExecuteContext(context.Background()); err != nil || !called {
		t.Fatal("two-way sync command failed", err)
	}
}

func TestSyncReportsUploadedFiles(t *testing.T) {
	root := NewRoot(Services{Sync: func(context.Context, syncengine.Options) (syncengine.Result, error) {
		return syncengine.Result{Downloaded: 1, Uploaded: 2, Trashed: 3}, nil
	}})
	root.SetArgs([]string{"sync", "--profile-dir", "p", "--remote-root", "r", "--local-dir", "l", "--token-file", "t"})
	var out bytes.Buffer
	root.SetOut(&out)
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Downloaded: 1") || !strings.Contains(out.String(), "Uploaded: 2") || !strings.Contains(out.String(), "Trashed: 3") {
		t.Fatalf("sync output did not distinguish uploads from downloads: %q", out.String())
	}
}

func TestConflictCommandsForwardProfileSettings(t *testing.T) {
	policyCalled, listCalled, resolveCalled := false, false, false
	root := NewRoot(Services{
		SetConflictPolicy: func(_ context.Context, opts syncengine.Options, policy syncengine.ConflictPolicy) error {
			policyCalled = opts.RemoteRoot == "r" && policy == syncengine.ConflictKeepLocal
			return nil
		},
		ListConflicts: func(_ context.Context, opts syncengine.Options) ([]syncengine.Conflict, error) {
			listCalled = opts.ProfileDir == "p"
			return nil, nil
		},
		ResolveConflict: func(_ context.Context, opts syncengine.Options, id string, side syncengine.ConflictSide, _ int) error {
			resolveCalled = opts.TokenFile == "t" && id == "conflict-id" && side == syncengine.SideCloud
			return nil
		},
	})
	root.SetOut(&bytes.Buffer{})
	root.SetArgs([]string{"config", "set", "conflict-policy", "keep-local", "--profile-dir", "p", "--remote-root", "r", "--local-dir", "l", "--token-file", "t"})
	if err := root.ExecuteContext(context.Background()); err != nil || !policyCalled {
		t.Fatal("policy command failed", err)
	}
	root.SetArgs([]string{"conflicts", "list", "--profile-dir", "p", "--remote-root", "r", "--local-dir", "l", "--token-file", "t"})
	if err := root.ExecuteContext(context.Background()); err != nil || !listCalled {
		t.Fatal("conflicts list command failed", err)
	}
	root.SetArgs([]string{"conflicts", "resolve", "conflict-id", "--keep", "cloud", "--profile-dir", "p", "--remote-root", "r", "--local-dir", "l", "--token-file", "t"})
	if err := root.ExecuteContext(context.Background()); err != nil || !resolveCalled {
		t.Fatal("conflicts resolve command failed", err)
	}
}
func TestFixtureFlags(t *testing.T) {
	called := false
	root := NewRoot(Services{Verify: func(_ context.Context, o FixtureOptions) (fixture.Report, error) {
		called = true
		if o.Manifest != "manifest" || o.LocalDir != "local" || o.TokenFile != "" {
			t.Fatal("wrong verify options")
		}
		return fixture.Report{Files: 5}, nil
	}})
	root.SetArgs([]string{"fixture", "verify", "--manifest", "manifest", "--local-dir", "local"})
	root.SetOut(&bytes.Buffer{})
	if err := root.ExecuteContext(context.Background()); err != nil || !called {
		t.Fatal("verify flags", err)
	}
	for _, command := range []string{"seed", "inspect", "cleanup"} {
		root := NewRoot(Services{})
		root.SetArgs([]string{"fixture", command})
		root.SetOut(&bytes.Buffer{})
		if err := root.ExecuteContext(context.Background()); err == nil {
			t.Fatal("missing required flags accepted")
		}
	}
}
func TestHelpNoCredentials(t *testing.T) {
	for _, args := range [][]string{{"--help"}, {"sync", "--help"}, {"fixture", "seed", "--help"}} {
		root := NewRoot(Services{})
		root.SetArgs(args)
		root.SetOut(&bytes.Buffer{})
		if err := root.Execute(); err != nil {
			t.Fatal(err)
		}
	}
}
func TestCommandCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	root := NewRoot(Services{Sync: func(ctx context.Context, _ syncengine.Options) (syncengine.Result, error) {
		return syncengine.Result{}, ctx.Err()
	}})
	root.SetArgs([]string{"sync", "--profile-dir", "p", "--remote-root", "r", "--local-dir", "l", "--token-file", "t"})
	if !errors.Is(root.ExecuteContext(ctx), context.Canceled) {
		t.Fatal("context not propagated")
	}
}
func TestCLIOutputRedacted(t *testing.T) {
	root := NewRoot(Services{Sync: func(context.Context, syncengine.Options) (syncengine.Result, error) {
		return syncengine.Result{Skipped: 2}, nil
	}})
	root.SetArgs([]string{"sync", "--profile-dir", "p", "--remote-root", "private-id-sentinel", "--local-dir", "l", "--token-file", "t"})
	var out bytes.Buffer
	root.SetOut(&out)
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "private-id-sentinel") || !strings.Contains(out.String(), "Skipped: 2") {
		t.Fatal("unsafe output")
	}
}

func TestSyncInitialSelectionFlags(t *testing.T) {
	for _, test := range []struct {
		name      string
		flags     []string
		want      []string
		wantError bool
	}{
		{name: "default"},
		{name: "empty", flags: []string{"--include-no-folders"}, want: []string{}},
		{name: "include", flags: []string{"--include-folder", "a", "--include-folder", "b"}, want: []string{"a", "b"}},
		{name: "conflicting", flags: []string{"--include-folder", "a", "--include-no-folders"}, wantError: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			called := false
			root := NewRoot(Services{Sync: func(_ context.Context, opts syncengine.Options) (syncengine.Result, error) {
				called = true
				if !reflect.DeepEqual(opts.InitialFolderIDs, test.want) {
					t.Fatalf("initial selection = %#v, want %#v", opts.InitialFolderIDs, test.want)
				}
				return syncengine.Result{}, nil
			}})
			args := []string{"sync", "--profile-dir", "p", "--remote-root", "r", "--local-dir", "l", "--token-file", "t"}
			root.SetArgs(append(args, test.flags...))
			root.SetOut(&bytes.Buffer{})
			if err := root.Execute(); (err != nil) != test.wantError || called == test.wantError {
				t.Fatalf("called = %t, error = %v", called, err)
			}
		})
	}
}

func TestDiscoverFoldersCommand(t *testing.T) {
	root := NewRoot(Services{DiscoverFolders: func(_ context.Context, rootID, token string) ([]syncengine.SelectionFolder, error) {
		if rootID != "r" || token != "t" {
			t.Fatal("wrong discovery arguments")
		}
		return []syncengine.SelectionFolder{{ID: "a", Path: "A/B"}}, nil
	}})
	root.SetArgs([]string{"folders", "--remote-root", "r", "--token-file", "t"})
	var out bytes.Buffer
	root.SetOut(&out)
	if err := root.Execute(); err != nil || out.String() != "a\tA/B\n" {
		t.Fatalf("output = %q, error = %v", out.String(), err)
	}
}

func TestFixtureDispatch(t *testing.T) {
	remote := FixtureOptions{RunDir: "run", TokenFile: "test"}
	wantErr := errors.New("fixture failed")
	for _, tc := range []struct {
		command, output string
	}{
		{"seed", "Fixture run saved to fixture-dir\n"},
		{"inspect", "Verified files: 2; directories: 1\n"},
		{"cleanup", "Fixture cleanup complete\n"},
	} {
		for _, fail := range []bool{false, true} {
			var called string
			var got FixtureOptions
			var result error
			if fail {
				result = wantErr
			}
			root := NewRoot(Services{
				Seed: func(_ context.Context, o FixtureOptions) (string, error) {
					called, got = "seed", o
					return "fixture-dir", result
				},
				Inspect: func(_ context.Context, o FixtureOptions) (fixture.Report, error) {
					called, got = "inspect", o
					return fixture.Report{Files: 2, Directories: 1}, result
				},
				Cleanup: func(_ context.Context, o FixtureOptions) error { called, got = "cleanup", o; return result },
			})
			args := []string{"fixture", tc.command, "--run-dir", "run", "--token-file", "test"}
			want := remote
			if tc.command == "seed" {
				args = append(args, "--manifest", "manifest")
				want.Manifest = "manifest"
			}
			root.SetArgs(args)
			var out bytes.Buffer
			root.SetOut(&out)
			err := root.Execute()
			if called != tc.command || got != want || !errors.Is(err, result) {
				t.Fatalf("%s dispatch: %s %v %v", tc.command, called, got, err)
			}
			if fail && out.Len() != 0 || !fail && out.String() != tc.output {
				t.Fatalf("%s unexpected output %q", tc.command, out.String())
			}
		}
	}
}

func TestFixtureMissingService(t *testing.T) {
	for _, name := range []string{"inspect", "cleanup", "seed", "verify"} {
		args := []string{"fixture", name}
		if name == "seed" || name == "verify" {
			args = append(args, "--manifest", "m")
		}
		if name == "verify" {
			args = append(args, "--local-dir", "local")
		} else {
			args = append(args, "--run-dir", "run", "--token-file", "test")
		}
		root := NewRoot(Services{})
		root.SetArgs(args)
		if err := root.Execute(); err == nil || err.Error() != "fixture service unavailable" {
			t.Fatalf("%s: %v", name, err)
		}
	}
}

func TestFixtureVerifyRequiresLocalDirectory(t *testing.T) {
	root := NewRoot(Services{})
	root.SetArgs([]string{"fixture", "verify", "--manifest", "m"})
	if err := root.Execute(); err == nil || err.Error() != "--local-dir is required" {
		t.Fatalf("missing local directory: %v", err)
	}
}
