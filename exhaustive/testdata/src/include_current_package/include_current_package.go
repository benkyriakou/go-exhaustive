package include_current_package

import "helpers"

const Bar helpers.Category = "bar"

var Buzz helpers.Category = "buzz"

const (
	VersionOne helpers.Version = "one"
	VersionTwo helpers.Version = "two"
)

func MissingCurrentPackageValue(category helpers.Category) bool {
	// lint:exhaustive -include-current-package
	switch category { // want `^switch statement is not exhaustive: missing Bar$`
	case helpers.Foo:
		return true
	}

	return false
}

func MissingTypePackageValue(category helpers.Category) bool {
	// lint:exhaustive -include-current-package
	switch category { // want `^switch statement is not exhaustive: missing helpers\.Foo$`
	case Bar:
		return true
	}

	return false
}

func ValuesOnlyInCurrentPackage(version helpers.Version) bool {
	// lint:exhaustive -include-current-package
	switch version { // want `^switch statement is not exhaustive: missing VersionTwo$`
	case VersionOne:
		return true
	}

	return false
}

func BothOptions(category helpers.Category) bool {
	// lint:exhaustive -include-current-package -include-vars
	switch category { // want `^switch statement is not exhaustive: missing Buzz$`
	case helpers.Foo, Bar:
		return true
	}

	return false
}

func WithoutOptionIgnoresCurrentPackage(category helpers.Category) bool {
	// lint:exhaustive
	switch category {
	case helpers.Foo:
		return true
	}

	return false
}

func WithoutOptionCurrentPackageValueIsAdditional(category helpers.Category) bool {
	// lint:exhaustive
	switch category { // want `^switch statement contains additional values: Bar$`
	case helpers.Foo, Bar:
		return true
	}

	return false
}

func WithoutOptionFindsNoValues(version helpers.Version) bool {
	// lint:exhaustive
	switch version { // want `^type helpers\.Version has no values$`
	case VersionOne:
		return true
	}

	return false
}
