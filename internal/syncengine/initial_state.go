package syncengine

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"hash"
	"io"
	"maps"
	"os"
	"path/filepath"

	"github.com/torfstack/grove/internal/privatefs"
)

const initialBlock = 32
const checkpointVersion = 4

var errInitialHistory = errors.New("invalid or missing initial sync history")

type stateRecord struct {
	State
	Prefix *initialPrefix `json:"initial_prefix,omitempty"`
}

type initialPrefix struct {
	ID      string `json:"id"`
	Version int    `json:"version"`
	Bytes   int64  `json:"bytes"`
	Count   int    `json:"count"`
	Digest  string `json:"sha256"`
}

func (p initialPrefix) path(profile string) string {
	return filepath.Join(profile, ".grove-initial-"+p.ID)
}

type historyBlock struct {
	Completed  []Completed             `json:"completed,omitempty"`
	Identities map[string]FileIdentity `json:"identities,omitempty"`
}

type historyHeader struct {
	Version      int     `json:"version"`
	ProbePath    string  `json:"probe_path,omitempty"`
	ProbeEntries []Entry `json:"probe_entries,omitempty"`
	ID           string  `json:"id"`
	Binding      Binding `json:"binding"`
}

type initialSource struct {
	path string
	info os.FileInfo
}

// Only retire the file observed by this writer, after its replacement is durable.
func (s *initialSource) retire(profile string) {
	if s == nil || s.info == nil || filepath.Dir(s.path) != profile {
		return
	}
	if info, err := os.Lstat(s.path); err == nil && os.SameFile(info, s.info) {
		_ = os.Remove(s.path)
	}
	s.info = nil
}

func readState(profile string) (State, error) {
	var record stateRecord
	if err := privatefs.ReadJSON(filepath.Join(profile, "state.json"), &record); err != nil {
		return State{}, err
	}
	s, p := record.State, record.Prefix
	if p == nil && s.Version != checkpointVersion {
		return s, nil
	}
	if p == nil || s.Version != checkpointVersion || s.PopulationComplete || s.Transaction != nil || len(s.Conflicts) > 0 ||
		len(s.Completed) >= initialBlock || len(s.ProbeEntries) != 0 || len(s.ProbeIdentities) != 0 {
		return State{}, errInitialHistory
	}
	if p.Version < 2 || p.Version > 3 || !validHash(p.ID, 16) || p.Bytes <= 0 || p.Count < 0 || !validHash(p.Digest, sha256.Size) {
		return State{}, errInitialHistory
	}
	path := p.path(profile)
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() < p.Bytes {
		return State{}, errInitialHistory
	}
	file, err := os.Open(path)
	if err != nil {
		return State{}, errInitialHistory
	}
	defer func() { _ = file.Close() }()
	current, err := file.Stat()
	if err != nil || !os.SameFile(info, current) {
		return State{}, errInitialHistory
	}

	// Ignore uncommitted bytes appended before a crash or failed state rename.
	digest := sha256.New()
	limited := &io.LimitedReader{R: file, N: p.Bytes}
	decoder := json.NewDecoder(io.TeeReader(limited, digest))
	decoder.DisallowUnknownFields()
	var header historyHeader
	if decoder.Decode(&header) != nil || header.ID != p.ID || header.Binding != s.Binding || header.Version != p.Version {
		return State{}, errInitialHistory
	}
	if s.ProbePath != "" {
		if header.ProbePath != s.ProbePath || len(header.ProbeEntries) == 0 || s.Pending != nil {
			return State{}, errInitialHistory
		}
		s.ProbeEntries = header.ProbeEntries
		s.ProbeIdentities = make(map[string]FileIdentity)
	}
	completed, err := readHistoryBlocks(decoder, header, &s)
	if err != nil {
		return State{}, err
	}
	if limited.N != 0 || len(completed) != p.Count || hex.EncodeToString(digest.Sum(nil)) != p.Digest {
		return State{}, errInitialHistory
	}
	s.Completed = append(completed, s.Completed...)
	s.Version = p.Version
	s.source = &initialSource{path: path, info: info}
	return s, nil
}

func readHistoryBlocks(decoder *json.Decoder, header historyHeader, s *State) ([]Completed, error) {
	var completed []Completed
	for {
		var block historyBlock
		err := decoder.Decode(&block)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, errInitialHistory
		}
		switch {
		case len(block.Completed) == initialBlock && len(block.Identities) == 0:
			completed = append(completed, block.Completed...)
		case len(block.Completed) == 0 && len(block.Identities) > 0 && header.ProbePath != "":
			if s.ProbePath != "" {
				maps.Copy(s.ProbeIdentities, block.Identities)
			}
		default:
			return nil, errInitialHistory
		}
	}
	return completed, nil
}

func appendOnlyInitial(s State, plan Plan) bool {
	if s.PopulationComplete || s.Transaction != nil || len(s.Conflicts) > 0 {
		return false
	}
	for _, op := range plan.Operations {
		switch op.Kind {
		case OpSkip:
		case OpDownload, OpMkdir:
			if len(op.Before) != 0 {
				return false
			}
		default:
			return false
		}
	}
	return true
}

type initialWriter struct {
	profile string
	file    *os.File
	digest  hash.Hash
	prefix  initialPrefix
	source  *initialSource
	failed  bool
}

func (w *initialWriter) open(s State) error {
	id := nonce()
	if id == "" {
		return errors.New("cannot identify initial history")
	}
	w.prefix = initialPrefix{ID: id, Version: s.Version}
	path := w.prefix.path(w.profile)
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return errors.New("cannot create initial history")
	}
	w.file = file
	info, err := file.Stat()
	if err != nil {
		return errors.New("cannot inspect initial history")
	}
	w.source = &initialSource{path: path, info: info}
	w.digest = sha256.New()
	if err := w.appendRecord(historyHeader{Version: s.Version, ID: id, Binding: s.Binding, ProbePath: s.ProbePath, ProbeEntries: s.ProbeEntries}); err != nil {
		return err
	}
	dir, err := os.Open(w.profile)
	if err != nil {
		return errors.New("cannot open initial history directory")
	}
	defer func() { _ = dir.Close() }()
	if dir.Sync() != nil {
		return errors.New("cannot sync initial history directory")
	}
	return nil
}

func (w *initialWriter) close() {
	if w.file != nil {
		_ = w.file.Close()
		w.file = nil
	}
}

func (w *initialWriter) save(s State) (err error) {
	if w.failed {
		return errInitialHistory
	}
	defer func() { w.failed = err != nil }()
	if s.PopulationComplete {
		if err := saveState(w.profile, s); err != nil {
			return err
		}
		w.close()
		w.source.retire(w.profile)
		return nil
	}
	if w.file == nil && len(s.Completed) < initialBlock && len(s.ProbeEntries) < initialBlock {
		clear(s.probeChanges)
		return saveState(w.profile, s)
	}
	if w.file == nil {
		if err := w.open(s); err != nil {
			return err
		}
	}
	if err := w.appendChanges(s); err != nil {
		return err
	}
	s.ProbeEntries = nil
	s.ProbeIdentities = nil
	s.Version = checkpointVersion
	s.Completed = s.Completed[w.prefix.Count:]
	if err := privatefs.WriteCompactJSON(filepath.Join(w.profile, "state.json"), stateRecord{State: s, Prefix: &w.prefix}); err != nil {
		return err
	}
	clear(s.probeChanges)
	s.source.retire(w.profile)
	return nil
}

func (w *initialWriter) appendRecord(record any) error {
	data, err := json.Marshal(record)
	if err != nil {
		return errors.New("cannot encode initial history")
	}
	data = append(data, '\n')
	if _, err = w.file.Write(data); err != nil {
		return errors.New("cannot append initial history")
	}
	_, _ = w.digest.Write(data)
	w.prefix.Bytes += int64(len(data))
	return nil
}

func (w *initialWriter) appendChanges(s State) error {
	completed := s.Completed
	if len(completed) < w.prefix.Count {
		return errInitialHistory
	}
	if len(completed)-w.prefix.Count < initialBlock && len(s.probeChanges) == 0 && w.prefix.Digest != "" {
		return nil
	}
	for len(completed)-w.prefix.Count >= initialBlock {
		if err := w.appendRecord(historyBlock{Completed: completed[w.prefix.Count : w.prefix.Count+initialBlock]}); err != nil {
			return err
		}
		w.prefix.Count += initialBlock
	}
	if len(s.probeChanges) > 0 {
		if err := w.appendRecord(historyBlock{Identities: s.probeChanges}); err != nil {
			return err
		}
	}
	if err := w.file.Sync(); err != nil {
		return errors.New("cannot sync initial history")
	}
	w.prefix.Digest = hex.EncodeToString(w.digest.Sum(nil))
	return nil
}
