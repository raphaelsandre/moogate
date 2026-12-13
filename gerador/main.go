package main

import (
	"crypto/rand"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	quiet := flag.Bool("quiet", false, "Disable countdown display")
	flag.Parse()
	code := rand.Text()[:otaCodeLength]
	formated := fmt.Sprintf("%s-%s-%s",
		code[:4],
		code[4:8],
		code[8:12],
	)
	var credentials Credentials
	credentials.WireGuard.Address = clientIP
	wgPrivate, wgPublic, err := generateWGKeys()
	checkErr(err)
	sshPrivate, sshPublic, err := generateSSHKeys()
	checkErr(err)
	wgProfile := generateWGProfile(wgPrivate)

	credentials.WireGuard.PrivateKey = wgPrivate
	credentials.WireGuard.PublicKey = wgPublic
	credentials.SSH.PrivateKey = sshPrivate
	credentials.SSH.PublicKey = sshPublic
	credentials.WireGuard.Profile = wgProfile

	ota := OTA{
		WireGuard: credentials.WireGuard.Profile,
		SSH:       credentials.SSH.PrivateKey,
	}
	data, err := json.Marshal(ota)
	checkErr(err)

	if err := addWGPeer(credentials.WireGuard.PublicKey); err != nil {
		fmt.Println(err)
		return
	}
	if err := authorizeSSH(sshPublic); err != nil {
		fmt.Println(err)
		if err := revokeSSH(); err != nil {
			fmt.Println("Erro critico\nA o acesso não pode ser revogado devido ao erro: ", err)
		}
		if err := removeWGPeer(credentials.WireGuard.PublicKey); err != nil {
			fmt.Println("Erro critico\nA o peer não foi removido devido ao erro: ", err)
		}
		return
	}
	if err := startWatchdog(); err != nil {
		fmt.Println(err)
		return
	}

	fp := filepath.Join(otaDir, formated)
	err = os.WriteFile(fp, data, 0o600)
	if err != nil {

		fmt.Println("Erro ao gravar o arquivo no servidor", err)
		if err := revokeSSH(); err != nil {
			fmt.Println("Erro critico\nA o acesso não pode ser revogado devido ao erro: ", err)
		}
		if err := removeWGPeer(credentials.WireGuard.PublicKey); err != nil {
			fmt.Println("Erro critico\nA o peer não foi removido devido ao erro: ", err)
		}
		return
	}
	if err := scheduleOTACleanup(fp); err != nil {
		err = revokeSSH()
		checkErr(err)
		err = removeWGPeer(credentials.WireGuard.PublicKey)
		checkErr(err)
	}
	if *quiet {
		fmt.Println(formated)
		return
	}
	bomb(fp, formated)
}

func checkErr(err error) {
	if err != nil {
		fmt.Println(err)
		return
	}
}
