// Command packageclient stages only public desktop OAuth client fields.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/torfstack/grove/internal/auth"
)

func main() {
	if len(os.Args) != 3 || stage(os.Args[1], os.Args[2]) != nil {
		fmt.Fprintln(os.Stderr, "Cannot package Google sign-in. Provide an absolute path to a Google Desktop app client JSON.")
		os.Exit(1)
	}
}

func stage(source, destination string) error {
	if !filepath.IsAbs(source) {
		return errors.New("absolute client path required")
	}
	info, err := os.Stat(source)
	if err != nil || !info.Mode().IsRegular() {
		return errors.New("regular client file required")
	}
	client, err := auth.LoadClient(source)
	if err != nil || !strings.HasSuffix(client.ID, ".apps.googleusercontent.com") {
		return errors.New("invalid Google desktop client")
	}
	data, err := json.Marshal(map[string]map[string]string{
		"installed": {"client_id": client.ID, "client_secret": client.Secret},
	})
	if err != nil {
		return err
	}
	file, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	_, err = file.Write(data)
	return errors.Join(err, file.Close())
}
