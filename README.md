# go-exhaustive

`go-exhaustive` is a Go [analyzer](https://pkg.go.dev/golang.org/x/tools/go/analysis) that lets you check switch statements for [exhaustiveness](https://sorbet.org/docs/exhaustiveness).

## Why is exhaustiveness useful?

It's common to write a switch statement that is intended to cover all cases in a set, such as account types, product categories, or error codes. Other languages or tools like [Rust](https://rustc-dev-guide.rust-lang.org/pat-exhaustive-checking.html) and [Sorbet](https://sorbet.org/docs/exhaustiveness) have exhaustiveness checks to prevent the case where the set is extended but a check is not, creating gaps in functionality which lead to bugs.

By adding the possibility of checking exhaustiveness in Go, we make these switches safer to write, since we know that missing values will be caught during static code validation.

This checker is written to help us fall into the [pit of success](https://blog.codinghorror.com/falling-into-the-pit-of-success/). Not only does it give us the safety of an integrity check, but it also enforces good Go patterns.

By default, enabling exhaustiveness requires that:

- The values checked are defined as constants
- They have a named type, e.g. `type Category string`
- The constants are in the same package as the type

This blocks the corresponding antipatterns; defining the values as `var`s, using primitive types like `string` instead of domain types, and defining the set of values across services.

(There are some opt-in flags to allow `var`s and the definition of values in the current package, but they should only be used for the purposes of incrementally moving to the strict check). 

## Example

Enabling the check is as simple as adding a comment before the target switch statement:

```go
package payment

type Status string

const (
	StatusPending Status = "pending"
	StatusSettled Status = "settled"
	StatusFailed  Status = "failed"
)

func Describe(status Status) string {
	// lint:exhaustive
	switch status {
	case StatusPending:
		return "Pending"
	case StatusSettled:
		return "Settled"
	}

	return ""
}
```

The analyzer reports:

```
payment.go:13:2: switch statement is not exhaustive: missing StatusFailed
```

## Installation and usage

Install the command with:

```sh
go install github.com/benkyriakou/go-exhaustive@latest
```

You can also check out the repository and run `make build`, or download a prebuilt binary from a [release](https://github.com/benkyriakou/go-exhaustive/releases).

Run it on your packages via `go vet`:

```sh
go vet -vettool="$(pwd)/go-exhaustive" ./...
```

The command accepts the standard analysis flags, such as `-json` for machine-readable output and `-c` to print lines of context around each diagnostic. Run `./go-exhaustive -help` for the full list.

The analyzer is also available to import via `exhaustive.Analyzer` for use with `multichecker` or another analysis driver.

## Configuration options

Options follow the `lint:exhaustive` comment, separated by spaces:

- `-include-current-package`: also count values of the type declared in the package containing the switch.
- `-include-vars`: also count package-level variables of the type as values

Options can be combined, for example `// lint:exhaustive -include-current-package -include-vars`.
