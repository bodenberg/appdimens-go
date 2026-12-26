package appdimens_test

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"regexp"
	"strings"
	"testing"
)

var (
	goBlock    = regexp.MustCompile("(?s)```go\n(.*?)```")
	importLine = regexp.MustCompile(`(?m)^import .*\n`)
	topLevel   = regexp.MustCompile(`(?m)^func `)
)

// The Go code in the documentation must compile. Unused variables are fine there.
func TestDocsCompile(t *testing.T) {
	const prelude = `package docs; import ("fmt"; "log"; "github.com/bodenberg/appdimens-go"; "github.com/bodenberg/appdimens-go/custom")
var d = appdimens.New(appdimens.Metrics{Width: 411, Height: 914})
`
	files := token.NewFileSet()
	packages := importer.ForCompiler(files, "source", nil)
	for _, name := range []string{"README.md", "docs/CUSTOM.md", "docs/INTEGRATIONS.md"} {
		text, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		blocks := goBlock.FindAllStringSubmatch(strings.ReplaceAll(string(text), "\r\n", "\n"), -1)
		if len(blocks) == 0 {
			t.Errorf("%s has no Go code", name)
		}
		for _, block := range blocks {
			code := importLine.ReplaceAllString(block[1], "")
			if !topLevel.MatchString(code) {
				code = "func _() {\n" + code + "\n}"
			}
			file, err := parser.ParseFile(files, "example.go", prelude+code, 0)
			if err != nil {
				t.Errorf("%s: %v\n%s", name, err, code)
				continue
			}
			config := types.Config{Importer: packages, Error: func(err error) {
				if e, ok := err.(types.Error); !ok || !e.Soft {
					t.Errorf("%s: %v\n%s", name, err, code)
				}
			}}
			config.Check("docs", files, []*ast.File{file}, nil) // Error receives the errors
		}
	}
}

// Every link to a file of the repository must have its file.
func TestDocsLinks(t *testing.T) {
	link := regexp.MustCompile(`\]\(([^)#:]+)(#[^)]*)?\)`)
	for _, name := range []string{"README.md", "CONTRIBUTING.md", "LLMS.txt", "docs/CUSTOM.md", "docs/INTEGRATIONS.md", "docs/PUBLISHING.md"} {
		text, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		folder := name[:strings.LastIndex(name, "/")+1]
		for _, found := range link.FindAllStringSubmatch(string(text), -1) {
			if _, err := os.Stat(folder + found[1]); err != nil {
				t.Errorf("%s: %v", name, err)
			}
		}
	}
}
