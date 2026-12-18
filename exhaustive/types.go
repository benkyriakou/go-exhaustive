package exhaustive

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/ast/inspector"
)

// A file name and line number in the source, ignoring //line directives.
type lineKey struct {
	filename string
	line     int
}

// A lint:exhaustive comment and the options set on it.
type annotation struct {
	pos                   token.Pos
	includeCurrentPackage bool
	includeVars           bool
}

// A value checked by a case clause, and how it's written in the source.
type caseValue struct {
	object types.Object
	name   string
}

// The values declared for each named type.
type typeValueMap map[*types.Named][]types.Object

type switchStatement struct {
	valueType             *types.Named
	values                []caseValue
	includeCurrentPackage bool
	includeVars           bool
}

type switchStatements map[*ast.SwitchStmt]switchStatement

func (checks switchStatements) valueTypes() map[*types.Named]bool {
	var valueTypes = make(map[*types.Named]bool, len(checks))

	for _, check := range checks {
		valueTypes[check.valueType] = true
	}

	return valueTypes
}

type exhaustiveAnalyzer struct {
	pass    *analysis.Pass
	inspect *inspector.Inspector
}
