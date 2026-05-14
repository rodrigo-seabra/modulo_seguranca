//go:build !windows

package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "O instalador gráfico HostBR Segurança só está disponível para Windows.")
	os.Exit(1)
}
