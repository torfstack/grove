package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/torfstack/grove/internal/auth"
)

func TestStage(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "client.json")
	dst := filepath.Join(dir, "package.json")
	input := `{"installed":{"client_id":"test.apps.googleusercontent.com","client_secret":"fixture","token_uri":"discard"},"refresh_token":"discard"}`
	if err := os.WriteFile(source, []byte(input), 0600); err != nil {
		t.Fatal(err)
	}
	if err := stage(source, dst); err != nil {
		t.Fatal(err)
	}
	c, err := auth.LoadClient(dst)
	if err != nil || c.ID != "test.apps.googleusercontent.com" || c.Secret != "fixture" {
		t.Fatal("package did not preserve the desktop client")
	}
	data, err := os.ReadFile(dst)
	if err != nil || bytes.Contains(data, []byte("discard")) {
		t.Fatal("unexpected fields in package")
	}
	if stage(source, dst) == nil {
		t.Fatal("replaced existing destination")
	}
}

func TestRejectInvalidPackageInput(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "source.json")
	dst := filepath.Join(dir, "out.json")
	for _, input := range []string{
		`{"web":{"client_id":"test.apps.googleusercontent.com","client_secret":"fixture"}}`,
		`{"installed":{"client_id":"invalid","client_secret":"fixture"}}`,
		`{"access_token":"fixture"}`, "{",
	} {
		if err := os.WriteFile(source, []byte(input), 0600); err != nil {
			t.Fatal(err)
		}
		for _, path := range []string{source, dir, "source.json"} {
			if stage(path, dst) == nil {
				t.Fatal("accepted invalid package input")
			}
		}
		if _, err := os.Stat(dst); !os.IsNotExist(err) {
			t.Fatal("invalid input left staged data")
		}
	}
}
