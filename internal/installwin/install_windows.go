//go:build windows

package installwin

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

const TaskName = "HostBR-Seguranca-Agent"

const ExeName = "hostbr-seguranca.exe"

func hideWindow() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{HideWindow: true}
}

func installDir() (string, error) {
	la := os.Getenv("LOCALAPPDATA")
	if la == "" {
		return "", errors.New("variável de ambiente LOCALAPPDATA não definida")
	}
	return filepath.Join(la, "HostBR", "seguranca"), nil
}

// InstallFromFile copia o agente de sourcePath para a pasta de instalação e registra a tarefa no logon.
func InstallFromFile(sourcePath string) (destExe string, err error) {
	dir, err := installDir()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	dest := filepath.Join(dir, ExeName)
	in, err := os.ReadFile(sourcePath)
	if err != nil {
		return "", fmt.Errorf("ler agente: %w", err)
	}
	if err := os.WriteFile(dest, in, 0o600); err != nil {
		return "", fmt.Errorf("gravar agente: %w", err)
	}
	if err := createOnLogonTask(dest); err != nil {
		return "", err
	}
	return dest, nil
}

func createOnLogonTask(destExe string) error {
	tr := `"` + destExe + `"`
	c := exec.Command("schtasks", "/Create", "/TN", TaskName, "/TR", tr, "/SC", "ONLOGON", "/RL", "LIMITED", "/F")
	c.SysProcAttr = hideWindow()
	out, err := c.CombinedOutput()
	if err != nil {
		return fmt.Errorf("schtasks: %w: %s", err, string(out))
	}
	return nil
}

// StartAgent inicia o agente já instalado (janela oculta).
func StartAgent(destExe string) error {
	c := exec.Command(destExe)
	c.SysProcAttr = hideWindow()
	if err := c.Start(); err != nil {
		return fmt.Errorf("iniciar agente: %w", err)
	}
	return nil
}
