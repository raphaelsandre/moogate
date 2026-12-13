package main

import (
	"fmt"
	"github.com/Gaurav-Gosain/tuiffects"
	"golang.org/x/term"
	"os"
	"time"
)

func cryptog(data string, clear, center bool) func() {
	width, height, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		width = 80
		height = 24
	}
	config := tuiffects.TerminalConfig{
		Width:  width,
		Height: height,
	}

	if center {
		config.AnchorText = tuiffects.AnchorC
	} else {
		config.AnchorText = tuiffects.AnchorS
		config.Height = 1
	}
	terminal := tuiffects.NewTerminalFromText(data, config)
	engine := tuiffects.NewEngine(terminal, tuiffects.NewRng(3))
	effect := tuiffects.NewDecrypt(tuiffects.DefaultDecryptConfig())
	return func() {
		if err := effect.Build(engine); err != nil {
			fmt.Print(data)
			return
		}
		if clear {
			fmt.Print("\x1b[2J\x1b[H")
		}
		for effect.Advance(engine) {
			if center {
				fmt.Print("\x1b[H")
			} else {
				fmt.Printf("\x1b[%d;1H", height-2)
			}
			fmt.Print(engine.Frame())
			time.Sleep(16 * time.Millisecond)
		}
	}
}
