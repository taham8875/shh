package builtin

import (
	"fmt"
	"os"
)

type Pwd struct{}

func (e *Pwd) Name() string {
	return "pwd"
}

func (e *Pwd) Execute(args []string) error {
	wd, err := os.Getwd()
	if err != nil {
		return err
	}

	fmt.Fprintln(os.Stdout, wd)
	return nil
}
