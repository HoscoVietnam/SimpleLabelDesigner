//go:build windows

// Command sld-tray shows SLD service status in the Windows notification area.
package main

import (
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/getlantern/systray"
	"github.com/withcoresystem/sld/internal/status"
)

//go:embed icon.ico
var icon []byte

var statusItem *systray.MenuItem

func main() {
	systray.Run(onReady, func() {})
}

func onReady() {
	systray.SetIcon(icon)
	systray.SetTitle("SLD")
	systray.SetTooltip("SLD service status")

	statusItem = systray.AddMenuItem("Status: starting…", "Current service state")
	statusItem.Disable()
	systray.AddSeparator()
	openGUI := systray.AddMenuItem("Open SLD", "Open the designer")
	openLogs := systray.AddMenuItem("Open logs", "Open the SLD log folder")
	openData := systray.AddMenuItem("Open data folder", "Open the SLD data folder")
	systray.AddSeparator()
	quit := systray.AddMenuItem("Quit tray", "Close the tray icon")

	refresh()
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				refresh()
			case <-openGUI.ClickedCh:
				openSibling("sld.exe")
			case <-openLogs.ClickedCh:
				openFolder(logFolder())
			case <-openData.ClickedCh:
				openFolder(dataFolder())
			case <-quit.ClickedCh:
				systray.Quit()
				return
			}
		}
	}()
}

func refresh() {
	s, err := status.ReadAny()
	if err != nil {
		statusItem.SetTitle("Status: stopped")
		systray.SetTooltip("SLD service: stopped")
		return
	}
	line := "Status: " + s.State
	if s.Message != "" {
		line += " · " + s.Message
	}
	statusItem.SetTitle(line)
	systray.SetTooltip(fmt.Sprintf("SLD %s · %s", s.State, s.Message))
}

func openSibling(name string) {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	_ = exec.Command(filepath.Join(filepath.Dir(exe), name)).Start()
}

func openFolder(path string) {
	_ = os.MkdirAll(path, 0o755)
	_ = exec.Command("explorer", path).Start()
}

func dataFolder() string {
	if dir, err := os.UserConfigDir(); err == nil {
		return filepath.Join(dir, "SLD")
	}
	return "."
}

func logFolder() string {
	if dir := os.Getenv("PROGRAMDATA"); dir != "" {
		return filepath.Join(dir, "SLD", "logs")
	}
	return filepath.Join(dataFolder(), "logs")
}
