package tool

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
)

func TestRuntimeToolsDoNotImportOSExec(t *testing.T) {
	assertNoOSExec(t, []string{"ps.go", "ps_grep.go", "ss.go", "ss_grep.go"})
}

func TestOnlyCommandExecImportsOSExec(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		if name == "commandexec.go" {
			continue
		}
		if importsOSExec(t, name) {
			t.Errorf("%s imports os/exec", name)
		}
	}
}

func TestExecutedNamesAreJournalctlOrSystemctl(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "Run" {
				return true
			}
			if len(call.Args) < 2 {
				return true
			}
			lit, ok := call.Args[1].(*ast.BasicLit)
			if !ok {
				t.Errorf("%s calls Run with a non-constant executable", name)
				return true
			}
			switch lit.Value {
			case `"journalctl"`, `"systemctl"`:
			default:
				t.Errorf("%s executes %s", name, lit.Value)
			}
			return true
		})
	}
}

func assertNoOSExec(t *testing.T, files []string) {
	t.Helper()
	for _, name := range files {
		if importsOSExec(t, name) {
			t.Errorf("%s imports os/exec", name)
		}
	}
}

func importsOSExec(t *testing.T, name string) bool {
	t.Helper()
	src, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, name, src, parser.ImportsOnly)
	if err != nil {
		t.Fatal(err)
	}
	for _, imp := range file.Imports {
		if strings.Trim(imp.Path.Value, `"`) == "os/exec" {
			return true
		}
	}
	return false
}
