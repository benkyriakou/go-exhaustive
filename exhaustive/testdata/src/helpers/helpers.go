package helpers

type Category string

const Foo Category = "foo"

// Unexported, so not a value of Category outside this package.
const hidden Category = "hidden"

type Version string

type Tagged[T any] string

const (
	TaggedOne   Tagged[int]    = "one"
	TaggedTwo   Tagged[int]    = "two"
	TaggedOther Tagged[string] = "other"
)

type Rate float64

const RateZero Rate = 0
