package include_vars

type Category string

var Foo Category = "foo"

const Bar Category = "bar"

func MissingConst(category Category) bool {
	// lint:exhaustive -include-vars
	switch category { // want `^switch statement is not exhaustive: missing Bar$`
	case Foo:
		return true
	}

	return false
}

func MissingVar(category Category) bool {
	// lint:exhaustive -include-vars
	switch category { // want `^switch statement is not exhaustive: missing Foo$`
	case Bar:
		return true
	}

	return false
}

func DoubleDash(category Category) bool {
	// lint:exhaustive --include-vars
	switch category { // want `^switch statement is not exhaustive: missing Foo$`
	case Bar:
		return true
	}

	return false
}

func ExplicitFalse(category Category) bool {
	// lint:exhaustive -include-vars=false
	switch category { // want `^switch statement contains additional values: Foo$`
	case Foo, Bar:
		return true
	}

	return false
}

func UnknownOptionKeepsKnownOptions(category Category) bool {
	// want +1 `^unknown lint:exhaustive option: -bogus$`
	// lint:exhaustive -bogus -include-vars
	switch category { // want `^switch statement is not exhaustive: missing Foo$`
	case Bar:
		return true
	}

	return false
}

func WithoutOptionIgnoresVar(category Category) bool {
	// lint:exhaustive
	switch category {
	case Bar:
		return true
	}

	return false
}

func WithoutOptionVarIsAdditional(category Category) bool {
	// lint:exhaustive
	switch category { // want `^switch statement contains additional values: Foo$`
	case Foo, Bar:
		return true
	}

	return false
}
