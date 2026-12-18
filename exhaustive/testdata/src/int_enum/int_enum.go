package int_enum

type Color int

const (
	_ Color = iota
	Red
	Green
	Blue
)

type Code uint8

const (
	CodeOK      Code = 0
	CodeRetry   Code = 10
	CodeFailure Code = 20
)

func Complete(color Color) bool {
	// lint:exhaustive
	switch color {
	case Red, Green, Blue:
		return true
	}

	return false
}

func MissingBlue(color Color) bool {
	// lint:exhaustive
	switch color { // want `^switch statement is not exhaustive: missing Blue$`
	case Red, Green:
		return true
	}

	return false
}

func ExplicitValues(code Code) bool {
	// lint:exhaustive
	switch code { // want `^switch statement is not exhaustive: missing CodeFailure, CodeRetry$`
	case CodeOK:
		return true
	}

	return false
}

type ErrorCode int64

const (
	ErrorCodeUnknown      ErrorCode = -1
	ErrorCodeNotFound     ErrorCode = 404
	ErrorCodeConflict     ErrorCode = 409
	ErrorCodeInternal     ErrorCode = 500
	ErrorCodeUpstreamDown ErrorCode = 1_000_003
)

func ErrorCodeComplete(code ErrorCode) bool {
	// lint:exhaustive
	switch code {
	case ErrorCodeUnknown, ErrorCodeNotFound, ErrorCodeConflict, ErrorCodeInternal, ErrorCodeUpstreamDown:
		return true
	}

	return false
}

func ErrorCodeMissing(code ErrorCode) bool {
	// lint:exhaustive
	switch code { // want `^switch statement is not exhaustive: missing ErrorCodeUnknown, ErrorCodeUpstreamDown$`
	case ErrorCodeNotFound, ErrorCodeConflict:
		return true
	case ErrorCodeInternal:
		return false
	}

	return false
}
