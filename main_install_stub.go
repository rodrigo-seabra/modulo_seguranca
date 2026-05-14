//go:build !windows

package main

import (
	"log"
	"os"
)

func handleInstallFlag() bool {
	if len(os.Args) >= 2 && os.Args[1] == "--install" {
		log.Fatal("a flag --install só é suportada no Windows")
	}
	return false
}
