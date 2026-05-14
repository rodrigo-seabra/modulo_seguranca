package deviceid

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"strings"

	"hostbr-seguranca/internal/netinfo"
)

// Resolve retorna um identificador estável do equipamento.
func Resolve() (string, error) {
	id, err := readMachineID()
	if err == nil {
		id = strings.TrimSpace(id)
		if id != "" {
			return id, nil
		}
	}

	return fallbackID()
}

func fallbackID() (string, error) {
	hostname, _ := os.Hostname()
	info, err := netinfo.Collect()
	if err != nil {
		sum := sha256.Sum256([]byte(strings.TrimSpace(hostname)))
		return hex.EncodeToString(sum[:]), nil
	}
	seed := strings.TrimSpace(hostname) + "|" + info.MacNormalized
	sum := sha256.Sum256([]byte(seed))
	return hex.EncodeToString(sum[:]), nil
}
