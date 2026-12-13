package main

import (
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func ensureWireGuard() error {
	_, err := os.Stat(wgBin)
	if errors.Is(err, os.ErrNotExist) {
		install := exec.Command("winget",
			"install",
			"--id",
			"WireGuard.WireGuard",
			"-e",
			"-h",
			"--accept-package-agreements",
			"--accept-source-agreements",
		)
		install.Stdout = os.Stdout
		install.Stderr = os.Stderr
		if err := install.Run(); err != nil {
			return fmt.Errorf("ao instalar: %w", err)
		}
	} else if err != nil {
		return fmt.Errorf("instalação do WireGuard: %w", err)
	}

	return nil
}
func wireguardUp(session Session) error {
	cmd := exec.Command(wgBin,
		"/installtunnelservice",
		session.WGPath,
	)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ao instalar tunnel: %w", err)
	}
	return nil
}

func wireguardDown(session Session) error {
	filename := filepath.Base(session.WGPath)
	tunnelName := strings.TrimSuffix(filename, filepath.Ext(filename))
	cmd := exec.Command(wgBin,
		"/uninstalltunnelservice",
		tunnelName,
	)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ao desistalar tunnel: %w", err)
	}
	return nil
}

func waitForTunnel() error {
	retryInterval := 1 * time.Second
	retryTimeout := 2 * time.Second
	for range 15 {
		conn, err := net.DialTimeout("tcp", fmt.Sprintf("%s:%d", sshHost, sshPort), retryTimeout)
		if err != nil {
			time.Sleep(retryInterval)
			continue
		}
		return conn.Close()
	}
	return errors.New("timeout waiting for tunnel")
}
