package exhaustive

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

const doc = `check that opted-in switch statements cover every value of their type

A switch opts in with a "// lint:exhaustive" comment on the line directly above
it. The analyzer reports values of the switch's type that have no case, and
cases that are not values of the type.

Options follow the directive:

	-include-current-package  also count values declared in the switch's package
	-include-vars             also count package-level variables of the type`

var Analyzer = &analysis.Analyzer{
	Name:     "exhaustive",
	Doc:      doc,
	URL:      "https://github.com/benkyriakou/go-exhaustive",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	var analyzer = exhaustiveAnalyzer{
		pass:    pass,
		inspect: pass.ResultOf[inspect.Analyzer].(*inspector.Inspector),
	}
	analyzer.analyze()

	return nil, nil
}
