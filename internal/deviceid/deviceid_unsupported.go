//go:build !windows && !linux

package deviceid

import "errors"

var errUnsupportedOS = errors.New("sem identificador de SO específico")

func readMachineID() (string, error) {
	return "", errUnsupportedOS
}
