package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"shh/app/builtin"
)

type Shell struct {
	reader *bufio.Reader
}

func NewShell() *Shell {
	builtin.Init()
	return &Shell{
		reader: bufio.NewReader(os.Stdin),
	}
}

func (s *Shell) Run() {
	for {
		fmt.Fprint(os.Stdout, "$ ")
		input, err := s.reader.ReadString('\n')
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error reading input:", err)
			return
		}

		input = strings.TrimSpace(input)
		if input == "" {
			continue
		}

		parts := strings.Fields(input)
		cmd := parts[0]
		args := parts[1:]

		if b, ok := builtin.Get(cmd); ok {
			if err := b.Execute(args); err != nil {
				fmt.Fprintln(os.Stderr, err)
			}
			continue
		}

		fmt.Println(cmd + ": command not found")
	}
}
