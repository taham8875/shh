package builtin

import (
	"fmt"
	"os"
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
		ok := Has(arg)
		if ok {
			fmt.Fprintf(os.Stdout, "%s is a shell builtin\n", arg)
		} else {
			fmt.Fprintf(os.Stdout, "%s: not found\n", arg)
		}
	}

	return nil
}
