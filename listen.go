package main

import (
	"os"
	"strings"
)

func listenAddress() string {
	if a := strings.TrimSpace(os.Getenv("HOSTBR_LISTEN")); a != "" {
		return a
	}
	return "127.0.0.1:38291"
}
