package tui

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// State belongs to this user and checkout, not to the project's issue files.
type sessionState struct {
	Filters      map[string]savedFilter `json:"filters,omitempty"`
	FilterMode   filterMode             `json:"filterMode,omitempty"`
	Mode         planningMode           `json:"mode"`
	Selection    [modeCount]string      `json:"selection"`
	Filter       string                 `json:"filter"`
	Tag          string                 `json:"tag"`
	PreviewWidth int                    `json:"previewWidth"`
	HidePreview  bool                   `json:"hidePreview"`
	ShowArchive  bool                   `json:"showArchive"`
}

func statePath(root string) (string, error) {
	dir := os.Getenv("XDG_STATE_HOME")
	if !filepath.IsAbs(dir) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, ".local", "state")
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "beans", "tui", fmt.Sprintf("%x.json", sha256.Sum256([]byte(abs)))), nil
}

func (a *App) restore(path string) error {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var state sessionState
	if err := json.Unmarshal(data, &state); err != nil {
		return err
	}
	if state.Mode < 0 || state.Mode >= modeCount {
		return fmt.Errorf("invalid planning view %d", state.Mode)
	}
	a.saved = state
	a.list.mode = state.Mode
	a.list.filter.SetValue(state.Filter)
	a.list.tagFilter = state.Tag
	a.list.filterMode = state.FilterMode
	a.list.showArchived = state.ShowArchive
	return nil
}

func (a *App) save(path string) error {
	state := a.saved
	state.Mode = a.list.mode
	state.Selection[state.Mode] = a.list.currentID()
	state.Filter = a.list.filter.Value()
	state.Tag = a.list.tagFilter
	state.FilterMode = a.list.filterMode
	state.ShowArchive = a.list.showArchived
	data, err := json.Marshal(state)
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".tui-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, writeErr := f.Write(data)
	if err := errors.Join(writeErr, f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
