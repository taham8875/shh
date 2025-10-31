package builtin

type Builtin interface {
	Execute(args []string) error
	Name() string
}
