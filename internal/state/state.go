// Package state remembers where the last install went.
package state

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
)

// State is what the menu shows and Repair/Uninstall reuse.
type State struct {
	PhoenixPath     string `json:"phoenix_path,omitempty"`
	PhoenixVersion  string `json:"phoenix_version,omitempty"`
	SunbirdPath     string `json:"sunbird_path,omitempty"`
	Source          string `json:"source,omitempty"`
	Renderer        string `json:"renderer,omitempty"`
	NoHardwareVideo bool   `json:"no_hardware_video,omitempty"`
	SoftwareGL      bool   `json:"software_gl,omitempty"`
	ForceX11        bool   `json:"force_x11,omitempty"`
}

// Dir is the per-user installer directory.
func Dir() (string, error) {
	switch runtime.GOOS {
	case "windows":
		base := os.Getenv("LOCALAPPDATA")
		if base == "" {
			base = os.Getenv("APPDATA")
		}
		return filepath.Join(base, "phoenix-installer"), nil
	case "darwin":
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, "Library", "Application Support", "phoenix-installer"), nil
	default:
		base := os.Getenv("XDG_DATA_HOME")
		if base == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}
			base = filepath.Join(home, ".local", "share")
		}
		return filepath.Join(base, "phoenix-installer"), nil
	}
}

func file() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "state.json"), nil
}

// Load returns an empty State when nothing has been saved yet.
func Load() (State, error) {
	path, err := file()
	if err != nil {
		return State{}, err
	}
	body, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return State{}, nil
	}
	if err != nil {
		return State{}, err
	}
	var s State
	if err := json.Unmarshal(body, &s); err != nil {
		return State{}, err
	}
	return s, nil
}

// Save writes state atomically.
func Save(s State) error {
	path, err := file()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	body, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, body, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
