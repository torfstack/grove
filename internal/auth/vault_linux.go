package auth

import (
	"context"
	"errors"
	"github.com/godbus/dbus/v5"
	"strings"
)

const (
	busName     = "org.freedesktop.secrets"
	servicePath = dbus.ObjectPath("/org/freedesktop/secrets")
	secretAPI   = "org.freedesktop.Secret."
)

type systemVault struct{ interactive bool }
type secretBus struct {
	ctx     context.Context
	conn    *dbus.Conn
	session dbus.ObjectPath
}
type secret struct {
	Session           dbus.ObjectPath
	Parameters, Value []byte
	ContentType       string
}

func connect(ctx context.Context) (*secretBus, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	conn, err := dbus.SessionBusPrivateNoAutoStartup(dbus.WithContext(ctx))
	if err != nil {
		return nil, errUnavailable
	}
	if conn.Auth(nil) != nil || conn.Hello() != nil {
		_ = conn.Close()
		return nil, errUnavailable
	}
	b := &secretBus{ctx: ctx, conn: conn}
	var output dbus.Variant
	if err = b.call(servicePath, "Service.OpenSession", "plain", dbus.MakeVariant("")).Store(&output, &b.session); err != nil {
		_ = conn.Close()
		return nil, b.failure(err)
	}
	return b, nil
}
func (b *secretBus) close() {
	_ = b.call(b.session, "Session.Close").Err
	_ = b.conn.Close()
}
func (b *secretBus) call(path dbus.ObjectPath, method string, args ...any) *dbus.Call {
	return b.conn.Object(busName, path).CallWithContext(b.ctx, secretAPI+method, 0, args...)
}
func (b *secretBus) failure(err error) error {
	if b.ctx.Err() != nil {
		return b.ctx.Err()
	}
	var e dbus.Error
	if errors.As(err, &e) {
		switch {
		case strings.HasSuffix(e.Name, ".IsLocked"):
			return errLocked
		case strings.HasSuffix(e.Name, ".AccessDenied"), strings.HasSuffix(e.Name, ".NotAllowed"):
			return errDenied
		}
	}
	return errUnavailable
}
func attributes(id string) map[string]string {
	return map[string]string{"application": "grove", "connection": id}
}
func (b *secretBus) find(id string) (dbus.ObjectPath, error) {
	var open, locked []dbus.ObjectPath
	if err := b.call(servicePath, "Service.SearchItems", attributes(id)).Store(&open, &locked); err != nil {
		return "", b.failure(err)
	}
	switch {
	case len(open)+len(locked) > 1:
		return "", errDuplicate
	case len(locked) > 0:
		return "", errLocked
	case len(open) == 0:
		return "", errMissing
	}
	return open[0], nil
}
func (systemVault) read(ctx context.Context, id string) ([]byte, error) {
	b, err := connect(ctx)
	if err != nil {
		return nil, err
	}
	defer b.close()
	item, err := b.find(id)
	if err != nil {
		return nil, err
	}
	var value secret
	if err = b.call(item, "Item.GetSecret", b.session).Store(&value); err != nil {
		return nil, b.failure(err)
	}
	return value.Value, nil
}
func (v systemVault) write(ctx context.Context, id string, data []byte) error {
	b, err := connect(ctx)
	if err != nil {
		return err
	}
	defer b.close()
	if v.interactive {
		if err = b.unlockDefault(); err != nil {
			return err
		}
	}
	value := secret{Session: b.session, Value: data, ContentType: "application/octet-stream"}
	item, err := b.find(id)
	if errors.Is(err, errMissing) {
		return b.create(id, value)
	}
	if err != nil {
		return err
	}
	if err = b.call(item, "Item.SetSecret", value).Err; err != nil {
		return b.failure(err)
	}
	return nil
}
func (b *secretBus) create(id string, value secret) error {
	var collection, item, prompt dbus.ObjectPath
	if err := b.call(servicePath, "Service.ReadAlias", "default").Store(&collection); err != nil {
		return b.failure(err)
	}
	if collection == "/" {
		return errors.New("create and unlock a default login keyring before signing in")
	}
	props := map[string]dbus.Variant{
		secretAPI + "Item.Label":      dbus.MakeVariant("Grove Google Drive"),
		secretAPI + "Item.Attributes": dbus.MakeVariant(attributes(id)),
	}
	if err := b.call(collection, "Collection.CreateItem", props, value, false).Store(&item, &prompt); err != nil {
		return b.failure(err)
	}
	if prompt != "/" || item == "/" {
		return errLocked
	}
	return nil
}
func (systemVault) remove(ctx context.Context, id string) error {
	b, err := connect(ctx)
	if err != nil {
		return err
	}
	defer b.close()
	item, err := b.find(id)
	if err != nil {
		return err
	}
	var prompt dbus.ObjectPath
	if err = b.call(item, "Item.Delete").Store(&prompt); err != nil {
		return b.failure(err)
	}
	if prompt != "/" {
		return errDenied
	}
	return nil
}

// Only explicit sign-in may request a provider prompt. Some providers keep
// their Secret Service collection locked even when the wallet is open.
func (b *secretBus) unlockDefault() error {
	var collection, prompt dbus.ObjectPath
	if err := b.call(servicePath, "Service.ReadAlias", "default").Store(&collection); err != nil {
		return b.failure(err)
	}
	if collection == "/" {
		return errors.New("create and unlock a default login keyring before signing in")
	}
	var unlocked []dbus.ObjectPath
	if err := b.call(servicePath, "Service.Unlock", []dbus.ObjectPath{collection}).Store(&unlocked, &prompt); err != nil {
		return b.failure(err)
	}
	if prompt == "/" {
		return nil
	}
	signals := make(chan *dbus.Signal, 1)
	b.conn.Signal(signals)
	defer b.conn.RemoveSignal(signals)
	if err := b.conn.AddMatchSignalContext(b.ctx, dbus.WithMatchObjectPath(prompt), dbus.WithMatchInterface(secretAPI+"Prompt"), dbus.WithMatchMember("Completed")); err != nil {
		return b.failure(err)
	}
	if err := b.call(prompt, "Prompt.Prompt", "").Err; err != nil {
		return b.failure(err)
	}
	select {
	case <-b.ctx.Done():
		return b.ctx.Err()
	case signal := <-signals:
		if signal == nil || signal.Path != prompt || len(signal.Body) != 2 || signal.Body[0] != false {
			return errDenied
		}
		return nil
	}
}
