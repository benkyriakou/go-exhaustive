package tag_expressions

type Category string

const (
	Foo Category = "foo"
	Bar Category = "bar"
)

type Product struct {
	category Category
}

func (product Product) Category() Category {
	return product.category
}

func getCategory() Category {
	return Foo
}

func FunctionCall() bool {
	// lint:exhaustive
	switch getCategory() { // want `^switch statement is not exhaustive: missing Bar$`
	case Foo:
		return true
	}

	return false
}

func MethodCall(product Product) bool {
	// lint:exhaustive
	switch product.Category() { // want `^switch statement is not exhaustive: missing Bar$`
	case Foo:
		return true
	}

	return false
}

func Field(product Product) bool {
	// lint:exhaustive
	switch product.category { // want `^switch statement is not exhaustive: missing Bar$`
	case Foo:
		return true
	}

	return false
}

func Conversion(raw string) bool {
	// lint:exhaustive
	switch Category(raw) { // want `^switch statement is not exhaustive: missing Bar$`
	case Foo:
		return true
	}

	return false
}
