package unsupported_types

import "helpers"

type Category string

const Foo Category = "foo"

type Amount float64

const AmountZero Amount = 0

type Score = float64

func getInterface() any {
	return "hello"
}

func getBoolean() bool {
	return true
}

func PlainString(value string) bool {
	// lint:exhaustive
	switch value { // want `^string is not a supported exhaustive type$`
	case "foo":
		return true
	}

	return false
}

func PlainInteger(code int64) bool {
	// lint:exhaustive
	switch code { // want `^int64 is not a supported exhaustive type$`
	case 0, -1:
		return false
	}

	return true
}

func NamedFloat(amount Amount) bool {
	// lint:exhaustive
	switch amount { // want `^float64 is not a supported exhaustive type$`
	case AmountZero:
		return true
	}

	return false
}

func Comparison(category Category) bool {
	// lint:exhaustive
	switch category == Foo { // want `^bool is not a supported exhaustive type$`
	case true:
		return true
	}

	return false
}

func CallReturningInterface() bool {
	// lint:exhaustive
	switch getInterface() { // want `^interface\{\} is not a supported exhaustive type$`
	case "hello":
		return true
	}

	return false
}

func CallReturningBool() bool {
	// lint:exhaustive
	switch getBoolean() { // want `^bool is not a supported exhaustive type$`
	case true:
		return true
	}

	return false
}

func AliasOfUnsupportedType(score Score) bool {
	// lint:exhaustive
	switch score { // want `^float64 is not a supported exhaustive type$`
	case 0:
		return true
	}

	return false
}

func OtherPackageType(rate helpers.Rate) bool {
	// lint:exhaustive
	switch rate { // want `^float64 is not a supported exhaustive type$`
	case helpers.RateZero:
		return true
	}

	return false
}

func PointerToSupportedType(category *Category) bool {
	// lint:exhaustive
	switch category { // want `^\*Category is not a supported exhaustive type$`
	case nil:
		return true
	}

	return false
}
