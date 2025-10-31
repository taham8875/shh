package builtin

import (
	"fmt"
	"os"
	"strings"
)

type Echo struct{}

func (e *Echo) Name() string {
	return "echo"
}

func (e *Echo) Execute(args []string) error {
	output := strings.Join(args, " ")
	fmt.Fprintln(os.Stdout, output)
	return nil
}
