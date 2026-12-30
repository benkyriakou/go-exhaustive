# Agent guidance

## Purpose

`go-exhaustive` is a `go/analysis` analyzer that checks opted-in `switch` statements cover every value of a named string or integer type. It reports values of the switch's type that have no case, and cases that are not values of the type. Only switches with a `lint:exhaustive` comment are checked, so adding a value to a type doesn't force changes to switches that deliberately handle a subset.

The aim is to catch switches that fall out of date when a set of values, such as account types or error codes, is extended. The strict defaults also push code towards proper enums: constants rather than variables, a named domain type rather than a plain `string`, and the values declared in the type's own package. The options that loosen these rules exist only to help existing code migrate.

## Keeping documentation current

Every change must leave this file and the README accurate. Update them in the same change as the code.

- Update this file when a change affects anything it describes, such as the layout, commands, behavior, implementation notes, test conventions, or style.
- Update the README when a change affects users, such as installation, usage, options, or what the analyzer reports. The README is the user-facing introduction and is kept deliberately short, so describe the change briefly and leave contributor detail here.
- Don't refer to things that will go out of date, such as a specific Go version or a past change. Describe the current state.

## Example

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

This reports `payment.go:13:2: switch statement is not exhaustive: missing StatusFailed`.

## Usage

- Install with `go install github.com/benkyriakou/go-exhaustive@latest`, or build from a checkout with `make build`.
- Run it through `go vet`: `go vet -vettool="$(pwd)/go-exhaustive" ./...`. It can also run directly on packages (`./go-exhaustive ./...`), and it accepts the standard analysis flags, such as `-json` and `-c`.
- Other drivers, such as `multichecker`, can import it as `exhaustive.Analyzer` from `github.com/benkyriakou/go-exhaustive/exhaustive`.
- Options follow the directive, separated by spaces: `// lint:exhaustive -include-current-package -include-vars`.
  - `-include-current-package`: also count values of the type declared in the switch's package.
  - `-include-vars`: also count package-level variables of the type.
  - The flag package's other forms also work, such as `--include-vars` and `-include-vars=false`. A bare word without a leading `-` is reported as an unknown option.

## Layout

- `main.go`: the command, a `singlechecker` around `exhaustive.Analyzer`. Its doc comment is the main documentation on pkg.go.dev, so keep it in line with the README.
- `exhaustive/analyzer.go`: the package doc comment, the exported `Analyzer`, its `Doc` (shown by `-help`), and `run`, which builds an `exhaustiveAnalyzer` for each pass.
- `exhaustive/exhaustive_analyzer.go`: the analysis. It finds annotations, matches each to the switch on the next line, rejects switches that can't be checked, collects values from the type's package and the current package, and reports missing and additional values.
- `exhaustive/annotations.go`: parses the directive. Options are boolean flags on a `flag.FlagSet`.
- `exhaustive/types.go` and `exhaustive/utils.go`: internal types and small AST helpers.
- `exhaustive/analyzer_test.go` and `exhaustive/testdata/src/`: the `analysistest` tests.
- `example/`: a separate module with deliberate violations. CI compares the command's `go vet` output on it with `example/expected.txt`. Being a separate module keeps it out of the root `./...`.
- `Makefile`: the commands below. CI in `.github/workflows/` runs `make lint`, `make test`, and `make golden`.
- `.github/workflows/release.yml`: builds the binary for linux, darwin, and windows on amd64 and arm64 when a release is created, and uploads them to that release.

## Commands

- `make check`: run everything CI runs. Run it before finishing a change.
- `make test`: run the tests.
- `make lint`: check `gofmt`, check that `go.mod` is tidy, and run `go vet` and `staticcheck`. `staticcheck` is a `tool` dependency in `go.mod`, run with `go tool staticcheck`, so it needs no install.
- `make fmt`: format the code.
- `make golden`: compare the example output with `example/expected.txt`.
- `make golden-update`: regenerate `example/expected.txt`. Review the diff afterwards; it should change only where a diagnostic was meant to change.
- `make build` and `make clean`: build or remove `./go-exhaustive`, which is gitignored.

The project targets the latest stable Go release, and the version in the `go` directive is not a deliberate pin. CI installs the version from `go.mod`. When a newer stable release is out, update the `go` directive in `go.mod` and `example/go.mod` together, run `go mod tidy`, and run `make check`. Updating both keeps `make golden` building and vetting with the same toolchain.

## Behavior to preserve

These rules are intentional. Don't loosen a default; add an opt-in option instead, and only when asked.

- Only switches with a `lint:exhaustive` comment on the line directly above the `switch` keyword are checked. A comment that isn't directly above a switch is reported.
- Only `//` line comments are directives. A directive written as a block comment, such as `/*lint:exhaustive*/`, is ignored and the switch is left unchecked. This is deliberate; don't add block-comment support.
- Annotations are keyed by file and line, so two directives on the same line overwrite each other and only the last applies.
- The tag can be any expression, but its type must be a named type whose underlying type is a string or integer type. Plain `string`, aliases of basic types, pointers, interfaces, function values, and type parameters are rejected.
- Values are package-level constants of the switch's type, declared in the type's package. Only exported values count outside that package. `-include-current-package` adds values declared in the switch's package, and `-include-vars` adds package-level variables.
- A case that isn't a value of the type, such as a local variable, a struct field, an untyped constant, or a constant of the type declared in another package, is reported as an additional value. A case that isn't an identifier or a qualified identifier is rejected.
- An annotated switch with no cases is reported as `switch statement has no cases`, and a switch whose type has no visible values as `type <name> has no values`.
- Switches with a `default` case are rejected rather than checked.
- Unknown options are reported, and the known options on the same comment still apply. A directive with several problems produces one diagnostic per problem, never a joined message with a newline.

## Implementation notes

- Compare types with `types.Identical`, not by pointer. Instances of a generic type from another package don't share a `*types.Named` pointer with the switch's instance.
- Under `go vet`, imports come from compiler export data. A transitive dependency only has the declarations its direct importers refer to, so its constants may be missing. The analyzer requires the type's package to be the current package or a direct import, and reports anything else.
- `analysistest` loads dependencies from source, so it can't reproduce export data problems. Check those against a scratch module with `go vet -vettool=<built binary> ./...`, as well as adding a test.
- The analyzer doesn't use analysis facts. Facts would make `go vet` analyze every dependency, including the standard library, to produce them. Don't add them without a feature that needs them, such as an annotation on the type rather than the switch.
- Output must be deterministic, because the golden file depends on it. Sort anything taken from a map before reporting it.
- Messages are lowercase with no full stop. Messages that reject a kind of switch follow the pattern `... cannot be exhaustive`, for example `type switch statements cannot be exhaustive`. The unsupported-type message names the underlying type, for example `float64 is not a supported exhaustive type`.
- Use `errors.New` for fixed messages, and `fmt.Errorf` only when formatting values in.

## Tests

- Each directory under `exhaustive/testdata/src/` is a GOPATH-style test package named after what it tests, and must be listed in `testCases` in `exhaustive/analyzer_test.go` in alphabetical order. The exceptions are `helpers`, which declares types for other packages to import, and `relay`, which returns a `helpers` type so a package can reach `helpers` without importing it. A package that only one test imports can sit in a subdirectory of that test's package, such as `unexported_values/unexported`, and is imported by its full path.
- Add a case to the package that covers the behavior, rather than a new package, unless no package fits.
- Name test functions after the case they cover, such as `MissingSeveral` or `UnknownOptionKeepsKnownOptions`, not `DoSomething`.
- Write expectations as anchored patterns in backticks: ``// want `^switch statement is not exhaustive: missing Bar$` ``. Escape regular expression characters, such as `helpers\.Foo` and `interface\{\}`. For a diagnostic reported at a comment, put the expectation on the line above with `// want +1`.
- For a bug fix, write the test first and confirm it fails before fixing the code.
- `exhaustive/testdata/src/line_directive/` is deliberately not gofmt'd, because gofmt would move the `/*line*/` directive it tests. The Makefile skips it; don't format it by hand.
- When a diagnostic's text changes, update the testdata expectations and run `make golden-update`.

## Code style

- Declare new local variables with `var x = ...` rather than `:=`. Keep `:=` only where `var` can't be used: `range` clauses, `if` and `switch` init statements, type switch bindings, and `x, err :=` lines that reuse an `err` already declared in the same block.
- Start comments with a capital letter and end them with a full stop. Comment only the reasons the code can't show, and keep comments to one or two lines.
- Use American spelling in prose, comments, and identifiers, to match Go and `go/analysis` (for example "analyzer" and "behavior").
