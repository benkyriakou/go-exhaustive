package multiple_files

const (
	Bar Category = "bar"
)

func MissingBar(category Category) bool {
	// lint:exhaustive
	switch category { // want `^switch statement is not exhaustive: missing Bar$`
	case Foo:
		return true
	}

	return false
}

func MissingFoo(category Category) bool {
	// lint:exhaustive
	switch category { // want `^switch statement is not exhaustive: missing Foo$`
	case Bar:
		return true
	}

	return false
}
