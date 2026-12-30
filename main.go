// Go-exhaustive checks that opted-in switch statements cover every value of a
// named string or integer type.
//
// A switch opts in with a "// lint:exhaustive" comment on the line directly
// above it. The analyzer reports values of the switch's type that have no
// case, and cases that are not values of the type. Other switches over the
// same type are left alone, so adding a value to a type doesn't force changes
// to switches that deliberately handle a subset.
//
// By default, the values of a type are its package-level constants declared
// in the type's own package. Switches over plain string or integer types, and
// switches with a default case, are reported rather than checked.
//
// # Example
//
//	package payment
//
//	type Status string
//
//	const (
//		StatusPending Status = "pending"
//		StatusSettled Status = "settled"
//		StatusFailed  Status = "failed"
//	)
//
//	func Describe(status Status) string {
//		// lint:exhaustive
//		switch status {
//		case StatusPending:
//			return "Pending"
//		case StatusSettled:
//			return "Settled"
//		}
//
//		return ""
//	}
//
// This reports:
//
//	payment.go:13:2: switch statement is not exhaustive: missing StatusFailed
//
// # Usage
//
// Install the command with:
//
//	go install github.com/benkyriakou/go-exhaustive@latest
//
// Run it through go vet:
//
//	go vet -vettool="$(which go-exhaustive)" ./...
//
// It accepts the standard analysis flags, such as -json and -c. Run
// go-exhaustive -help for the full list. Other drivers, such as multichecker,
// can use [exhaustive.Analyzer].
//
// # Options
//
// Options follow the directive, separated by spaces:
//
//	// lint:exhaustive -include-current-package -include-vars
//
// The options are:
//
//   - -include-current-package: also count values of the type declared in the
//     switch's package.
//   - -include-vars: also count package-level variables of the type.
//
// The options exist to help existing code migrate to the strict defaults.
package main

import (
	"github.com/benkyriakou/go-exhaustive/exhaustive"

	"golang.org/x/tools/go/analysis/singlechecker"
)

func main() {
	singlechecker.Main(exhaustive.Analyzer)
}
