//go:build !windows

// Command sld-tray is Windows-only.
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "sld-tray is supported on Windows only")
	os.Exit(2)
}
