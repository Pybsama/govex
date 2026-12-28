package vex

import (
	"strings"
	"testing"

	"github.com/govex-go/govex/internal/diag"
	"github.com/govex-go/govex/internal/parser"
)

func TestLintNamedImports(t *testing.T) {
	for _, tc := range []struct {
		name, imports, view string
		code, symbol        string
		line                int
	}{
		{"unused", `from "ui" use { Button }`, `<div>Button</div>`, "W041", "Button", 2},
		{"partial", `from "ui" use { Button, Alert }`, `<Alert />`, "W041", "Button", 2},
		{"duplicate", `from "ui" use { Alert }
from "ui" use { Alert }`, `<Alert />`, "W042", "Alert", 3},
		{"same list", `from "ui" use { Alert, Alert }`, `<Alert />`, "W042", "Alert", 2},
		{"unused alias", `from "ui" use { Alert as Notice }`, `<div />`, "W041", "Notice", 2},
		{"aliases", `from "ui" use { Alert as A, Alert as B }`, `<div><A />@go(if true { <B /> })</div>`, "", "", 0},
		{"other imports", `from "ui" use ui
from "css" use "app.css"
from "widgets" export { Button }`, `<div />`, "", "", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := "mod app\n" + tc.imports + "\nexport component App() { return " + tc.view + " }\n"
			f, err := parser.Parse(src)
			if err != nil {
				t.Fatal(err)
			}
			got := Lint(f, Options{SourceFile: "App.gox"})
			if tc.code == "" {
				if len(got) != 0 {
					t.Fatalf("unexpected warnings: %v", got)
				}
				return
			}
			if len(got) != 1 || got[0].Severity != diag.Warning || got[0].Code != tc.code || got[0].File != "App.gox" || got[0].Line != tc.line || !strings.Contains(got[0].Message, tc.symbol) {
				t.Fatalf("want %s for %s on line %d, got %v", tc.code, tc.symbol, tc.line, got)
			}
		})
	}
}

func TestLintNamedImportsInEarlyReturnsAndRoutes(t *testing.T) {
	for _, src := range []string{
		`mod app
from "ui" use { Empty }
export component App() {
    if true { return <Empty /> }
    return <div />
}`,
		`mod __app__
from "layouts" use { Root, Shell }
from "pages" use { Home, NotFound }
routes {
    layout Root
    layout Shell {
        "/" -> Home
        _ -> NotFound
    }
}`,
	} {
		f, err := parser.Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		if got := Lint(f, DefaultOptions()); len(got) != 0 {
			t.Fatalf("unexpected warnings: %v", got)
		}
	}
}
