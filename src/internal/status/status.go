// Package status writes the small status file shared by the headless service,
// GUI and system tray.
package status

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// LastJob is the most recent print job summary.
type LastJob struct {
	ID       string `json:"id,omitempty"`
	Status   string `json:"status,omitempty"`
	Template string `json:"template,omitempty"`
	Printer  string `json:"printer,omitempty"`
	At       string `json:"at,omitempty"`
}

// Status is the service state visible to the tray.
type Status struct {
	State     string   `json:"state"`
	Message   string   `json:"message,omitempty"`
	Version   string   `json:"version,omitempty"`
	PID       int      `json:"pid,omitempty"`
	UpdatedAt string   `json:"updatedAt"`
	Queue     int      `json:"queue,omitempty"`
	LastJob   *LastJob `json:"lastJob,omitempty"`
}

// Path returns the preferred status path. A service uses ProgramData (Windows)
// or /var/lib/sld (Linux); interactive mode uses the user config directory.
func Path() string {
	if value := os.Getenv("SLD_STATUS_PATH"); value != "" {
		return value
	}
	service := os.Getenv("SLD_SERVICE") == "1"
	if runtime.GOOS == "windows" {
		if service {
			if dir := os.Getenv("PROGRAMDATA"); dir != "" {
				return filepath.Join(dir, "SLD", "status.json")
			}
		}
		if dir, err := os.UserConfigDir(); err == nil {
			return filepath.Join(dir, "SLD", "status.json")
		}
	}
	if service {
		return "/var/lib/sld/status.json"
	}
	if dir, err := os.UserConfigDir(); err == nil {
		return filepath.Join(dir, "SLD", "status.json")
	}
	return "status.json"
}

// Write atomically writes a status file.
func Write(s Status) error {
	if s.UpdatedAt == "" {
		s.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	}
	path := Path()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// Read reads the preferred status path.
func Read() (Status, error) {
	return readPath(Path())
}

// ReadAny returns the newest readable status from service and user paths.
func ReadAny() (Status, error) {
	paths := []string{Path()}
	if runtime.GOOS == "windows" {
		if dir := os.Getenv("PROGRAMDATA"); dir != "" {
			paths = append(paths, filepath.Join(dir, "SLD", "status.json"))
		}
		if dir, err := os.UserConfigDir(); err == nil {
			paths = append(paths, filepath.Join(dir, "SLD", "status.json"))
		}
	} else {
		paths = append(paths, "/var/lib/sld/status.json")
		if dir, err := os.UserConfigDir(); err == nil {
			paths = append(paths, filepath.Join(dir, "SLD", "status.json"))
		}
	}
	var best Status
	var bestTime time.Time
	found := false
	for _, path := range paths {
		s, err := readPath(path)
		if err != nil {
			continue
		}
		t, err := time.Parse(time.RFC3339, s.UpdatedAt)
		if err != nil || t.After(bestTime) {
			best = s
			bestTime = t
			found = true
		}
	}
	if !found {
		return Status{}, os.ErrNotExist
	}
	return best, nil
}

func readPath(path string) (Status, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Status{}, err
	}
	var s Status
	if err := json.Unmarshal(data, &s); err != nil {
		return Status{}, err
	}
	return s, nil
}
