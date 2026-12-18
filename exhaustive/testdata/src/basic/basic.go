package basic

type Category string

const (
	Foo, buzz Category = "foo", "buzz"
	Bar       Category = "bar"
)

func Complete(category Category) bool {
	// lint:exhaustive
	switch category {
	case Foo:
		return true
	case buzz, Bar:
		return false
	}

	return false
}

func MissingOne(category Category) bool {
	// lint:exhaustive
	switch category { // want `^switch statement is not exhaustive: missing Bar$`
	case Foo, buzz:
		return true
	}

	return false
}

func MissingSeveral(category Category) bool {
	// lint:exhaustive
	switch category { // want `^switch statement is not exhaustive: missing Bar, buzz$`
	case Foo:
		return true
	}

	return false
}

func Empty(category Category) {
	// lint:exhaustive
	switch category { // want `^switch statement has no cases$`
	}
}

func NotAnnotated(category Category) bool {
	switch category {
	case Foo:
		return true
	}

	return false
}
