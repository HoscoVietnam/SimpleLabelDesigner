//go:build !windows

package print

import "fmt"

func spoolPrint(queue string, payload []byte) error {
	return fmt.Errorf("Windows spooler is not available on this platform")
}

func spoolCheck(queue string) error {
	return fmt.Errorf("Windows spooler is not available on this platform")
}
