package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Fprint(os.Stdout, "$ ")
		// Wait for user input
		input, err := reader.ReadString('\n')

		input = strings.TrimSpace(input)

		if input == "" {
			continue
		}

		parts := strings.Fields(input)

		cmd := parts[0]
		args := parts[1:]

		if cmd == "exit" {
			handleExit(args)
		}

		if err != nil {
			fmt.Fprintln(os.Stderr, "Error reading input:", err)
			return
		}

		fmt.Println(cmd + ": command not found")
	}
}

func handleExit(args []string) {
	var code int = 0
	if len(args) > 0 {
		var err error
		code, err = strconv.Atoi(args[0])
		if err != nil {
			fmt.Fprintln(os.Stderr, "exit: numeric argument required")
			code = 1
		}
	}

	os.Exit(code)
}
