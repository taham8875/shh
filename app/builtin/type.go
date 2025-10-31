package builtin

import (
	"fmt"
	"os"
	"path/filepath"
)

type Type struct{}

func (e *Type) Name() string {
	return "type"
}

func (e *Type) Execute(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("type: missing argument")
	}

	for _, arg := range args {
		if Has(arg) {
			fmt.Fprintf(os.Stdout, "%s is a shell builtin\n", arg)
			continue
		}

		// search in PATH
		found := false
		pathEnv := os.Getenv("PATH")

		// split PATH
		pathDirs := filepath.SplitList(pathEnv)

		for _, dir := range pathDirs {
			// skip empty directories
			if dir == "" {
				continue
			}

			fullPath := filepath.Join(dir, arg)

			fileInfo, err := os.Stat(fullPath)
			if err != nil {
				// ignore
				continue
			}

			// check if it's a regular file or directory
			if fileInfo.IsDir() {
				continue
			}

			// check executable permission
			mode := fileInfo.Mode()
			if mode.Perm()&0111 != 0 {
				fmt.Fprintf(os.Stdout, "%s is %s\n", arg, fullPath)
				found = true
				break
			}

		}

		if !found {
			fmt.Fprintf(os.Stdout, "%s: not found\n", arg)
		}

	}

	return nil
}
