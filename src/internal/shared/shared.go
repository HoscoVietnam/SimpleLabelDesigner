// Package shared stores settings that must be visible to both the desktop app
// and the headless Windows service.
//
// On Windows the folder is %PROGRAMDATA%\SLD\shared (or SLD_SHARED_DIR when
// set). The machine installer grants standard users write access to this
// folder, so the GUI and a LocalSystem service can use the same template
// library. On other platforms the shared folder is disabled unless
// SLD_SHARED_DIR is set, which keeps normal per-user installs isolated.
package shared

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const settingsFile = "settings.json"

// Settings is the shared configuration written by the GUI and read by the
// service.
type Settings struct {
	TemplateFolder string `json:"templateFolder,omitempty"`
}

// Dir returns the shared settings folder, or "" when sharing is unavailable.
func Dir() string {
	if dir := strings.TrimSpace(os.Getenv("SLD_SHARED_DIR")); dir != "" {
		return dir
	}
	if runtime.GOOS == "windows" {
		if dir := strings.TrimSpace(os.Getenv("PROGRAMDATA")); dir != "" {
			return filepath.Join(dir, "SLD", "shared")
		}
	}
	return ""
}

// SettingsPath returns the shared settings file path.
func SettingsPath() string {
	dir := Dir()
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, settingsFile)
}

// Load reads shared settings. A missing file is not an error.
func Load() (Settings, error) {
	path := SettingsPath()
	if path == "" {
		return Settings{}, nil
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Settings{}, nil
	}
	if err != nil {
		return Settings{}, err
	}
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	var s Settings
	if err := json.Unmarshal(data, &s); err != nil {
		return Settings{}, err
	}
	s.TemplateFolder = strings.TrimSpace(s.TemplateFolder)
	return s, nil
}

// Save writes shared settings. It fails when the shared folder is not
// available or not writable; callers may treat that as a best-effort failure.
func Save(s Settings) error {
	dir := Dir()
	if dir == "" {
		return errors.New("shared settings are not available")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	s.TemplateFolder = strings.TrimSpace(s.TemplateFolder)
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	path := filepath.Join(dir, settingsFile)
	tmp, err := os.CreateTemp(dir, ".settings-*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(name)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(name)
		return err
	}
	if err := os.Rename(name, path); err != nil {
		// Windows refuses to replace an existing file with Rename.
		_ = os.Remove(path)
		if err := os.Rename(name, path); err != nil {
			os.Remove(name)
			return err
		}
	}
	return nil
}

// DefaultTemplateFolder returns the shared template folder, or "".
func DefaultTemplateFolder() string {
	dir := Dir()
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, "templates")
}

// Writable reports whether path can be created and written by the current
// user. It is used to fall back to the per-user folder when ProgramData is
// read-only (for example a per-user installation).
func Writable(path string) bool {
	path = strings.TrimSpace(path)
	if path == "" {
		return false
	}
	if err := os.MkdirAll(path, 0o755); err != nil {
		return false
	}
	f, err := os.CreateTemp(path, ".sld-write-*")
	if err != nil {
		return false
	}
	name := f.Name()
	_ = f.Close()
	_ = os.Remove(name)
	return true
}
