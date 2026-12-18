package no_values

type Category string

func NoValues(category, other Category) bool {
	// lint:exhaustive
	switch category { // want `^type Category has no values$`
	case other:
		return true
	}

	return false
}
