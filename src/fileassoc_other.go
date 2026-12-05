//go:build !windows && !linux

package main

func registerFileAssociation() error {
	return nil
}
