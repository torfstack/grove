//go:build grove_desktop && !grove_preview

package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestMacSetupBindings(t *testing.T) {
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("GROVE_GOOGLE_CLIENT_FILE", "")
	contents := filepath.Join(home, "Grove Test.app", "Contents")
	helpers := filepath.Join(contents, "Helpers")
	if err := os.MkdirAll(helpers, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(helpers, "groved"), []byte("fixture"), 0700); err != nil {
		t.Fatal(err)
	}
	d, err := newSetupDesktop(filepath.Join(contents, "MacOS", "grove-desktop"), 1)
	if err != nil {
		t.Fatal(err)
	}
	view := d.Status(t.Context())
	if view.Stage != "setup" || view.ReviewOnly == syncEnabled || view.MacSync != syncEnabled || view.SignedIn || view.HasGoogleClient {
		t.Fatal("unexpected Mac onboarding state")
	}
	typ := reflect.TypeOf(d)
	if syncEnabled {
		exe := filepath.Join(contents, "MacOS", "grove-desktop")
		other, err := newSetupDesktop(exe, 2)
		if err != nil || other.Status(t.Context()).AccountNumber != 2 || view.AccountNumber != 1 || d.setup.ConfigDir() == other.setup.ConfigDir() {
			t.Fatal("Mac account binding")
		}
		if _, err := newSetupDesktop(exe, 3); err == nil {
			t.Fatal("accepted invalid account")
		}
		for _, name := range []string{"Status", "SignIn", "Destination", "Browse", "Start", "Retry", "Change", "Account", "Folders", "Conflicts", "BrowseShared", "Activity", "ExportDiagnostics", "OpenFolder", "OpenOtherAccount", "Disconnect", "Reset"} {
			if _, ok := typ.MethodByName(name); !ok {
				t.Fatalf("missing binding %s", name)
			}
		}
		return
	}
	if typ.NumMethod() != 4 {
		t.Fatalf("unexpected bindings: %d", typ.NumMethod())
	}
	for _, name := range []string{"Status", "SignIn", "Destination", "Browse"} {
		if _, ok := typ.MethodByName(name); !ok {
			t.Fatalf("missing binding %s", name)
		}
	}
}
