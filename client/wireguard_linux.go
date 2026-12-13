package main

import (
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"time"

	"nmyk.io/cowsay"
)

func ensureWireGuard() error {
	_, wgErr := exec.LookPath("wg-quick")
	_, ipErr := exec.LookPath("ip")

	if wgErr == nil && ipErr == nil {
		cowsay.Cowsay("WireGuard disponível!")
		return nil
	}
	if wgErr != nil && !errors.Is(wgErr, exec.ErrNotFound) {
		return fmt.Errorf("verificar o wireguard: %w", wgErr)
	}
	if ipErr != nil && !errors.Is(ipErr, exec.ErrNotFound) {
		return fmt.Errorf("verificar o pacote que disponibiliza comando ip na sua distro: %w", ipErr)
	}
	pkgmgr := map[string][]string{
		"apt":    {"install", "-y", "wireguard-tools", "iproute2"},
		"pacman": {"-S", "--needed", "--noconfirm", "wireguard-tools", "iproute2"},
		"dnf":    {"install", "-y", "wireguard-tools", "iproute"},
	}
	for manager, args := range pkgmgr {
		installCmd, err := exec.LookPath(manager)
		if errors.Is(err, exec.ErrNotFound) {
			continue
		}
		if err != nil {
			return fmt.Errorf("verificar gerenciador: %w", err)
		}
		cmd := exec.Command("sudo", append([]string{installCmd}, args...)...)
		cmd.Stdout = os.Stdout
		cmd.Stdin = os.Stdin
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("instalar: %w", err)
		}
		return nil
	}
	return errors.New("nenhum gerenciador de pacotes encontrado")
}

func wireguardUp(session Session) error {
	wgBin := `wg-quick`
	cmd := exec.Command("sudo", "-n", wgBin,
		"up",
		session.WGPath,
	)
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ao instalar tunnel: %w", err)
	}
	return nil
}

func wireguardDown(session Session) error {
	wgBin := `wg-quick`
	cmd := exec.Command("sudo", "-n", wgBin,
		"down",
		session.WGPath,
	)
	cmd.Stderr = os.Stderr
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
