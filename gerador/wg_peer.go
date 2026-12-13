package main

import (
	"fmt"
	"os/exec"
)

func addWGPeer(publicKey string) error {
	cmd := exec.Command(
		"sudo",
		"-n",
		"wg",
		"set",
		wgInterface,
		"peer",
		publicKey,
		"allowed-ips",
		clientIP+"/32",
	)
	if err := cmd.Run(); err != nil {

		return fmt.Errorf("adicionar peer: %w", err)
	}
	return nil
}

func removeWGPeer(publicKey string) error {
	cmd := exec.Command(
		"sudo",
		"-n",
		"wg",
		"set",
		wgInterface,
		"peer",
		publicKey,
		"remove",
	)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("deletar peer: %w", err)
	}
	return nil
}
