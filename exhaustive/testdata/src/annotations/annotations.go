package annotations

type Category string

const (
	Foo Category = "foo"
	Bar Category = "bar"
)

func InCommentGroup(category Category) bool {
	// The comment group has other text in it.
	// lint:exhaustive
	switch category { // want `^switch statement is not exhaustive: missing Bar$`
	case Foo:
		return true
	}

	return false
}

func NoSpace(category Category) bool {
	//lint:exhaustive
	switch category { // want `^switch statement is not exhaustive: missing Bar$`
	case Foo:
		return true
	}

	return false
}

func AboveIfStatement(category Category) bool {
	// want +1 `^annotation isn't directly above a switch statement$`
	// lint:exhaustive
	if category == Foo {
		return true
	}

	return false
}

func BlankLineBeforeSwitch(category Category) bool {
	// want +1 `^annotation isn't directly above a switch statement$`
	// lint:exhaustive

	switch category {
	case Foo:
		return true
	}

	return false
}

func EndOfFunction() {
	// want +1 `^annotation isn't directly above a switch statement$`
	// lint:exhaustive
}

func SameLineAsSwitch(category Category) bool {
	// want +1 `^annotation isn't directly above a switch statement$`
	switch category { // lint:exhaustive
	case Foo:
		return true
	}

	return false
}

func UnknownOption(category Category) bool {
	// want +1 `^unknown lint:exhaustive option: -include-everything$`
	// lint:exhaustive -include-everything
	switch category { // want `^switch statement is not exhaustive: missing Bar$`
	case Foo:
		return true
	}

	return false
}

func SeveralUnknownOptions(category Category) bool {
	// want +1 `^unknown lint:exhaustive option: -include-everything, -h$`
	// lint:exhaustive -include-everything -h
	switch category { // want `^switch statement is not exhaustive: missing Bar$`
	case Foo:
		return true
	}

	return false
}

func BareOption(category Category) bool {
	// want +1 `^unknown lint:exhaustive option: include-vars$`
	// lint:exhaustive include-vars
	switch category { // want `^switch statement is not exhaustive: missing Bar$`
	case Foo:
		return true
	}

	return false
}

func InvalidOptionValue(category Category) bool {
	// want +1 `^invalid lint:exhaustive option: invalid boolean value "maybe" for -include-vars: parse error$`
	// lint:exhaustive -include-vars=maybe
	switch category { // want `^switch statement is not exhaustive: missing Bar$`
	case Foo:
		return true
	}

	return false
}

func InvalidValueAndUnknownOption(category Category) bool {
	// want +1 `^invalid lint:exhaustive option: invalid boolean value "maybe" for -include-vars: parse error$` `^unknown lint:exhaustive option: -include-everything$`
	// lint:exhaustive -include-vars=maybe -include-everything
	switch category { // want `^switch statement is not exhaustive: missing Bar$`
	case Foo:
		return true
	}

	return false
}

// A block comment such as /*lint:exhaustive*/ is not a directive, so the
// switch is left unchecked and no diagnostic is reported.
func BlockCommentDirective(category Category) bool {
	/*lint:exhaustive*/
	switch category {
	case Foo:
		return true
	}

	return false
}

// Annotations are keyed by file and line, so two directives on the same line
// overwrite each other and only the last applies. Here the last directive has
// -include-vars, so the var is a value and the const isn't.
func DuplicateDirectivesOnOneLine(category Category) bool {
	// want +1 `^unknown lint:exhaustive option: //, lint:exhaustive$`
	// lint:exhaustive -include-vars // lint:exhaustive
	switch category { // want `^switch statement is not exhaustive: missing Foo$`
	case Bar:
		return true
	}

	return false
}

func CurrentPackageOptionInTypePackage(category Category) bool {
	// lint:exhaustive -include-current-package
	switch category { // want `^switch statement is not exhaustive: missing Bar$`
	case Foo:
		return true
	}

	return false
}
