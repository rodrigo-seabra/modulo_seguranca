package netinfo

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net"
	"os"
	"sort"
	"strings"
)

// Info descreve a interface de hardware preferida para identificação local.
type Info struct {
	InterfaceName string `json:"interfaceName"`
	LocalIP       string `json:"localIp"`
	MacHash       string `json:"macHash"`
	// MacNormalized é o endereço MAC em maiúsculas com dois-pontos (ex.: AA:BB:CC:DD:EE:FF), sem broadcast inválido.
	MacNormalized string `json:"-"`
}

// Collect obtém IP local, MAC hasheado e nome da interface conforme heurística.
func Collect() (Info, error) {
	ifaceName := strings.TrimSpace(os.Getenv("HOSTBR_INTERFACE"))
	var chosen *net.Interface
	var err error

	if ifaceName != "" {
		chosen, err = net.InterfaceByName(ifaceName)
		if err != nil {
			return Info{}, fmt.Errorf("interface %q: %w", ifaceName, err)
		}
	} else {
		chosen, err = chooseInterface()
		if err != nil {
			return Info{}, err
		}
	}

	hw := chosen.HardwareAddr
	if len(hw) == 0 {
		return Info{}, fmt.Errorf("interface %s sem endereço MAC", chosen.Name)
	}

	norm := normalizeMAC(hw)
	sum := sha256.Sum256([]byte(norm))
	macHash := hex.EncodeToString(sum[:])

	localIP, err := localIPv4Preferred(chosen)
	if err != nil {
		localIP = ""
	}

	return Info{
		InterfaceName: chosen.Name,
		LocalIP:       localIP,
		MacHash:       macHash,
		MacNormalized: norm,
	}, nil
}

func chooseInterface() (*net.Interface, error) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}

	type candidate struct {
		iface *net.Interface
		score int
		name  string
	}

	var list []candidate
	for i := range ifaces {
		ifc := &ifaces[i]
		if ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		if len(ifc.HardwareAddr) == 0 {
			continue
		}
		score := 0
		if ifc.Flags&net.FlagUp != 0 {
			score += 10
		}
		if ifc.Flags&net.FlagBroadcast != 0 {
			score += 5
		}
		if ifc.Flags&net.FlagMulticast != 0 {
			score += 2
		}
		list = append(list, candidate{iface: ifc, score: score, name: ifc.Name})
	}

	if len(list) == 0 {
		return nil, fmt.Errorf("nenhuma interface de rede com MAC encontrada")
	}

	sort.SliceStable(list, func(i, j int) bool {
		if list[i].score != list[j].score {
			return list[i].score > list[j].score
		}
		return list[i].name < list[j].name
	})

	return list[0].iface, nil
}

func normalizeMAC(hw net.HardwareAddr) string {
	parts := make([]string, len(hw))
	for i, b := range hw {
		parts[i] = fmt.Sprintf("%02X", b)
	}
	return strings.Join(parts, ":")
}

func localIPv4Preferred(chosen *net.Interface) (string, error) {
	if conn, err := net.Dial("udp4", "8.8.8.8:80"); err == nil {
		defer conn.Close()
		if ua, ok := conn.LocalAddr().(*net.UDPAddr); ok && ua != nil && ua.IP != nil {
			ip := ua.IP.To4()
			if ip != nil && !ip.IsLoopback() {
				return ip.String(), nil
			}
		}
	}

	addrs, err := chosen.Addrs()
	if err != nil {
		return "", err
	}
	for _, a := range addrs {
		var ip net.IP
		switch v := a.(type) {
		case *net.IPNet:
			ip = v.IP
		case *net.IPAddr:
			ip = v.IP
		default:
			continue
		}
		ip = ip.To4()
		if ip == nil || ip.IsLoopback() {
			continue
		}
		return ip.String(), nil
	}

	return "", fmt.Errorf("sem IPv4 na interface %s", chosen.Name)
}
