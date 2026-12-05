//go:build linux

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func registerFileAssociation() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	appDir := filepath.Join(home, ".local", "share", "applications")
	mimeDir := filepath.Join(home, ".local", "share", "mime", "packages")
	if err := os.MkdirAll(appDir, 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(mimeDir, 0o755); err != nil {
		return err
	}
	desktop := fmt.Sprintf(`[Desktop Entry]
Type=Application
Name=Simple Label Designer
Comment=Design and print labels
Exec="%s" %%f
Terminal=false
Categories=Graphics;
MimeType=application/vnd.sld+json;
`, exe)
	if err := os.WriteFile(filepath.Join(appDir, "sld.desktop"), []byte(desktop), 0o644); err != nil {
		return err
	}
	mime := `<?xml version="1.0" encoding="UTF-8"?>
<mime-info xmlns="http://www.freedesktop.org/standards/shared-mime-info">
  <mime-type type="application/vnd.sld+json">
    <comment>Simple Label Designer template</comment>
    <glob pattern="*.sld"/>
  </mime-type>
</mime-info>
`
	if err := os.WriteFile(filepath.Join(mimeDir, "sld.xml"), []byte(mime), 0o644); err != nil {
		return err
	}
	_ = exec.Command("update-mime-database", filepath.Join(home, ".local", "share", "mime")).Run()
	_ = exec.Command("xdg-mime", "default", "sld.desktop", "application/vnd.sld+json").Run()
	return nil
}
