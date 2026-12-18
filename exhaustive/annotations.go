package exhaustive

import (
	"flag"
	"fmt"
	"go/ast"
	"io"
	"strings"
)

const directive = "lint:exhaustive"

// Option to also count values of the type declared in the switch's package.
const includeCurrentPackageOption = "include-current-package"

// Option to also count package-level variables of the type as values.
const includeVarsOption = "include-vars"

// Attempt to parse a raw comment into a structured annotation. It returns
// one error per problem, so that each can be reported as its own diagnostic.
func parseAnnotation(comment *ast.Comment) (*annotation, []error) {
	// Most comments aren't annotations, so skip them before splitting.
	if !strings.Contains(comment.Text, directive) {
		return nil, nil
	}

	var fields = strings.Fields(strings.TrimPrefix(comment.Text, "//"))
	if len(fields) == 0 || fields[0] != directive {
		return nil, nil
	}

	var parsed = &annotation{pos: comment.Pos()}

	var flags = flag.NewFlagSet(directive, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.BoolVar(&parsed.includeCurrentPackage, includeCurrentPackageOption, false, "")
	flags.BoolVar(&parsed.includeVars, includeVarsOption, false, "")

	// The flagset stops at the first unknown flag, so filter them out first to
	// report them all and still apply the known ones.
	var known = []string{}
	var unknown = []string{}

	for _, option := range fields[1:] {
		var name, _, _ = strings.Cut(strings.TrimLeft(option, "-"), "=")
		var isKnownFlag = strings.HasPrefix(option, "-") && flags.Lookup(name) != nil

		if isKnownFlag {
			known = append(known, option)
		} else {
			unknown = append(unknown, option)
		}
	}

	var errs []error

	if err := flags.Parse(known); err != nil {
		errs = append(errs, fmt.Errorf("invalid lint:exhaustive option: %w", err))
	}

	if len(unknown) > 0 {
		errs = append(errs, fmt.Errorf("unknown lint:exhaustive option: %s", strings.Join(unknown, ", ")))
	}

	return parsed, errs
}
