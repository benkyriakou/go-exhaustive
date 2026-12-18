package mixed_options

import "helpers"

const Bar helpers.Category = "bar"

var Buzz helpers.Category = "buzz"

// Two annotated switches over the same type with different options must be
// checked independently, so an option on one switch never affects the other.
// helpers.Category has Foo in the type's package, plus Bar (a const) and Buzz
// (a var) declared in this package.

func BareComplete(category helpers.Category) bool {
	// Only Foo counts without options, so this is exhaustive.
	// lint:exhaustive
	switch category {
	case helpers.Foo:
		return true
	}

	return false
}

func BareCurrentPackageConstIsAdditional(category helpers.Category) bool {
	// Bar is declared in this package, so without -include-current-package it
	// is an additional value.
	// lint:exhaustive
	switch category { // want `^switch statement contains additional values: Bar$`
	case helpers.Foo, Bar:
		return true
	}

	return false
}

func IncludeCurrentPackageComplete(category helpers.Category) bool {
	// With -include-current-package the identical case list is exhaustive, so
	// the option is applied to this switch only.
	// lint:exhaustive -include-current-package
	switch category {
	case helpers.Foo, Bar:
		return true
	}

	return false
}

func IncludeCurrentPackageVarIsAdditional(category helpers.Category) bool {
	// Buzz is a var, so it is still an additional value without -include-vars.
	// lint:exhaustive -include-current-package
	switch category { // want `^switch statement contains additional values: Buzz$`
	case helpers.Foo, Bar, Buzz:
		return true
	}

	return false
}

func BothOptionsComplete(category helpers.Category) bool {
	// With both options the identical case list is exhaustive, so -include-vars
	// is applied to this switch only.
	// lint:exhaustive -include-current-package -include-vars
	switch category {
	case helpers.Foo, Bar, Buzz:
		return true
	}

	return false
}
