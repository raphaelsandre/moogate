package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func parser(body []byte) (OTA, error) {
	var ota OTA
	if err := json.Unmarshal(body, &ota); err != nil {
		return OTA{}, fmt.Errorf("erro ao gerar OTA: %w", err)
	}
	if ota.WireGuard == "" || ota.SSH == "" {
		return OTA{}, errors.New("OTA incompleto")
	}
	return ota, nil
}

func prepareSession(ota OTA) (Session, error) {
	fd, err := os.MkdirTemp("", "scaivsq-*")
	if err != nil {
		return Session{}, err
	}
	sshKeyPath := filepath.Join(fd, "id_xpendable_key")
	knownHostsPath := filepath.Join(fd, "known_hosts")
	wgProfilePath := filepath.Join(fd, "wg0.conf")
	if err := os.WriteFile(wgProfilePath, []byte(ota.WireGuard), 0600); err != nil {
		return Session{}, errors.Join(
			fmt.Errorf("erro ao criar o perfil Wireguard: %w", err),
			os.RemoveAll(fd),
		)
	}
	if err := os.WriteFile(sshKeyPath, []byte(ota.SSH), 0600); err != nil {
		return Session{}, errors.Join(
			fmt.Errorf("salvar chave SSH: %w", err),
			os.RemoveAll(fd),
		)
	}
	if err := os.WriteFile(
		knownHostsPath,
		[]byte(sshHostKey),
		0600,
	); err != nil {
		return Session{}, errors.Join(
			fmt.Errorf("salvar known_hosts: %w", err),
			os.RemoveAll(fd),
		)
	}
	return Session{
		SSHKeyPath:   sshKeyPath,
		Dir:          fd,
		WGPath:       wgProfilePath,
		KnowHostPath: knownHostsPath,
	}, nil
}
