package unexported_values

import (
	"helpers"
	"unexported_values/unexported"
)

// Only helpers.Foo is visible from this package. helpers.hidden is unexported,
// so the switch is checked against the visible values alone.
func SwitchOnRemoteType(category helpers.Category) bool {
	// lint:exhaustive
	switch category {
	case helpers.Foo:
		return true
	}

	return false
}

// The type's values are all unexported in its package, so none are visible
// here and the type appears to have no values.
func SwitchOnTypeWithOnlyUnexportedValues(category, other unexported.Category) bool {
	// lint:exhaustive
	switch category { // want `^type unexported_values/unexported\.Category has no values$`
	case other:
		return true
	}

	return false
}
