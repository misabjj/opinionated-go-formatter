package main

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/token"
	"strings"
)

type sourceFrame struct {
	prefix, suffix string
}

func (frame sourceFrame) wrap(code []byte) []byte {
	if frame.prefix == "" {
		return code
	}

	return []byte(frame.prefix + string(code) + frame.suffix)
}

func (frame sourceFrame) content(code []byte) []byte {
	return code[len(frame.prefix) : len(code)-len(frame.suffix)]
}

// Measure the final layout, including case indentation and aligned fields.
// An outer break can make a nested call fit without any further changes.
func (options formatOptions) formatExpanded(
	source []byte,
	gap string,
	frame sourceFrame,
) ([]byte, error) {
	for {
		formatted, err := format.Source(source)

		if err != nil {
			return nil, err
		}

		wrapped := frame.wrap(formatted)
		positions, file, err := parse(wrapped)

		if err != nil {
			return nil, err
		}

		code := frame.layout(wrapped, positions, file, gap, options.indentSize)
		content := frame.content(code)
		long := options.longLines(code)

		if len(long) == 0 {
			return content, nil
		}

		if !bytes.Equal(code, wrapped) {
			positions, file, err = parse(code)

			if err != nil {
				return nil, err
			}
		}

		plan := widthPlan{
			formatOptions: options,
			code:          code,
			positions:     positions,
			long:          long,
		}
		plan.wrapLines(file)

		if len(plan.edits) == 0 {
			return content, nil
		}

		next := frame.content(applyInsertions(code, plan.edits))

		if bytes.Equal(next, source) {
			return content, nil
		}

		source = next
	}
}

func columns(text []byte) int {
	width := 0

	for _, character := range string(text) {
		width = nextColumn(width, character)
	}

	return width
}

func nextColumn(width int, character rune) int {
	if character == '\t' {
		return width + defaultTabWidth - width%defaultTabWidth
	}

	return width + 1
}

func (options formatOptions) longLines(code []byte) map[int]bool {
	var long map[int]bool
	row := 0

	for line := range bytes.SplitSeq(code, []byte("\n")) {
		row++

		if len(line) > options.maxWidth/defaultTabWidth &&
			columns(line) > options.maxWidth {
			if long == nil {
				long = make(map[int]bool)
			}

			long[row] = true
		}
	}

	return long
}

type widthPlan struct {
	formatOptions
	code      []byte
	positions *token.File
	long      map[int]bool
	edits     []insertion
}

func (plan *widthPlan) row(position token.Pos) int {
	return plan.positions.PositionFor(position, false).Line
}

func (plan *widthPlan) between(start, end token.Pos) []byte {
	return plan.code[plan.positions.Offset(start):plan.positions.Offset(end)]
}

func (plan *widthPlan) insert(position token.Pos, text string) {
	plan.edits = append(
		plan.edits,
		insertion{plan.positions.Offset(position), text},
	)
	delete(plan.long, plan.row(position))
}

func (plan *widthPlan) wrapLines(file *ast.File) {
	// Leave trailing comments alone when the code itself fits.
	for _, group := range file.Comments {
		for _, comment := range group.List {
			row := plan.row(comment.Pos())

			if plan.long[row] && strings.HasPrefix(comment.Text, "//") {
				start := plan.positions.LineStart(row)
				prefix := plan.between(start, comment.Pos())

				if columns(bytes.TrimRight(prefix, " \t")) <= plan.maxWidth {
					delete(plan.long, row)
				}
			}
		}
	}

	var assignments []*ast.AssignStmt

	for node := range ast.Preorder(file) {
		if len(plan.long) == 0 {
			return
		}

		switch node := node.(type) {
			case *ast.CallExpr:
				plan.wrapChain(node)
				wrapList(
					plan,
					node.Lparen,
					node.Rparen,
					node.Args,
					node.Ellipsis,
				)

				for _, argument := range node.Args {
					plan.wrapString(argument)
				}

			case *ast.CompositeLit:
				wrapList(plan, node.Lbrace, node.Rbrace, node.Elts, token.NoPos)

			case *ast.FuncType:
				plan.fields(node.Params)
				plan.fields(node.Results)
				plan.fields(node.TypeParams)

			case *ast.TypeSpec:
				plan.fields(node.TypeParams)

			case *ast.KeyValueExpr:
				plan.wrapString(node.Value)

			case *ast.BinaryExpr:
				plan.wrapBinary(node)

			case *ast.CaseClause:
				plan.splitExpressions(node.List)

			case *ast.ReturnStmt:
				plan.splitExpressions(node.Results)

			case *ast.AssignStmt:
				plan.splitExpressions(node.Rhs)

				if plan.long[plan.row(node.TokPos)] {
					assignments = append(assignments, node)
				}

			case *ast.ValueSpec:
				plan.splitExpressions(node.Values)
		}
	}

	// Prefer a break within the expression over one after the assignment.
	for _, assignment := range assignments {
		row := plan.row(assignment.TokPos)
		value := assignment.Rhs[0]

		if !plan.long[row] || row != plan.row(value.Pos()) {
			continue
		}

		if _, literal := value.(*ast.BasicLit); !literal {
			plan.insert(value.Pos(), "\n")
		}
	}
}

func (plan *widthPlan) fields(fields *ast.FieldList) {
	if fields != nil {
		wrapList(plan, fields.Opening, fields.Closing, fields.List, token.NoPos)
	}
}

func (plan *widthPlan) splitExpressions(values []ast.Expr) {
	if len(values) == 1 {
		plan.wrapString(values[0])
	}

	splitRow := 0

	for index := 1; index < len(values); index++ {
		start := values[index].Pos()
		row := plan.row(start)

		if row != splitRow && !plan.long[row] {
			continue
		}

		if row == plan.row(values[index-1].End()) {
			plan.insert(start, "\n")
			splitRow = row
		}
	}
}

func (plan *widthPlan) wrapBinary(binary *ast.BinaryExpr) {
	row := plan.row(binary.OpPos)

	if !plan.long[row] || row != plan.row(binary.Y.Pos()) {
		return
	}

	end := binary.OpPos + token.Pos(len(binary.Op.String()))

	if len(bytes.TrimSpace(plan.between(end, binary.Y.Pos()))) == 0 {
		plan.insert(binary.Y.Pos(), "\n")
	}
}

// Split only at literal spaces so escapes and UTF-8 stay intact.
func (plan *widthPlan) wrapString(value ast.Expr) {
	literal, ok := value.(*ast.BasicLit)

	if !ok || literal.Kind != token.STRING || literal.Value[0] != '"' {
		return
	}

	row := plan.row(literal.Pos())

	if !plan.long[row] {
		return
	}

	prefix := plan.between(plan.positions.LineStart(row), literal.Pos())
	indent := len(prefix) - len(bytes.TrimLeft(prefix, " \t"))
	width := columns(prefix) + 1
	step := plan.indentSize

	if step == 0 {
		step = defaultTabWidth
	}

	continuation := columns(prefix[:indent]) + step + 1
	text := literal.Value[1 : len(literal.Value)-1]

	for start := 0; start < len(text); {
		lastSpace := -1

		for offset, character := range text[start:] {
			width = nextColumn(width, character)

			if width+3 > plan.maxWidth { // Closing quote, space and plus.
				break
			}

			if character == ' ' {
				lastSpace = start + offset + 1
			}
		}

		if width+3 <= plan.maxWidth || lastSpace <= start ||
			lastSpace == len(text) {
			return
		}

		plan.insert(literal.Pos()+1+token.Pos(lastSpace), "\" +\n\"")
		width = continuation
		start = lastSpace
	}
}

// Break a short chain before splitting its arguments.
func (plan *widthPlan) wrapChain(call *ast.CallExpr) {
	outer := calledSelector(call)

	if outer == nil || !plan.long[plan.row(outer.Sel.Pos())] {
		return
	}

	receiver, ok := outer.X.(*ast.CallExpr)

	if !ok {
		return
	}

	inner := calledSelector(receiver)

	if inner == nil {
		return
	}

	for _, selector := range []*ast.SelectorExpr{inner, outer} {
		between := plan.between(selector.X.End(), selector.Sel.Pos())

		if !bytes.ContainsAny(between, "/\n") {
			plan.insert(selector.Sel.Pos(), "\n")
		}
	}
}

func wrapList[Element ast.Node](
	plan *widthPlan,
	open, close token.Pos,
	elements []Element,
	ellipsis token.Pos,
) {
	if len(elements) == 0 || !open.IsValid() || !close.IsValid() {
		return
	}

	previous := open
	needed := false

	for _, element := range elements {
		row := plan.row(element.Pos())

		if plan.long[row] && row == plan.row(previous) {
			needed = true
		}

		previous = element.End()
	}

	if ellipsis.IsValid() {
		previous = ellipsis + 3
	}

	sameLine := plan.row(previous) == plan.row(close)

	if !needed && !(sameLine && plan.long[plan.row(close)]) {
		return
	}

	tail := plan.between(previous, close)

	if bytes.ContainsAny(tail, "/") && !bytes.Contains(tail, []byte("\n")) {
		return
	}

	last := open

	for _, element := range elements {
		if plan.row(last) == plan.row(element.Pos()) {
			plan.insert(element.Pos(), "\n")
		}

		last = element.End()
	}

	if sameLine {
		if bytes.Contains(tail, []byte(",")) {
			plan.insert(close, "\n")
		} else {
			plan.insert(previous, ",\n")
		}
	}
}
