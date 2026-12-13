package main

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

func generateWGKeys() (string, string, error) {
	cmd := exec.Command("wg", "genkey")
	cmdPub := exec.Command("wg", "pubkey")
	privateKey, err := cmd.Output()
	if err != nil {
		return "", "", fmt.Errorf("gerar chave privada: %w", err)
	}
	cmdPub.Stdin = bytes.NewReader(privateKey)
	pubKey, err := cmdPub.Output()
	if err != nil {
		return "", "", fmt.Errorf("gerar chave publica: %w", err)

	}
	return strings.TrimSpace(string(privateKey)), strings.TrimSpace(string(pubKey)), nil
}
