package builtin

var registry = make(map[string]Builtin)

func Register(b Builtin) {
	registry[b.Name()] = b
}

func Get(name string) (Builtin, bool) {
	b, ok := registry[name]
	return b, ok
}

func Has(name string) bool {
	_, ok := registry[name]
	return ok
}

func Init() {
	Register(&Echo{})
	Register(&Exit{})
	Register(&Type{})
	Register(&Pwd{})
	Register(&Cd{})
	Register(&History{})
	LoadHistoryFromFile()
}
