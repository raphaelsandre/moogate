package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func generateSSHKeys() (string, string, error) {

	dir, err := os.MkdirTemp(tempDir, "scaivsq-*")
	if err != nil {
		return "", "", fmt.Errorf("gerar diretorio temporario: %w", err)
	}
	defer os.RemoveAll(dir)

	fp := filepath.Join(dir, "id_ed25519")
	cmd := exec.Command("ssh-keygen", "-t", "ed25519", "-N", "", "-f", fp, "-q")
	err = cmd.Run()
	if err != nil {
		return "", "", fmt.Errorf("gerar par de chaves: %w", err)
	}
	privateKey, err := os.ReadFile(fp)
	if err != nil {
		return "", "", fmt.Errorf("ler chave privada: %w", err)
	}
	publicKey, err := os.ReadFile(fp + ".pub")
	if err != nil {
		return "", "", fmt.Errorf("ler chave publica: %w", err)
	}
	return string(privateKey), string(publicKey), nil
}
