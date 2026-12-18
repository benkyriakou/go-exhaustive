package type_definitions

type Base string

type Category Base

type Alias = Category

const (
	Foo Alias    = "foo"
	Bar Category = "bar"
	Baz Base     = "baz"
)

func DefinedFromNamedType(category Category) bool {
	// lint:exhaustive
	switch category { // want `^switch statement is not exhaustive: missing Foo$`
	case Bar:
		return true
	}

	return false
}

func AliasTag(category Alias) bool {
	// lint:exhaustive
	switch category { // want `^switch statement is not exhaustive: missing Bar$`
	case Foo:
		return true
	}

	return false
}

func BaseType(base Base) bool {
	// lint:exhaustive
	switch base {
	case Baz:
		return true
	}

	return false
}
