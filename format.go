package main

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"slices"
)

func parse(src []byte) (*token.File, *ast.File, error) {
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, "", src, parser.SkipObjectResolution|parser.ParseComments)

	if err != nil {
		return nil, nil, err
	}

	return set.File(file.Pos()), file, nil
}

func formatGo(src []byte, gap string) ([]byte, error) {
	pos, file, err := parse(src)

	if err != nil {
		return formatFragment(src, gap)
	}

	code, err := format.Source(expand(src, pos, file))

	if err != nil {
		return nil, err
	}

	pos, file, err = parse(code)

	if err != nil {
		return nil, err
	}

	return layout(code, pos, file, gap), nil
}

// Parse snippets in a temporary file so expansion also works on editor selections.
func formatFragment(src []byte, gap string) ([]byte, error) {
	fragment, err := format.Source(src)

	if err != nil {
		return nil, err
	}

	for _, wrapper := range []struct{ prefix, suffix string }{
		{"package fragment\n", ""},
		{"package fragment\nfunc snippet() {\n", "\n}"},
	} {
		wrapped := []byte(wrapper.prefix + string(fragment) + wrapper.suffix)
		positions, file, err := parse(wrapped)

		if err != nil {
			continue
		}

		expanded := expand(wrapped, positions, file)
		positions, file, err = parse(expanded)

		if err != nil {
			return nil, err
		}

		formatted := layout(expanded, positions, file, gap)

		return format.Source(formatted[len(wrapper.prefix) : len(formatted)-len(wrapper.suffix)])
	}

	return fragment, nil
}

type insertion struct {
	offset int
	text   string
}

const chainLengthForWrapping = 3

// Insert line breaks before go/format computes indentation and field alignment.
func expand(src []byte, pos *token.File, file *ast.File) []byte {
	var edits []insertion
	var chain []*ast.SelectorExpr
	chained := make(map[*ast.CallExpr]bool)

	add := func(at token.Pos, text string) {
		edits = append(edits, insertion{pos.Offset(at), text})
	}

	for node := range ast.Preorder(file) {
		switch node := node.(type) {
			case *ast.CallExpr:
				if chained[node] {
					continue
				}

				// Preorder visits the outermost call first. Follow only receivers
				// so calls inside arguments form independent chains.
				chain = chain[:0]
				for call := node; call != nil; {
					selector := calledSelector(call)
					if selector == nil {
						break
					}

					chain = append(chain, selector)
					call, _ = selector.X.(*ast.CallExpr)
					if call != nil {
						chained[call] = true
					}
				}
				if len(chain) < chainLengthForWrapping {
					continue
				}

				for _, selector := range chain {
					between := src[pos.Offset(selector.X.End()):pos.Offset(selector.Sel.Pos())]
					if !bytes.ContainsAny(between, "/\n") {
						add(selector.Sel.Pos(), "\n")
					}
				}
			case *ast.FuncLit:
				body := node.Body
				if len(body.List) > 0 && pos.Line(body.Lbrace) == pos.Line(body.Rbrace) {
					add(body.Lbrace+1, "\n")
					add(body.Rbrace, "\n")
				}
			case *ast.CompositeLit:
				if !expandable(node) {
					continue
				}

				prev := node.Lbrace + 1
				for _, element := range node.Elts {
					between := src[pos.Offset(prev):pos.Offset(element.Pos())]
					if !bytes.ContainsAny(between, "/\n") {
						add(element.Pos(), "\n")
					}

					prev = element.End()
				}
				tail := src[pos.Offset(prev):pos.Offset(node.Rbrace)]
				if !bytes.ContainsAny(tail, "/\n") {
					if !bytes.Contains(tail, []byte(",")) {
						add(node.Rbrace, ",\n")
					} else {
						add(node.Rbrace, "\n")
					}
				}
		}
	}
	if len(edits) == 0 {
		return src
	}

	slices.SortFunc(edits, func(left, right insertion) int {
		return left.offset - right.offset
	})

	var buf bytes.Buffer
	start := 0
	for _, edit := range edits {
		buf.Write(src[start:edit.offset])
		buf.WriteString(edit.text)
		start = edit.offset
	}
	buf.Write(src[start:])

	return buf.Bytes()
}

func calledSelector(call *ast.CallExpr) *ast.SelectorExpr {
	function := call.Fun
	switch indexed := function.(type) {
		case *ast.IndexExpr:
			function = indexed.X
		case *ast.IndexListExpr:
			function = indexed.X
	}
	selector, _ := function.(*ast.SelectorExpr)

	return selector
}

func expandable(lit *ast.CompositeLit) bool {
	if len(lit.Elts) == 0 {
		return false
	}

	switch lit.Type.(type) {
		case *ast.MapType:
			return true
		case *ast.Ident, *ast.SelectorExpr, *ast.IndexExpr, *ast.IndexListExpr, *ast.StructType:
			for _, element := range lit.Elts {
				field, ok := element.(*ast.KeyValueExpr)
				if !ok {
					return false
				}

				if _, ok := field.Key.(*ast.Ident); ok {
					continue
				}

				key, ok := field.Key.(*ast.BasicLit)
				if !ok || key.Kind != token.STRING {
					return false
				}
			}

			return true
	}

	return false
}

type lineStyle struct {
	indentChange int
	verbatim     bool
	gap          string
}

func layout(code []byte, pos *token.File, file *ast.File, gap string) []byte {
	// Use physical lines even when source contains //line directives.
	line := func(position token.Pos) int {
		return pos.PositionFor(position, false).Line
	}

	styles := make([]lineStyle, pos.LineCount()+2)

	protect := func(node ast.Node) {
		for lineNumber := line(node.Pos()) + 1; lineNumber <= line(node.End()); lineNumber++ {
			styles[lineNumber].verbatim = true
		}
	}

	for _, group := range file.Comments {
		for _, comment := range group.List {
			protect(comment)
		}
	}
	for node := range ast.Preorder(file) {
		var list []ast.Stmt
		var body *ast.BlockStmt
		switch node := node.(type) {
			case *ast.BasicLit:
				if node.Kind == token.STRING {
					protect(node)
				}
			case *ast.SwitchStmt:
				body = node.Body
			case *ast.TypeSwitchStmt:
				body = node.Body
			case *ast.BlockStmt:
				list = node.List
			case *ast.CaseClause:
				styles[line(node.Pos())].gap = "compact"
				list = node.Body
			case *ast.CommClause:
				list = node.Body
		}
		if body != nil && line(body.Lbrace) < line(body.Rbrace) {
			styles[line(body.Lbrace)+1].indentChange++
			styles[line(body.Rbrace)].indentChange--
		}

		for statementIndex := 1; statementIndex < len(list); statementIndex++ {
			prev, next := list[statementIndex-1], list[statementIndex]
			if line(prev.End()) < line(next.Pos()) && len(bytes.TrimSpace(code[pos.Offset(prev.End()):pos.Offset(next.Pos())])) == 0 {
				styles[line(next.Pos())].gap = spacing(prev, next, gap)
			}
		}
	}
	out := make([]byte, 0, len(code))
	depth, row := 0, 0
	for text := range bytes.SplitAfterSeq(code, []byte("\n")) {
		row++
		if len(text) == 0 {
			break
		}

		style := styles[row]
		depth += style.indentChange
		if !style.verbatim && text[0] != '\n' {
			blank := bytes.HasSuffix(out, []byte("\n\n"))
			if style.gap == "blank" && !blank {
				out = append(out, '\n')
			}

			if style.gap == "compact" && blank {
				out = out[:len(out)-1]
			}

			if !bytes.HasPrefix(text, []byte("//line ")) {
				for range depth {
					out = append(out, '\t')
				}
			}
		}

		out = append(out, text...)
	}

	return out
}

func wrappedChain(expression ast.Expr) bool {
	for range chainLengthForWrapping {
		call, ok := expression.(*ast.CallExpr)
		if !ok {
			return false
		}

		selector := calledSelector(call)
		if selector == nil {
			return false
		}

		expression = selector.X
	}

	return true
}

func needsSeparation(stmt ast.Stmt) bool {
	var values []ast.Expr
	switch statement := stmt.(type) {
		case *ast.AssignStmt:
			values = statement.Rhs
			for _, value := range values {
				if wrappedChain(value) {
					return true
				}
			}
		case *ast.ExprStmt:
			if wrappedChain(statement.X) {
				return true
			}

			if call, ok := statement.X.(*ast.CallExpr); ok {
				values = call.Args
			}
	}
	for _, value := range values {
		if _, ok := value.(*ast.FuncLit); ok {
			return true
		}
	}

	return false
}

func spacing(prev, next ast.Stmt, gap string) string {
	_, guard := prev.(*ast.IfStmt)
	_, ret := next.(*ast.ReturnStmt)
	if guard || ret || needsSeparation(prev) || needsSeparation(next) {
		return "blank"
	}

	check, ok := next.(*ast.IfStmt)
	if !ok {
		return ""
	}

	cond, ok := check.Cond.(*ast.BinaryExpr)
	if !ok || cond.Op != token.NEQ || !named(cond.X, "err") || !named(cond.Y, "nil") {
		return ""
	}

	if check.Init != nil {
		prev = check.Init
	}

	if assign, ok := prev.(*ast.AssignStmt); ok {
		for _, target := range assign.Lhs {
			if named(target, "err") {
				return gap
			}
		}
	}

	return ""
}

func named(expr ast.Expr, name string) bool {
	id, ok := expr.(*ast.Ident)

	return ok && id.Name == name
}
