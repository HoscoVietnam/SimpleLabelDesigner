//go:build windows

package main

// File associations are installed and removed by the NSIS installer. The
// portable executable must not overwrite the user's registry on every launch.
func registerFileAssociation() error {
	return nil
}
