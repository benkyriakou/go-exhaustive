package exhaustive

import (
	"cmp"
	"errors"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"slices"
	"strings"
)

func (e exhaustiveAnalyzer) analyze() {
	var stmts = e.findAnnotatedSwitchStatements()
	if len(stmts) == 0 {
		return
	}

	var pkgs = e.buildPackageList(stmts)
	var values = e.collectSwitchValues(stmts, pkgs)
	e.checkSwitchStatements(stmts, values)
}

// Find annotated switches and their case values, reporting switches that can't
// be checked and annotations that aren't above a switch.
func (e exhaustiveAnalyzer) findAnnotatedSwitchStatements() switchStatements {
	var comments = e.findAnnotations()
	if len(comments) == 0 {
		return nil
	}
	var checks = switchStatements{}
	var usedComments = map[lineKey]bool{}

	var switchTypes = []ast.Node{(*ast.SwitchStmt)(nil), (*ast.TypeSwitchStmt)(nil)}

	for cur := range e.inspect.Root().Preorder(switchTypes...) {
		var key = positionKey(e.pass.Fset, cur.Node().Pos(), -1)
		var comment, hasComment = comments[key]
		if !hasComment {
			continue
		}

		usedComments[key] = true

		var stmt, err = e.isValidSwitchStatement(cur.Node())
		if err != nil {
			e.pass.Reportf(cur.Node().Pos(), "%s", err.Error())
			continue
		}

		supportedType, err := e.getSupportedTagType(stmt.Tag)
		if err != nil {
			e.pass.Reportf(stmt.Pos(), "%s", err.Error())
			continue
		}

		// Export data only includes a transitive dependency's declarations that
		// a direct import refers to, so its values may be missing.
		var typePkg = supportedType.Obj().Pkg()
		var isTypePkgVisible = typePkg == e.pass.Pkg || slices.Contains(e.pass.Pkg.Imports(), typePkg)
		if !isTypePkgVisible {
			e.pass.Reportf(
				stmt.Pos(),
				"values of %s can't be found because %s isn't imported",
				types.TypeString(supportedType, (*types.Package).Name),
				typePkg.Path(),
			)
			continue
		}

		caseValues, err := e.collectCaseValues(stmt)
		if err != nil {
			e.pass.Reportf(stmt.Pos(), "%s", err.Error())
			continue
		}

		checks[stmt] = switchStatement{
			valueType:             supportedType,
			values:                caseValues,
			includeCurrentPackage: comment.includeCurrentPackage,
			includeVars:           comment.includeVars,
		}
	}

	var unusedComments []token.Pos
	for key, comment := range comments {
		if !usedComments[key] {
			unusedComments = append(unusedComments, comment.pos)
		}
	}

	slices.Sort(unusedComments)

	for _, pos := range unusedComments {
		e.pass.Reportf(
			pos,
			"annotation isn't directly above a switch statement",
		)
	}

	return checks
}

// Map file and line numbers to the magic comments on them.
func (e exhaustiveAnalyzer) findAnnotations() map[lineKey]*annotation {
	var comments = map[lineKey]*annotation{}

	for _, file := range e.pass.Files {
		for _, commentGroup := range file.Comments {
			// CommentGroup.Text drops directive comments, so check each comment.
			for _, comment := range commentGroup.List {
				var parsed, errs = parseAnnotation(comment)
				for _, err := range errs {
					e.pass.Reportf(comment.Pos(), "%s", err.Error())
				}
				if parsed != nil {
					var key = positionKey(e.pass.Fset, comment.Pos(), 0)
					comments[key] = parsed
				}
			}
		}
	}

	return comments
}

func (e exhaustiveAnalyzer) isValidSwitchStatement(node ast.Node) (*ast.SwitchStmt, error) {
	switch node := node.(type) {
	case *ast.SwitchStmt:
		if isBareSwitchStmt(node) {
			return nil, errors.New("bare switch statements cannot be exhaustive")
		}

		if hasDefaultCase(node) {
			return nil, errors.New("switch statements with default cases cannot be exhaustive")
		}

		return node, nil
	case *ast.TypeSwitchStmt:
		return nil, errors.New("type switch statements cannot be exhaustive")
	default:
		panic(fmt.Sprintf("unexpected node type: %T", node))
	}
}

// Return the named type of the switch tag, or an error if it can't be checked.
func (e exhaustiveAnalyzer) getSupportedTagType(tag ast.Expr) (*types.Named, error) {
	var tagType = e.pass.TypesInfo.TypeOf(tag)
	if tagType == nil {
		return nil, errors.New("switch tag type cannot be determined")
	}

	// A type parameter's underlying type is its constraint, so check it first.
	if _, isTypeParam := types.Unalias(tagType).(*types.TypeParam); isTypeParam {
		return nil, errors.New("switch statements on type parameters cannot be exhaustive")
	}

	if _, isFunction := tagType.Underlying().(*types.Signature); isFunction {
		return nil, errors.New("switch statements on function values cannot be exhaustive")
	}

	var namedType, isNamed = types.Unalias(tagType).(*types.Named)
	var basicType, isBasic = tagType.Underlying().(*types.Basic)
	var isSupported = isNamed && isBasic && basicType.Info()&(types.IsString|types.IsInteger) != 0

	if !isSupported {
		return nil, fmt.Errorf(
			"%s is not a supported exhaustive type",
			types.TypeString(tagType.Underlying(), types.RelativeTo(e.pass.Pkg)),
		)
	}

	return namedType, nil
}

func (e exhaustiveAnalyzer) collectCaseValues(switchStmt *ast.SwitchStmt) ([]caseValue, error) {
	var values []caseValue

	for _, caseExpr := range getCaseExpressions(switchStmt) {
		var ident *ast.Ident

		switch expr := caseExpr.(type) {
		case *ast.Ident:
			ident = expr
		case *ast.SelectorExpr:
			ident = expr.Sel
		default:
			return nil, errors.New("found case which isn't an identifier or qualified identifier")
		}

		// ObjectOf returns nil for an unresolvable identifier, which happens
		// when the package doesn't type-check. The case is then reported as
		// additional rather than dropped.
		values = append(values, caseValue{
			object: e.pass.TypesInfo.ObjectOf(ident),
			name:   types.ExprString(caseExpr),
		})
	}

	return values, nil
}

// Build a list of packages which define types for annotated switch statements.
func (e exhaustiveAnalyzer) buildPackageList(stmts switchStatements) []*types.Package {
	var pkgs = map[*types.Package]bool{}
	pkgs[e.pass.Pkg] = true

	for _, stmt := range stmts {
		pkgs[stmt.valueType.Obj().Pkg()] = true
	}

	return slices.Collect(maps.Keys(pkgs))
}

func (e exhaustiveAnalyzer) collectSwitchValues(stmts switchStatements, pkgs []*types.Package) typeValueMap {
	var values = typeValueMap{}
	var valueTypes = stmts.valueTypes()

	for _, pkg := range pkgs {
		e.collectPackageValues(pkg, valueTypes, values)
	}

	return values
}

func (e exhaustiveAnalyzer) collectPackageValues(
	pkg *types.Package,
	valueTypes map[*types.Named]bool,
	valueDeclarations typeValueMap,
) {
	var scope = pkg.Scope()

	for _, name := range scope.Names() {
		var obj = scope.Lookup(name)

		// Ignore unexported names in other packages.
		if pkg != e.pass.Pkg && !obj.Exported() {
			continue
		}

		switch obj.(type) {
		case *types.Const, *types.Var:
			var namedType, ok = types.Unalias(obj.Type()).(*types.Named)
			if !ok {
				continue
			}

			// Instances of a generic type from another package don't share a
			// pointer with the switch's instance, so compare with Identical.
			for valueType := range valueTypes {
				if types.Identical(valueType, namedType) {
					valueDeclarations[valueType] = append(valueDeclarations[valueType], obj)
				}
			}
		default:
			continue
		}
	}
}

// Check that the switch statements are exhaustive over the values we found.
func (e exhaustiveAnalyzer) checkSwitchStatements(
	checks switchStatements,
	valueDeclarations typeValueMap,
) {
	var switchStmts = slices.SortedFunc(maps.Keys(checks), func(a, b *ast.SwitchStmt) int {
		return cmp.Compare(a.Pos(), b.Pos())
	})

	for _, switchStmt := range switchStmts {
		var check = checks[switchStmt]
		var typePkg = check.valueType.Obj().Pkg()

		if len(check.values) == 0 {
			e.pass.Reportf(
				switchStmt.Pos(),
				"switch statement has no cases",
			)
			continue
		}

		var expectedValues []types.Object
		for _, obj := range valueDeclarations[check.valueType] {
			var isFromTypePackage = obj.Pkg() == typePkg
			var isFromCurrentPackage = check.includeCurrentPackage && obj.Pkg() == e.pass.Pkg
			var _, isVar = obj.(*types.Var)

			if isVar && !check.includeVars {
				continue
			}

			if isFromTypePackage || isFromCurrentPackage {
				expectedValues = append(expectedValues, obj)
			}
		}

		if len(expectedValues) == 0 {
			e.pass.Reportf(
				switchStmt.Pos(),
				"type %s has no values",
				types.TypeString(check.valueType, types.RelativeTo(e.pass.Pkg)),
			)
			continue
		}

		var isExpected = map[types.Object]bool{}
		for _, obj := range expectedValues {
			isExpected[obj] = true
		}

		var isChecked = map[types.Object]bool{}
		for _, value := range check.values {
			isChecked[value.object] = true
		}

		var missing []string
		for _, obj := range expectedValues {
			if isChecked[obj] {
				continue
			}

			var name = obj.Name()
			if obj.Pkg() != e.pass.Pkg {
				name = strings.Join([]string{obj.Pkg().Name(), obj.Name()}, ".")
			}

			missing = append(missing, name)
		}

		var additional []string
		for _, value := range check.values {
			if !isExpected[value.object] {
				additional = append(additional, value.name)
			}
		}

		if len(missing) > 0 {
			slices.Sort(missing)

			e.pass.Reportf(
				switchStmt.Pos(),
				"switch statement is not exhaustive: missing %s",
				strings.Join(missing, ", "),
			)
		}

		if len(additional) > 0 {
			slices.Sort(additional)

			e.pass.Reportf(
				switchStmt.Pos(),
				"switch statement contains additional values: %s",
				strings.Join(additional, ", "),
			)
		}
	}
}
