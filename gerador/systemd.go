package main

import (
	"fmt"
	"os/exec"
)

func scheduleOTACleanup(fp string) error {
	cmd := exec.Command(
		"sudo",
		"-n",
		"systemd-run",
		"--quiet",
		"--collect",
		"--on-active="+otaLifetime.String(),
		"--timer-property=AccuracySec=1s",
		"/usr/bin/rm",
		"-f",
		"--",
		fp,
	)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("agendar a remoção do OTA: %w", err)
	}
	return nil
}

func startWatchdog() error {
	cmd := exec.Command(
		"sudo",
		"-n",
		"systemctl",
		"restart",
		watchdogTimer,
	)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("iniciar o Watchdog: %w", err)
	}
	return nil
}

func muuKiller() error {
	return nil
}
