package generic_types

import "helpers"

type Local[T any] string

const (
	LocalOne   Local[int]    = "one"
	LocalTwo   Local[int]    = "two"
	LocalOther Local[string] = "other"
)

func SamePackage(value Local[int]) bool {
	// lint:exhaustive
	switch value { // want `^switch statement is not exhaustive: missing LocalTwo$`
	case LocalOne:
		return true
	}

	return false
}

func OtherPackage(value helpers.Tagged[int]) bool {
	// lint:exhaustive
	switch value { // want `^switch statement is not exhaustive: missing helpers\.TaggedTwo$`
	case helpers.TaggedOne:
		return true
	}

	return false
}

func OtherTypeArgument(value helpers.Tagged[string]) bool {
	// lint:exhaustive
	switch value {
	case helpers.TaggedOther:
		return true
	}

	return false
}

func TypeParameter[T ~string](value T) bool {
	// lint:exhaustive
	switch value { // want `^switch statements on type parameters cannot be exhaustive$`
	case "one":
		return true
	}

	return false
}
