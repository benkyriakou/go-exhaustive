package name_collision

import "helpers"

const Foo helpers.Category = "local-foo"

func MissingLocalFoo(category helpers.Category) bool {
	// lint:exhaustive -include-current-package
	switch category { // want `^switch statement is not exhaustive: missing Foo$`
	case helpers.Foo:
		return true
	}

	return false
}

func MissingHelpersFoo(category helpers.Category) bool {
	// lint:exhaustive -include-current-package
	switch category { // want `^switch statement is not exhaustive: missing helpers\.Foo$`
	case Foo:
		return true
	}

	return false
}
