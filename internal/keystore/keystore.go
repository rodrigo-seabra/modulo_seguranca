package keystore

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"runtime"
)

// LoadOrCreate carrega ou gera um par Ed25519 persistido em disco.
func LoadOrCreate() (ed25519.PublicKey, ed25519.PrivateKey, error) {
	dir, err := keyDir()
	if err != nil {
		return nil, nil, err
	}
	keyPath := filepath.Join(dir, "ed25519_private.key")

	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, nil, err
	}

	data, err := os.ReadFile(keyPath)
	if err == nil && len(data) == ed25519.PrivateKeySize {
		priv := ed25519.PrivateKey(data)
		pub, ok := priv.Public().(ed25519.PublicKey)
		if !ok {
			return nil, nil, errors.New("chave pública inválida")
		}
		return pub, priv, nil
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, nil, err
	}

	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, nil, err
	}
	if err := os.WriteFile(keyPath, priv, 0o600); err != nil {
		return nil, nil, err
	}
	return pub, priv, nil
}

// EncodePublicBase64 codifica a chave pública em Base64 padrão.
func EncodePublicBase64(pub ed25519.PublicKey) string {
	return base64.StdEncoding.EncodeToString(pub)
}

func keyDir() (string, error) {
	if d := os.Getenv("HOSTBR_KEY_DIR"); d != "" {
		return d, nil
	}
	if runtime.GOOS == "windows" {
		ld := os.Getenv("LOCALAPPDATA")
		if ld == "" {
			return "", errors.New("LOCALAPPDATA não definido")
		}
		return filepath.Join(ld, "HostBR", "seguranca"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share", "hostbr-seguranca"), nil
}
