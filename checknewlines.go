package main

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
)

var check = map[string]bool{
	"fmt.Printf": true,
	// "fmt.Sprintf": true,
	"fmt.Fprintf": true,
}

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}

			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}

			obj := pass.TypesInfo.Uses[sel.Sel]

			funcObj, ok := obj.(*types.Func)
			if !ok || funcObj.Pkg() == nil {
				return true
			}

			fullName := funcObj.Pkg().Path() + "." + funcObj.Name()
			if !check[fullName] {
				return true
			}

			formatArgIndex := 0
			if funcObj.Name() == "Fprintf" {
				formatArgIndex = 1
			}

			if len(call.Args) <= formatArgIndex {
				return true
			}

			formatArg := call.Args[formatArgIndex]

			basicLit, ok := formatArg.(*ast.BasicLit)
			if !ok || basicLit.Kind != token.STRING {
				return true
			}

			val := pass.TypesInfo.Types[formatArg].Value
			if val == nil {
				return true
			}

			str := constant.StringVal(val)

			hasNewline := strings.ContainsRune(str, '\n') || strings.Contains(str, "\n")

			if directive(pass, call, linterName, "nolint") {
				return true
			}

			if hasNewline && !warnIfMissing {
				pass.Reportf(formatArg.Pos(), "format string contains \\n")
				return true
			}

			if !hasNewline && warnIfMissing {
				pass.Reportf(formatArg.Pos(), "format string is missing \\n")
			}

			return true
		})
	}

	return nil, nil //nolint:nilnil // wontfix
}

func directive(pass *analysis.Pass, node ast.Node, linterName, directive string) bool {
	for _, cg := range pass.Files {
		for _, group := range cg.Comments {
			for _, comment := range group.List {
				if strings.Contains(comment.Text, directive) &&
					strings.Contains(comment.Text, linterName) {
					if group.Pos() <= node.Pos() && node.Pos() <= group.End()+3 {
						return true
					}
				}
			}
		}
	}

	return false
}
