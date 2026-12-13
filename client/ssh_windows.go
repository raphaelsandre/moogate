package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
)

func ensureSSH() error {
	_, err := exec.LookPath("ssh.exe")
	if errors.Is(err, exec.ErrNotFound) {
		cmd := exec.Command(
			"powershell.exe",
			"-NoProfile",
			"-NonInteractive",
			"-Command",
			"Add-WindowsCapability -Online -Name OpenSSH.Client~~~~0.0.1.0 -ErrorAction Stop",
		)
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("erro na instalação do client ssh: %w", err)
		}
	}
	_, err = exec.LookPath("ssh.exe")
	if err != nil {
		return fmt.Errorf("ssh não identificado: %w", err)
	}
	return nil
}

func sshConnect(ctx context.Context, session Session) error {
	connCmd := exec.CommandContext(ctx, "ssh.exe",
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

func cleanup(session Session) error {
	wgErr := wireguardDown(session)
	dirErr := os.RemoveAll(session.Dir)
	return errors.Join(wgErr, dirErr)
}
