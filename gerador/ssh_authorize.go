package main

import (
	"fmt"
	"os"
)

func authorizeSSH(publicKey string) error {
	entry := fmt.Sprintf(`from="%s" %s`, clientIP, publicKey)
	if err := os.WriteFile(sshAuthPath, []byte(entry), 0600); err != nil {
		return fmt.Errorf("salvar autorização de acesso: %w", err)
	}
	return nil
}

func revokeSSH() error {
	if err := os.Truncate(sshAuthPath, 0); err != nil {
		return fmt.Errorf("revogar autorização de acesso: %w", err)
	}
	return nil
}
