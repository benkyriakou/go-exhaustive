package line_directive

type Category string

const (
	Foo Category = "foo"
	Bar Category = "bar"
)

// The directive must stay on the switch's line, so this file is not gofmt'd.
func RemappedSwitchLine(category Category) bool {
	// lint:exhaustive
	/*line line_directive.go:500*/ switch category { // want `^switch statement is not exhaustive: missing Bar$`
	case Foo:
		return true
	}

	return false
}
