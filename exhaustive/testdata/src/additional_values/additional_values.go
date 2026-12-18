package additional_values

type Category string

const (
	Foo Category = "foo"
	Bar Category = "bar"
)

const untyped = "untyped"

type Config struct {
	Bar Category
}

func LocalVariable(category, other Category) bool {
	// lint:exhaustive
	switch category { // want `^switch statement contains additional values: other$`
	case Foo, Bar, other:
		return true
	}

	return false
}

func SeveralLocalVariables(category, other, another Category) bool {
	// lint:exhaustive
	switch category { // want `^switch statement contains additional values: another, other$`
	case Foo, Bar, other, another:
		return true
	}

	return false
}

func UntypedConstant(category Category) bool {
	// lint:exhaustive
	switch category { // want `^switch statement contains additional values: untyped$`
	case Foo, Bar, untyped:
		return true
	}

	return false
}

func StructFieldWithValueName(category Category, config Config) bool {
	// lint:exhaustive
	switch category { // want `^switch statement is not exhaustive: missing Bar$` `^switch statement contains additional values: config\.Bar$`
	case Foo, config.Bar:
		return true
	}

	return false
}

func MissingAndAdditional(category, other Category) bool {
	// lint:exhaustive
	switch category { // want `^switch statement is not exhaustive: missing Bar$` `^switch statement contains additional values: other$`
	case Foo, other:
		return true
	}

	return false
}
