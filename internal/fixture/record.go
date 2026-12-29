package fixture

import (
	"errors"
	"github.com/torfstack/grove/internal/privatefs"
	"path/filepath"
)

type Run struct {
	Version  int      `json:"version"`
	RunID    string   `json:"run_id"`
	Manifest Manifest `json:"manifest"`
	Change   *Change  `json:"change,omitempty"`
	Objects  []Object `json:"objects"`
}
type Object struct {
	LogicalID string `json:"logical_id"`
	RemoteID  string `json:"remote_id,omitempty"`
	ParentID  string `json:"parent_id,omitempty"`
	Status    string `json:"status"`
}

func saveRun(dir string, r Run) error { return privatefs.WriteJSON(filepath.Join(dir, "run.json"), r) }
func LoadRun(dir string) (Run, error) {
	var r Run
	if err := privatefs.ReadJSON(filepath.Join(dir, "run.json"), &r); err != nil {
		return Run{}, err
	}
	if r.Version != 1 || len(r.RunID) != 32 {
		return Run{}, errors.New("invalid fixture run")
	}
	if _, err := manifestPaths(r.Manifest); err != nil {
		return Run{}, err
	}
	if err := validateRunObjects(r); err != nil {
		return Run{}, err
	}
	if err := validateChange(r); err != nil {
		return Run{}, err
	}
	return r, nil
}

func validateRunObjects(r Run) error {
	entries := runEntries(r)
	objects := map[string]Object{}
	for _, object := range r.Objects {
		objects[object.LogicalID] = object
	}
	logical := map[string]bool{}
	remote := map[string]bool{}
	for _, o := range r.Objects {
		if logical[o.LogicalID] || o.LogicalID == "" {
			return errors.New("invalid fixture run entries")
		}
		logical[o.LogicalID] = true
		if err := validateObjectParent(o, entries, objects); err != nil {
			return err
		}
		if o.Status != "pending" && o.RemoteID == "" {
			return errors.New("missing confirmed fixture identity")
		}
		if o.RemoteID != "" {
			if remote[o.RemoteID] {
				return errors.New("duplicate fixture remote identity")
			}
			remote[o.RemoteID] = true
		}
		if o.Status != "pending" && o.Status != "created" && o.Status != "trashed" {
			return errors.New("invalid fixture run status")
		}
	}
	return nil
}

func validateObjectParent(o Object, entries map[string]Entry, objects map[string]Object) error {
	entry, ok := entries[o.LogicalID]
	if !ok {
		return errors.New("unrecognized fixture logical identity")
	}
	if entry.Parent == "" {
		if o.ParentID != "" {
			return errors.New("invalid fixture root parent")
		}
	} else {
		parent, ok := objects[entry.Parent]
		if !ok || parent.RemoteID == "" || parent.RemoteID != o.ParentID {
			return errors.New("fixture parent does not match manifest")
		}
	}
	return nil
}
