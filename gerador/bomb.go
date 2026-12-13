package main

import (
	"fmt"
	"os"
	"time"

	"nmyk.io/cowsay"
)

func bomb(fp, code string) error {
	deadline := time.Now().Add(otaLifetime)
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	timer := time.NewTimer(otaLifetime)
	defer timer.Stop()
	for {
		select {
		case <-ticker.C:
			fmt.Print("\x1b[2J\x1b[H")
			fmt.Print("\n\n\n")
			fmt.Printf("O codigo é %s\n", code)
			remaining := time.Until(deadline).Seconds()
			tosay := fmt.Sprintf("Você tem %.0f segundos", remaining)
			cowsay.Cowsay(tosay)

		case <-timer.C:
			err := os.Remove(fp)
			if err != nil {
				fmt.Println("Erro ao apagar o arquivo")
				return err
			}
			fmt.Print("\x1b[2J\x1b[H")
			cowsay.Cowsay("Arquivo removido")
			return nil
		}
	}
}
