//go:build windows

// Command sld-service runs the SLD headless worker as a Windows service.
package main

import (
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"github.com/withcoresystem/sld/internal/status"
	"golang.org/x/sys/windows/svc"
)

const serviceName = "SLDService"

type handler struct{}

func (h *handler) Execute(_ []string, requests <-chan svc.ChangeRequest, changes chan<- svc.Status) (bool, uint32) {
	changes <- svc.Status{State: svc.StartPending}
	dataDir := filepath.Join(os.Getenv("PROGRAMDATA"), "SLD")
	statusPath := filepath.Join(dataDir, "status.json")
	_ = os.Setenv("SLD_STATUS_PATH", statusPath)
	exe, err := sibling("sld.exe")
	if err != nil {
		log.Printf("find sld.exe: %v", err)
		return false, 1
	}
	cmd := exec.Command(exe, "--headless")
	cmd.Env = append(os.Environ(),
		"SLD_SERVICE=1",
		"SLD_DATA_DIR="+dataDir,
		"SLD_STATUS_PATH="+filepath.Join(dataDir, "status.json"),
	)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	if err := cmd.Start(); err != nil {
		log.Printf("start sld.exe: %v", err)
		return false, 1
	}
	changes <- svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}
	_ = status.Write(status.Status{State: "running", Message: "Service wrapper started", PID: os.Getpid()})

	for req := range requests {
		switch req.Cmd {
		case svc.Stop, svc.Shutdown:
			changes <- svc.Status{State: svc.StopPending}
			_ = cmd.Process.Signal(os.Interrupt)
			done := make(chan error, 1)
			go func() { done <- cmd.Wait() }()
			select {
			case <-done:
			case <-time.After(10 * time.Second):
				_ = cmd.Process.Kill()
				<-done
			}
			_ = status.Write(status.Status{State: "stopped", Message: "Service stopped", PID: os.Getpid()})
			changes <- svc.Status{State: svc.Stopped}
			return false, 0
		}
	}
	return false, 0
}

func sibling(name string) (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(exe), name), nil
}

func main() {
	if err := svc.Run(serviceName, &handler{}); err != nil {
		log.Fatal(err)
	}
}
