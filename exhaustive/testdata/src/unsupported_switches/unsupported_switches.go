package unsupported_switches

type Category string

const (
	Foo Category = "foo"
	Bar Category = "bar"
)

func Bare() bool {
	// lint:exhaustive
	switch { // want `^bare switch statements cannot be exhaustive$`
	case true:
		return true
	}

	return false
}

func TypeSwitch(value any) bool {
	// lint:exhaustive
	switch value.(type) { // want `^type switch statements cannot be exhaustive$`
	case string:
		return true
	}

	return false
}

func TypeSwitchWithAssignment(value any) bool {
	// lint:exhaustive
	switch typed := value.(type) { // want `^type switch statements cannot be exhaustive$`
	case string:
		return typed != ""
	}

	return false
}

func DefaultCase(category Category) bool {
	// lint:exhaustive
	switch category { // want `^switch statements with default cases cannot be exhaustive$`
	case Foo, Bar:
		return true
	default:
		return false
	}
}

func FunctionValue(getter func() Category) bool {
	// lint:exhaustive
	switch getter { // want `^switch statements on function values cannot be exhaustive$`
	case nil:
		return false
	}

	return true
}

type Getter func() Category

func NamedFunctionValue(getter Getter) bool {
	// lint:exhaustive
	switch getter { // want `^switch statements on function values cannot be exhaustive$`
	case nil:
		return false
	}

	return true
}

func FunctionValueWithoutResults(callback func()) bool {
	// lint:exhaustive
	switch callback { // want `^switch statements on function values cannot be exhaustive$`
	case nil:
		return false
	}

	return true
}

func LiteralCase(category Category) bool {
	// lint:exhaustive
	switch category { // want `^found case which isn.t an identifier or qualified identifier$`
	case Foo, Bar, "":
		return true
	}

	return false
}

func ConversionCase(category Category) bool {
	// lint:exhaustive
	switch category { // want `^found case which isn.t an identifier or qualified identifier$`
	case Foo, Bar, Category("baz"):
		return true
	}

	return false
}
