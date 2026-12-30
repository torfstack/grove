package auth

import (
	"context"
	"errors"
	"os"

	"path/filepath"

	"testing"

	"github.com/godbus/dbus/v5"
)

func TestNativeLockedLogin(t *testing.T) {
	if os.Getenv("GROVE_TEST_GNOME") != "1" || os.Getenv("HOME") != filepath.Dir(os.Args[0]) {
		t.Skip("requires private GNOME session")
	}
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "token.json")
	if err := saveNative(ctx, systemVault{}, path, testRecord()); err != nil {
		t.Fatal(err)
	}
	b, err := connect(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer b.close()
	var collection dbus.ObjectPath
	if err = b.call(servicePath, "Service.ReadAlias", "default").Store(&collection); err != nil {
		t.Fatal(err)
	}
	if err = b.call(servicePath, "Service.Lock", []dbus.ObjectPath{collection}).Err; err != nil {
		t.Fatal(err)
	}
	if _, err = OpenSession(ctx, path, "read-only"); !errors.Is(err, errLocked) {
		t.Fatalf("locked login: %v", err)
	}
	if err = RemoveNative(ctx, path); !errors.Is(err, errLocked) {
		t.Fatal("locked item treated as absent")
	}
	password := secret{Session: b.session, Value: []byte("fixture"), ContentType: "text/plain"}
	if err = b.conn.Object(busName, servicePath).CallWithContext(ctx, "org.gnome.keyring.InternalUnsupportedGuiltRiddenInterface.UnlockWithMasterPassword", 0, collection, password).Err; err != nil {
		t.Fatal(err)
	}
	if _, err = LoadRecord(path); err != nil {
		t.Fatal(err)
	}
	if err = RemoveNative(ctx, path); err != nil {
		t.Fatal(err)
	}
}

func TestNativeUnavailable(t *testing.T) {
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", "unix:path="+filepath.Join(t.TempDir(), "missing"))
	path := filepath.Join(t.TempDir(), "token.json")
	if err := saveNative(t.Context(), systemVault{}, path, testRecord()); !errors.Is(err, errUnavailable) {
		t.Fatal(err)
	}
	if _, err := LoadRecord(path); !errors.Is(err, errUnavailable) {
		t.Fatal("fell back to file")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := connect(ctx); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	b := secretBus{ctx: t.Context()}
	if !errors.Is(b.failure(dbus.Error{Name: "org.freedesktop.DBus.Error.AccessDenied"}), errDenied) {
		t.Fatal("access denial misclassified")
	}
}
