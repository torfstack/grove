package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/torfstack/grove/internal/privatefs"
)

var (
	errUnavailable = errors.New("credential store unavailable, start your desktop credential service and retry")
	errLocked      = errors.New("credential store locked, unlock your login keyring and retry")
	errDenied      = errors.New("credential access denied, allow Grove in your credential manager and retry")
	errMissing     = errors.New("credential missing, sign in again")
	errDuplicate   = errors.New("multiple Grove credentials match, check your credential manager")
	errChanged     = errors.New("credential reference changed, retry sign-in")
)

type vault interface {
	read(context.Context, string) ([]byte, error)
	write(context.Context, string, []byte) error
	remove(context.Context, string) error
}

type reference struct {
	Native string `json:"grove_native"`
}

func readReference(path string) (string, error) {
	if err := checkDestination(path); err != nil {
		return "", err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", errors.New("cannot read credential reference")
	}
	var ref reference
	if json.Unmarshal(data, &ref) != nil {
		return "", errChanged
	}
	if ref.Native == "" {
		return "", nil
	}
	return credentialID(path, ref.Native)
}

func credentialID(path, nonce string) (string, error) {
	canonical, err := privatefs.Canonical(path)
	raw, decodeErr := hex.DecodeString(nonce)
	if err != nil || decodeErr != nil || len(raw) != 16 {
		return "", errChanged
	}
	return fmt.Sprintf("%x", sha256.Sum256([]byte(canonical+"\x00"+nonce))), nil
}

func ensureReference(path string) (string, error) {
	id, err := readReference(path)
	if err != nil || id != "" {
		return id, err
	}
	if _, err = os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		return "", errors.New("existing token file, choose a fresh path for native storage")
	}
	var nonce [16]byte
	if _, err = rand.Read(nonce[:]); err != nil {
		return "", errors.New("cannot create credential reference")
	}
	ref := reference{Native: hex.EncodeToString(nonce[:])}
	// Publish the locator first so even an uncertain first write can be retried.
	if err = privatefs.WriteJSON(path, ref); err != nil {
		return "", err
	}
	return credentialID(path, ref.Native)
}

// SaveNative stores a new grant while the caller owns the token lease.
func SaveNative(ctx context.Context, path string, r Record) error {
	return saveNative(ctx, systemVault{interactive: true}, path, r)
}
func saveNative(ctx context.Context, v vault, path string, r Record) error {
	if !validRecord(r) {
		return errors.New("invalid credential")
	}
	data, err := json.Marshal(r)
	if err != nil {
		return errors.New("cannot encode credential")
	}
	id, err := ensureReference(path)
	if err != nil {
		return err
	}
	if r.native != "" && id != r.native {
		return errChanged
	}
	limit := 5 * time.Second
	if r.native == "" {
		limit = 60 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	return v.write(ctx, id, data)
}

func loadCredential(ctx context.Context, v vault, path string) (Record, error) {
	if staged := pending(ctx, path); staged != nil {
		return staged.record, nil
	}
	id, err := readReference(path)
	if err != nil {
		return Record{}, err
	}
	if id == "" {
		return loadFile(path)
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	data, err := v.read(ctx, id)
	if err != nil {
		return Record{}, err
	}
	r, err := decodeCredential(data)
	r.native = id
	return r, err
}

func ReplaceCredential(ctx context.Context, path string, r Record) error {
	if staged := pending(ctx, path); staged != nil {
		staged.record = r
		return nil
	}
	id, err := readReference(path)
	if err != nil {
		return err
	}
	if r.native != "" && id != r.native {
		return errChanged
	}
	if id != "" {
		return saveNative(ctx, systemVault{}, path, r)
	}
	return SaveRecord(path, r)
}

// RemoveNative runs under the same token lease as session refresh. The
// caller removes the reference only after deletion is confirmed.
func RemoveNative(ctx context.Context, path string) error {
	id, err := readReference(path)
	if err != nil || id == "" {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	err = systemVault{}.remove(ctx, id)
	if errors.Is(err, errMissing) {
		return nil
	}
	return err
}

type pendingKey struct{}
type Grant struct {
	path   string
	record Record
}

// StageGrant scopes a temporary grant to the verification session. Only the
// lock file is created on disk, even if Google refreshes the grant.
func StageGrant(ctx context.Context, path string) (context.Context, *Grant, error) {
	canonical, err := privatefs.Canonical(path)
	if err != nil {
		return ctx, nil, err
	}
	g := &Grant{path: canonical}
	return context.WithValue(ctx, pendingKey{}, g), g, nil
}
func pending(ctx context.Context, path string) *Grant {
	g, _ := ctx.Value(pendingKey{}).(*Grant)
	if g != nil && g.path == path {
		return g
	}
	return nil
}
func (g *Grant) Replacement(previous Record) Record {
	r := g.record
	r.native = previous.native
	return r
}
