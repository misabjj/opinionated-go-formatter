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
		// Like gofmt on stdin, accept a fragment when it is a valid statement or declaration.
		return format.Source(src)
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

type insertion struct {
	offset int
	text   string
}

// Insert line breaks before go/format computes indentation and field alignment.
func expand(src []byte, pos *token.File, file *ast.File) []byte {
	var edits []insertion

	add := func(at token.Pos, text string) {
		edits = append(edits, insertion{pos.Offset(at), text})
	}

	for n := range ast.Preorder(file) {
		switch n := n.(type) {
			case *ast.FuncLit:
				b := n.Body
				if len(b.List) > 0 && pos.Line(b.Lbrace) == pos.Line(b.Rbrace) {
					add(b.Lbrace+1, "\n")
					add(b.Rbrace, "\n")
				}
			case *ast.CompositeLit:
				if !expandable(n) {
					continue
				}

				prev := n.Lbrace + 1
				for _, el := range n.Elts {
					between := src[pos.Offset(prev):pos.Offset(el.Pos())]
					if !bytes.ContainsAny(between, "/\n") {
						add(el.Pos(), "\n")
					}

					prev = el.End()
				}
				tail := src[pos.Offset(prev):pos.Offset(n.Rbrace)]
				if !bytes.ContainsAny(tail, "/\n") {
					if !bytes.Contains(tail, []byte(",")) {
						add(n.Rbrace, ",\n")
					} else {
						add(n.Rbrace, "\n")
					}
				}
		}
	}
	if len(edits) == 0 {
		return src
	}

	slices.SortFunc(edits, func(a, b insertion) int {
		return a.offset - b.offset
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

func expandable(lit *ast.CompositeLit) bool {
	if len(lit.Elts) == 0 {
		return false
	}

	switch lit.Type.(type) {
		case *ast.MapType:
			return true
		case *ast.Ident, *ast.SelectorExpr, *ast.IndexExpr, *ast.IndexListExpr, *ast.StructType:
			for _, el := range lit.Elts {
				field, ok := el.(*ast.KeyValueExpr)
				if !ok {
					return false
				}

				if _, ok := field.Key.(*ast.Ident); !ok {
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
	line := func(p token.Pos) int {
		return pos.PositionFor(p, false).Line
	}

	styles := make([]lineStyle, pos.LineCount()+2)

	protect := func(n ast.Node) {
		for i := line(n.Pos()) + 1; i <= line(n.End()); i++ {
			styles[i].verbatim = true
		}
	}

	for _, group := range file.Comments {
		for _, c := range group.List {
			protect(c)
		}
	}
	for n := range ast.Preorder(file) {
		var list []ast.Stmt
		var body *ast.BlockStmt
		switch n := n.(type) {
			case *ast.BasicLit:
				if n.Kind == token.STRING {
					protect(n)
				}
			case *ast.SwitchStmt:
				body = n.Body
			case *ast.TypeSwitchStmt:
				body = n.Body
			case *ast.BlockStmt:
				list = n.List
			case *ast.CaseClause:
				styles[line(n.Pos())].gap = "compact"
				list = n.Body
			case *ast.CommClause:
				list = n.Body
		}
		if body != nil && line(body.Lbrace) < line(body.Rbrace) {
			styles[line(body.Lbrace)+1].indentChange++
			styles[line(body.Rbrace)].indentChange--
		}

		for i := 1; i < len(list); i++ {
			prev, next := list[i-1], list[i]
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

func callback(stmt ast.Stmt) bool {
	var values []ast.Expr
	switch s := stmt.(type) {
		case *ast.AssignStmt:
			values = s.Rhs
		case *ast.ExprStmt:
			if call, ok := s.X.(*ast.CallExpr); ok {
				values = call.Args
			}
	}
	for _, v := range values {
		if _, ok := v.(*ast.FuncLit); ok {
			return true
		}
	}

	return false
}

func spacing(prev, next ast.Stmt, gap string) string {
	_, guard := prev.(*ast.IfStmt)
	_, ret := next.(*ast.ReturnStmt)
	if guard || ret || callback(prev) || callback(next) {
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
		for _, v := range assign.Lhs {
			if named(v, "err") {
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
