package gunim

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// Text outside the text package starts from [Frame.TextStyle], so its lines round at the frame's scale: no code
// sets a text.Style out by hand, where a missed Scale would step its lines unlike every other widget's. The
// functions in shapeOnly build a style only to shape one line, which the scale leaves as it is, and have no frame.
func TestTextStylesStartFromTheFrame(t *testing.T) {
	shapeOnly := map[string]bool{"widget/textcache.go shape": true, "widget/textcache.go lineStyle": true,
		"widget/menu.go captionLookIn": true}
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path == "text" || path != "." && strings.HasPrefix(d.Name(), ".") || d.Name() == "testdata" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") || path == "textstyle.go" {
			return nil
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if ok && shapeOnly[filepath.ToSlash(path)+" "+fn.Name.Name] {
				continue
			}
			ast.Inspect(decl, func(n ast.Node) bool {
				lit, ok := n.(*ast.CompositeLit)
				if !ok {
					return true
				}
				if sel, ok := lit.Type.(*ast.SelectorExpr); ok && sel.Sel.Name == "Style" {
					if pkg, ok := sel.X.(*ast.Ident); ok && pkg.Name == "text" {
						t.Errorf("%s sets a text.Style out by hand; start from Frame.TextStyle", fset.Position(lit.Pos()))
					}
				}
				return true
			})
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
