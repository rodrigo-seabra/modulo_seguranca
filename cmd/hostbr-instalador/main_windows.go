//go:build windows

package main

import (
	"os"
	"path/filepath"
	"syscall"
	"unsafe"

	"hostbr-seguranca/internal/installwin"
)

const mbIconInformation = 0x40
const mbOk = 0

func main() {
	self, err := os.Executable()
	if err != nil {
		messageBox("HostBR Segurança", "Não foi possível localizar este programa.")
		os.Exit(1)
	}
	dir := filepath.Dir(self)
	agentPath := filepath.Join(dir, installwin.ExeName)
	if _, err := os.Stat(agentPath); err != nil {
		messageBox(
			"HostBR Segurança",
			"Não encontrei "+installwin.ExeName+" na mesma pasta deste instalador.\n\nBaixe o pacote completo (ZIP) com os dois arquivos e tente de novo.",
		)
		os.Exit(1)
	}

	dest, err := installwin.InstallFromFile(agentPath)
	if err != nil {
		messageBox("HostBR Segurança", "Falha na instalação:\n\n"+err.Error())
		os.Exit(1)
	}

	if err := installwin.StartAgent(dest); err != nil {
		messageBox("HostBR Segurança", "Instalado, mas não consegui iniciar o agente agora:\n\n"+err.Error()+"\n\nEle deve subir no próximo login do Windows.")
		os.Exit(0)
	}

	messageBox(
		"HostBR Segurança",
		"Instalação concluída.\n\nO agente foi copiado para sua pasta de aplicativos e configurado para abrir ao iniciar sessão.\n\nO serviço local já foi iniciado nesta sessão.",
	)
}

func messageBox(title, text string) {
	user32 := syscall.NewLazyDLL("user32.dll")
	messageBoxW := user32.NewProc("MessageBoxW")
	t, _ := syscall.UTF16PtrFromString(title)
	x, _ := syscall.UTF16PtrFromString(text)
	messageBoxW.Call(0, uintptr(unsafe.Pointer(x)), uintptr(unsafe.Pointer(t)), uintptr(mbOk|mbIconInformation))
}
