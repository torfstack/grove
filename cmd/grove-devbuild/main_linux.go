// Command grove-devbuild installs the staged daemon for local Linux mise builds.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/torfstack/grove/internal/desktop"
	"github.com/torfstack/grove/internal/userpaths"
)

func main() {
	if err := install(); err != nil {
		fmt.Fprintln(os.Stderr, "Grove development build:", err)
		os.Exit(1)
	}
}

func install() error {
	if len(os.Args) != 2 {
		return errors.New("expected a staged daemon path")
	}
	staged, err := os.Lstat(os.Args[1])
	if err != nil || !staged.Mode().IsRegular() || staged.Mode().Perm()&0111 == 0 || filepath.Base(os.Args[1]) != "groved" {
		return errors.New("expected a staged groved executable")
	}
	config, err := userpaths.ConfigHome()
	if err != nil {
		return err
	}
	state, err := userpaths.StateHome()
	if err != nil {
		return err
	}
	dir, err := filepath.EvalSymlinks("bin")
	if err != nil {
		return err
	}
	binary, err := filepath.Abs(filepath.Join(dir, "groved"))
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	return desktop.InstallDevelopmentDaemon(ctx, config, state, os.Args[1], binary)
}
