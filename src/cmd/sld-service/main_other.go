//go:build !windows

// Command sld-service is only a Windows service wrapper. On Linux, run
// `sld --headless` from systemd instead.
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "sld-service is a Windows service wrapper; run `sld --headless` on Linux")
	os.Exit(2)
}
