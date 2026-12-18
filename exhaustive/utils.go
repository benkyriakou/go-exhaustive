package exhaustive

import (
	"go/ast"
	"go/token"
)

// Collect the expressions checked by the statement's case clauses.
func getCaseExpressions(switchStmt *ast.SwitchStmt) []ast.Expr {
	var caseExprs []ast.Expr

	for _, stmt := range switchStmt.Body.List {
		if clause, ok := stmt.(*ast.CaseClause); ok {
			caseExprs = append(caseExprs, clause.List...)
		}
	}

	return caseExprs
}

func hasDefaultCase(stmt *ast.SwitchStmt) bool {
	for _, stmt := range stmt.Body.List {
		if clause, ok := stmt.(*ast.CaseClause); ok && clause.List == nil {
			return true
		}
	}

	return false
}

func isBareSwitchStmt(stmt *ast.SwitchStmt) bool {
	return stmt.Tag == nil
}

func positionKey(fset *token.FileSet, pos token.Pos, offset int) lineKey {
	var position = fset.PositionFor(pos, false)

	return lineKey{
		filename: position.Filename,
		line:     position.Line + offset,
	}
}
