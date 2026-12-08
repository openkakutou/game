package gl

import (
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"testing"
)

// declared lists the top-level names of one file: its consts, vars and funcs.
func declared(t *testing.T, file string) []string {
	t.Helper()
	parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, decl := range parsed.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			names = append(names, d.Name.Name)
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				value, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for _, name := range value.Names {
					names = append(names, name.Name)
				}
			}
		}
	}
	slices.Sort(names)
	return names
}

// TestDialectsDeclareTheSameNames: a symbol added to one dialect only builds
// on the machine that has it and breaks the other platform's build.
func TestDialectsDeclareTheSameNames(t *testing.T) {
	desktop := declared(t, "gl_desktop.go")
	gles := declared(t, "gl_gles.go")
	if len(desktop) == 0 {
		t.Fatal("gl_desktop.go declares nothing")
	}
	for _, name := range desktop {
		if !slices.Contains(gles, name) {
			t.Errorf("%s is declared by gl_desktop.go but not by gl_gles.go", name)
		}
	}
	for _, name := range gles {
		if !slices.Contains(desktop, name) {
			t.Errorf("%s is declared by gl_gles.go but not by gl_desktop.go", name)
		}
	}
}
