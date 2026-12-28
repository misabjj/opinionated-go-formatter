package cli

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"slices"
	"strings"
)

func parse(src []byte) (*token.File, *ast.File, error) {
	set := token.NewFileSet()
	file, err := parser.ParseFile(
		set,
		"",
		src,
		parser.SkipObjectResolution|parser.ParseComments,
	)

	if err != nil {
		return nil, nil, err
	}

	return set.File(file.Pos()), file, nil
}

func (options formatOptions) formatGo(src []byte, gap string) ([]byte, error) {
	pos, file, err := parse(src)

	if err != nil {
		return options.formatFragment(src, gap)
	}

	return options.formatExpanded(expand(src, pos, file), gap, sourceFrame{})
}

// Wrap editor selections in a temporary file for parsing.
func (options formatOptions) formatFragment(
	src []byte,
	gap string,
) ([]byte, error) {
	fragment, err := format.Source(src)

	if err != nil {
		return nil, err
	}

	for _, wrapper := range []sourceFrame{
		{"package fragment\n", ""},
		{"package fragment\nfunc snippet() {\n", "\n}"},
	} {
		wrapped := wrapper.wrap(fragment)
		positions, file, err := parse(wrapped)

		if err != nil {
			continue
		}

		expanded := expand(wrapped, positions, file)

		return options.formatExpanded(wrapper.content(expanded), gap, wrapper)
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

	expandBody := func(body *ast.BlockStmt) {
		if body == nil || len(body.List) == 0 {
			return
		}

		if pos.Line(body.Lbrace) == pos.Line(body.Rbrace) {
			add(body.Lbrace+1, "\n")
			add(body.Rbrace, "\n")
		}
	}

	for node := range ast.Preorder(file) {
		switch node := node.(type) {
			case *ast.CallExpr:
				if chained[node] {
					continue
				}

				// Follow receivers from the outermost call inward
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
					start := pos.Offset(selector.X.End())
					between := src[start:pos.Offset(selector.Sel.Pos())]

					if !bytes.ContainsAny(between, "/\n") {
						add(selector.Sel.Pos(), "\n")
					}
				}

			case *ast.FuncDecl:
				expandBody(node.Body)

			case *ast.FuncLit:
				expandBody(node.Body)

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

	return applyInsertions(src, edits)
}

func applyInsertions(src []byte, edits []insertion) []byte {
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

		// A nested literal can omit the type supplied by its collection.
		case nil, *ast.Ident,
			*ast.SelectorExpr,
			*ast.IndexExpr,
			*ast.IndexListExpr,
			*ast.StructType:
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
	skipBlank    bool
	gap          string
}

func (frame sourceFrame) layout(
	code []byte,
	pos *token.File,
	file *ast.File,
	gap string,
	indentSize int,
) []byte {
	// Use physical lines even when source contains //line directives.
	line := func(position token.Pos) int {
		return pos.PositionFor(position, false).Line
	}

	styles := make([]lineStyle, pos.LineCount()+2)

	for index, declaration := range file.Decls {
		function, ok := declaration.(*ast.FuncDecl)

		if index == 0 || !ok || function.Doc != nil {
			continue
		}

		if _, ok := file.Decls[index-1].(*ast.FuncDecl); ok {
			styles[line(function.Pos())].gap = "blank"
		}
	}

	protect := func(node ast.Node) {
		start, end := line(node.Pos())+1, line(node.End())

		for lineNumber := start; lineNumber <= end; lineNumber++ {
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

			case *ast.CallExpr:
				for index := 1; index < len(node.Args); index++ {
					end := node.Args[index-1].End()
					start := node.Args[index].Pos()

					if line(start) <= line(end)+1 {
						continue
					}

					between := code[pos.Offset(end):pos.Offset(start)]

					if len(bytes.Trim(between, ", \t\r\n")) == 0 {
						styles[line(start)].gap = "compact"
					}
				}

			case *ast.CompositeLit:
				if open := line(node.Lbrace); open < line(node.Rbrace) {
					styles[open+1].skipBlank = true
				}

			case *ast.BlockStmt:
				// Leave the boundaries of a wrapped editor selection intact.
				open, close := line(node.Lbrace), line(node.Rbrace)

				if open < close &&
					pos.Offset(node.Lbrace) >= len(frame.prefix) {
					styles[open+1].skipBlank = true
					styles[close-1].skipBlank = true
				}

				list = node.List

			case *ast.CaseClause:
				styles[line(node.Colon)+1].skipBlank = true
				list = node.Body

			case *ast.CommClause:
				styles[line(node.Colon)+1].skipBlank = true
				list = node.Body
		}

		if body != nil && line(body.Lbrace) < line(body.Rbrace) {
			styles[line(body.Lbrace)+1].indentChange++
			styles[line(body.Rbrace)].indentChange--
		}

		for statementIndex := 1; statementIndex < len(list); statementIndex++ {
			prev, next := list[statementIndex-1], list[statementIndex]
			between := code[pos.Offset(prev.End()):pos.Offset(next.Pos())]

			if line(prev.End()) < line(next.Pos()) &&
				len(bytes.TrimSpace(between)) == 0 {
				styles[line(next.Pos())].gap = spacing(prev, next, gap, pos)
			}
		}
	}

	out := make([]byte, 0, len(code))
	depth, row := 0, 0
	indent := "\t"

	if indentSize > 0 {
		indent = strings.Repeat(" ", indentSize)
	}

	for text := range bytes.SplitAfterSeq(code, []byte("\n")) {
		row++

		if len(text) == 0 {
			break
		}

		style := styles[row]
		depth += style.indentChange

		if style.skipBlank && !style.verbatim && text[0] == '\n' {
			continue
		}

		if !style.verbatim && text[0] != '\n' {
			blank := bytes.HasSuffix(out, []byte("\n\n"))

			if style.gap == "blank" && !blank {
				out = append(out, '\n')
			}

			if style.gap == "compact" && blank {
				out = out[:len(out)-1]
			}

			if !bytes.HasPrefix(text, []byte("//line ")) {
				levels := depth

				if indentSize > 0 {
					for len(text) > 0 && text[0] == '\t' {
						levels++
						text = text[1:]
					}
				}

				for range levels {
					out = append(out, indent...)
				}
			}
		}

		out = append(out, text...)
	}

	return out
}

func wrappedChain(expression ast.Expr, positions *token.File) bool {
	split := false

	for count := 1; count <= chainLengthForWrapping; count++ {
		call, ok := expression.(*ast.CallExpr)

		if !ok {
			return false
		}

		selector := calledSelector(call)

		if selector == nil {
			return false
		}

		if positions.Line(selector.X.End()) !=
			positions.Line(selector.Sel.Pos()) {
			split = true
		}

		if split && count >= 2 {
			return true
		}

		expression = selector.X
	}

	return true
}

func needsSeparation(stmt ast.Stmt, positions *token.File) bool {
	var values []ast.Expr

	switch statement := stmt.(type) {
		case *ast.LabeledStmt:
			return needsSeparation(statement.Stmt, positions)

		case *ast.BlockStmt, *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt,
			*ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.SelectStmt:
			return true

		case *ast.AssignStmt:
			values = statement.Rhs

			for _, value := range values {
				if wrappedChain(value, positions) {
					return true
				}
			}

		case *ast.ExprStmt:
			if wrappedChain(statement.X, positions) {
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

func assignsMultilineLiteral(statement ast.Stmt, positions *token.File) bool {
	assignment, ok := statement.(*ast.AssignStmt)

	if !ok {
		return false
	}

	value := ast.Unparen(assignment.Rhs[len(assignment.Rhs)-1])

	if address, ok := value.(*ast.UnaryExpr); ok && address.Op == token.AND {
		value = ast.Unparen(address.X)
	}

	literal, ok := value.(*ast.CompositeLit)

	return ok && positions.PositionFor(literal.Lbrace, false).Line <
		positions.PositionFor(literal.Rbrace, false).Line
}

func spacing(prev, next ast.Stmt, gap string, positions *token.File) string {
	switch next.(type) {
		case *ast.CaseClause, *ast.CommClause, *ast.ReturnStmt:
			return "blank"
	}

	if needsSeparation(prev, positions) {
		return "blank"
	}

	if gap != "blank" && isErrorCheck(prev, next) {
		return gap
	}

	if assignsMultilineLiteral(prev, positions) ||
		needsSeparation(next, positions) {
		return "blank"
	}

	return ""
}

func isErrorCheck(prev, next ast.Stmt) bool {
	check, ok := next.(*ast.IfStmt)

	if !ok {
		return false
	}

	cond, ok := check.Cond.(*ast.BinaryExpr)

	if !ok || cond.Op != token.NEQ || !named(cond.X, "err") ||
		!named(cond.Y, "nil") {
		return false
	}

	if check.Init != nil {
		prev = check.Init
	}

	if assign, ok := prev.(*ast.AssignStmt); ok {
		for _, target := range assign.Lhs {
			if named(target, "err") {
				return true
			}
		}
	}

	return false
}

func named(expr ast.Expr, name string) bool {
	id, ok := expr.(*ast.Ident)

	return ok && id.Name == name
}
