// Command hwatu is Hwatu in the terminal: play Matgo against the greedy bot
// and look up cards, with the same commands the website's terminal runs.
//
//	go run ./cmd/hwatu                  a session: type help, then new
//	go run ./cmd/hwatu card 08-bright   one command, then exit
//
// The commands live in package shell; this file only reads lines and prints.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/devrei/hwatu-ai/engine/shell"
)

func main() {
	s := shell.New()
	if len(os.Args) > 1 {
		r := s.Run(strings.Join(os.Args[1:], " "))
		if r.Error {
			fmt.Fprintln(os.Stderr, "hwatu:", r.Text)
			os.Exit(1)
		}
		fmt.Println(r.Text)
		return
	}

	// Only show a prompt to a person; piped input gets just the answers.
	info, _ := os.Stdin.Stat()
	person := info != nil && info.Mode()&os.ModeCharDevice != 0
	prompt := func() {
		if person {
			fmt.Print("hwatu> ")
		}
	}
	if person {
		fmt.Println("Hwatu: type new to deal a game, help for every command, quit to leave.")
	}
	in := bufio.NewScanner(os.Stdin)
	for prompt(); in.Scan(); prompt() {
		r := s.Run(in.Text())
		if r.Text != "" {
			fmt.Println(r.Text)
		}
		if r.Quit {
			return
		}
		if person && r.Text != "" {
			fmt.Println()
		}
	}
}
