package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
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

func (s *Shell) FindExecutable(name string) (string, error) {
	pathEnv := os.Getenv("PATH")
	pathDirs := strings.Split(pathEnv, string(os.PathListSeparator))

	for _, dir := range pathDirs {
		if dir == "" {
			continue
		}

		fullPath := filepath.Join(dir, name)

		fileInfo, err := os.Stat(fullPath)
		if err != nil {
			continue
		}

		// skip if it's a directory
		if fileInfo.IsDir() {
			continue
		}

		// check execute permissions

		if fileInfo.Mode().Perm()&0111 != 0 {
			return fullPath, nil
		}
	}

	return "", fmt.Errorf("%s: command not found", name)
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

		// search for executable in PATH
		execPath, err := s.FindExecutable(cmd)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			continue
		}

		execCmd := exec.Command(execPath, args...)
		// we exec the full path, but the test runners expect just the command name in Args[0]
		execCmd.Args = append([]string{cmd}, args...)
		execCmd.Stdin = os.Stdin
		execCmd.Stdout = os.Stdout
		execCmd.Stderr = os.Stderr

		// ignore the error as it is the program errors not our shell error
		_ = execCmd.Run()
	}
}
