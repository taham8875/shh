package builtin

import (
	"fmt"
	"os"
	"strconv"
)

type Exit struct{}

func (e *Exit) Name() string {
	return "exit"
}

func (e *Exit) Execute(args []string) error {
	code := 0
	if len(args) > 0 {
		var err error
		code, err = strconv.Atoi(args[0])
		if err != nil {
			fmt.Fprintln(os.Stderr, "exit: numeric argument required")
			code = 1
		}
	}
	os.Exit(code)
	return nil
}
