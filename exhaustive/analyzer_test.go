package exhaustive_test

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"regexp"
	"testing"

	"github.com/benkyriakou/go-exhaustive/exhaustive"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

var testCases = []string{
	"additional_values",
	"annotations",
	"basic",
	"generic_types",
	"include_current_package",
	"include_vars",
	"int_enum",
	"line_directive",
	"mixed_options",
	"multiple_files",
	"name_collision",
	"no_values",
	"statement_forms",
	"tag_expressions",
	"transitive_import",
	"type_definitions",
	"unexported_values",
	"unsupported_switches",
	"unsupported_types",
}

func TestAnalysis(t *testing.T) {
	var testdata = analysistest.TestData()
	analysistest.Run(t, testdata, exhaustive.Analyzer, testCases...)
}

// The go command skips vetting packages with type errors, so an invalid tag
// only reaches the analyzer through drivers that tolerate type errors.
func TestUntypedTag(t *testing.T) {
	var src = `package pkg

type Category string

const (
	Foo Category = "foo"
	Bar Category = "bar"
)

func UnknownTag() bool {
	// lint:exhaustive
	switch undefinedValue {
	case Foo, Bar:
		return true
	}

	return false
}
`

	var fset = token.NewFileSet()
	var f, err = parser.ParseFile(fset, "pkg.go", src, parser.ParseComments)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	var conf = types.Config{Importer: importer.Default(), Error: func(error) {}}
	var info = &types.Info{}
	var pkg, _ = conf.Check("pkg", fset, []*ast.File{f}, info)

	var diagnostics []string

	var pass = &analysis.Pass{
		Analyzer:  exhaustive.Analyzer,
		Fset:      fset,
		Files:     []*ast.File{f},
		Pkg:       pkg,
		TypesInfo: info,
		Report: func(d analysis.Diagnostic) {
			diagnostics = append(diagnostics, d.Message)
		},
		ResultOf: map[*analysis.Analyzer]any{inspect.Analyzer: inspector.New([]*ast.File{f})},
	}

	exhaustive.Analyzer.Run(pass)

	var want = regexp.MustCompile(`^switch tag type cannot be determined$`)

	if len(diagnostics) != 1 || !want.MatchString(diagnostics[0]) {
		t.Fatalf("diagnostics %q, want one matching %q", diagnostics, want)
	}
}
