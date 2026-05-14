//go:build windows

package main

import (
	"fmt"
	"log"
	"os"

	"hostbr-seguranca/internal/installwin"
)

func handleInstallFlag() bool {
	if len(os.Args) < 2 || os.Args[1] != "--install" {
		return false
	}
	self, err := os.Executable()
	if err != nil {
		log.Fatalf("instalação: %v", err)
	}
	dest, err := installwin.InstallFromFile(self)
	if err != nil {
		log.Fatalf("instalação: %v", err)
	}
	if err := installwin.StartAgent(dest); err != nil {
		log.Printf("aviso: não iniciou o agente agora: %v", err)
	}
	fmt.Println("Instalado em:", dest)
	fmt.Println("Tarefa agendada:", installwin.TaskName)
	return true
}
