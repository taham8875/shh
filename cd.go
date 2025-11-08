package builtin

import (
	"fmt"
	"os"
)

type Cd struct{}

func (e *Cd) Name() string {
	return "cd"
}

func (e *Cd) Execute(args []string) error {
	if len(args) == 0 {
		// go to home directory
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("cd: unable to determine home directory: %v", err)
		}
		return os.Chdir(homeDir)
	}

	dir := args[0]

	if dir == "~" {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("cd: unable to determine home directory: %v", err)
		}
		dir = homeDir
	}

	// Check if the directory exists
	fileInfo, err := os.Stat(dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "cd: %s: No such file or directory\n", dir)
		return nil // Don't return the error, we've already printed it
	}

	if !fileInfo.IsDir() {
		fmt.Fprintf(os.Stderr, "cd: %s: No such file or directory\n", dir)
		return nil
	}

	err = os.Chdir(dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "cd: %s: No such file or directory\n", dir)
		return nil
	}

	return nil
}
