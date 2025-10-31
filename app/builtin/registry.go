package builtin

var registry = make(map[string]Builtin)

func Register(b Builtin) {
	registry[b.Name()] = b
}

func Get(name string) (Builtin, bool) {
	b, ok := registry[name]
	return b, ok
}

func Init() {
	Register(&Echo{})
	Register(&Exit{})
}
