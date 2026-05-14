//go:build linux

package deviceid

import (
	"os"
	"strings"
)

func readMachineID() (string, error) {
	b, err := os.ReadFile("/etc/machine-id")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(b)), nil
}
