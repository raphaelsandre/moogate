package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"

	"nmyk.io/cowsay"
)

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
	)
	defer stop()
	var code string
	art := `
	 __    ___   _     _____         __    ____ 
	╱ _╲  ╱ __╲ ╱_╲    ╲_   ╲╱╲   ╱╲╱ _╲  ╱___ ╲
	╲ ╲  ╱ ╱   ╱╱_╲╲    ╱ ╱╲╱╲ ╲ ╱ ╱╲ ╲  ╱╱  ╱ ╱
	_╲ ╲╱ ╱___╱  _  ╲╱╲╱ ╱_   ╲ V ╱ _╲ ╲╱ ╲_╱ ╱ 
	╲__╱╲____╱╲_╱ ╲_╱╲____╱    ╲_╱  ╲__╱╲_____╲ 
                                            
			-----Sandre Cryptograph-----
			Automatic Ingress Validation
			------and Secure Quit-------
			----------------------------`

	cryptog(art, true, true)()

	// checagem de dependencias antes de prosseguir
	err := ensureWireGuard()
	if err != nil {
		fmt.Println("WireGuard não foi encontrado e não pode ser instalado: ", err)
		return
	}
	if err := ensureSSH(); err != nil {
		fmt.Println("Cliente SSH não foi encontrado e não pode ser instalado: ", err)
		return
	}

	fmt.Println("Digite seu codigo de uso unico: ")
	_, err = fmt.Scanln(&code)
	fmt.Print("\x1b[1A\r\x1b[2K")
	cryptog("Checando codigo criptografico", false, false)()
	if err != nil {
		fmt.Println("Entrada invalida ", err)
		return
	}
	url := otaEndpoint + code
	body, err := downloader(url)
	if errors.Is(err, ErrNotFound) {
		fmt.Print("\x1b[H")
		cow, _ := cowsay.Load("eyes")
		cow.Say("Essa chave nao existe e essa tentativa sera reportada")
		//	fmt.Println("Sinto muito :(")
		return
	}
	ota, err := parser(body)
	if err != nil {
		fmt.Println("Erro ao processar o arquivo: ", err)
		return
	}
	session, err := prepareSession(ota)
	if err != nil {
		fmt.Println("Erro ao preparar a sessão: ", err)
		return
	}
	defer func() {
		if err := os.RemoveAll(session.Dir); err != nil {
			fmt.Println("Erro ao remover credenciais: ", err)
		}
	}()
	if err := wireguardUp(session); err != nil {
		fmt.Println("Erro ao iniciar o WireGuard: ", err)
		return
	}
	defer func() {
		if err := wireguardDown(session); err != nil {
			fmt.Println("Erro ao desativar WireGuard:", err)
		}
	}()
	if err := waitForTunnel(); err != nil {
		fmt.Println("Erro ao aguardar o túnel: ", err)
		return
	}
	if err := sshConnect(ctx, session); err != nil {
		fmt.Println("Erro ao conectar via SSH: ", err)
		return
	}
}
