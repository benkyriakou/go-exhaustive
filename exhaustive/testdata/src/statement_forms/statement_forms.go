package statement_forms

type Category string

const (
	Foo Category = "foo"
	Bar Category = "bar"
)

func getCategory() Category {
	return Foo
}

func InitStatement() bool {
	// lint:exhaustive
	switch category := getCategory(); category { // want `^switch statement is not exhaustive: missing Bar$`
	case Foo:
		return true
	}

	return false
}

func Labeled(category Category) bool {
Outer:
	// lint:exhaustive
	switch category { // want `^switch statement is not exhaustive: missing Bar$`
	case Foo:
		break Outer
	}

	return false
}

func Nested(category, other Category) bool {
	// lint:exhaustive
	switch category { // want `^switch statement is not exhaustive: missing Bar$`
	case Foo:
		// lint:exhaustive
		switch other { // want `^switch statement is not exhaustive: missing Foo$`
		case Bar:
			return true
		}
	}

	return false
}

func FunctionLiteral() func(Category) bool {
	return func(category Category) bool {
		// lint:exhaustive
		switch category { // want `^switch statement is not exhaustive: missing Bar$`
		case Foo:
			return true
		}

		return false
	}
}
