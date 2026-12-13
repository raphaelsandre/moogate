package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"

	"nmyk.io/cowsay"
)

func ensureSSH() error {
	_, err := exec.LookPath("ssh")
	if err == nil {
		cowsay.Cowsay("SSH Disponivel!")
		return nil
	}
	if !errors.Is(err, exec.ErrNotFound) {
		return fmt.Errorf("verificar o client ssh: %w", err)
	}
	pkgmgr := map[string][]string{
		"apt":    {"install", "-y", "openssh-client"},
		"pacman": {"-S", "--needed", "--noconfirm", "openssh"},
		"dnf":    {"install", "-y", "openssh-clients"},
	}
	for manager, args := range pkgmgr {
		fmt.Println(manager)
		fmt.Println(args)

		installCmd, err := exec.LookPath(manager)
		if errors.Is(err, exec.ErrNotFound) {
			continue
		}
		if err != nil {
			return fmt.Errorf("verificar openssh: %w", err)
		}
		cmd := exec.Command("sudo", append([]string{installCmd}, args...)...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Stdin = os.Stdin
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("instalar: %w", err)
		}
		return nil
	}
	return errors.New("nenhum gerenciador de pacotes encontrado")
}

func sshConnect(ctx context.Context, session Session) error {
	connCmd := exec.CommandContext(ctx, "ssh",
		"-p",
		fmt.Sprint(sshPort),
		"-i",
		session.SSHKeyPath,
		"-o",
		"IdentitiesOnly=yes",
		"-o",
		"UserKnownHostsFile="+session.KnowHostPath,
		"-o",
		"StrictHostKeyChecking=yes",
		"-o",
		"GlobalKnownHostsFile=none",
		"-o",
		"BatchMode=yes",
		"-o",
		"ConnectTimeout=10",
		fmt.Sprintf("%s@%s", sshUser, sshHost),
	)
	connCmd.Stdout = os.Stdout
	connCmd.Stdin = os.Stdin
	connCmd.Stderr = os.Stderr

	if err := connCmd.Run(); err != nil {
		return fmt.Errorf("ao conectar via ssh: %w", err)
	}
	return nil
}
