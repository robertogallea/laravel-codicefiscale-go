package laravelcf_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// Every Go code block of the adapter README and of the agent skill must be the
// body of an Example function, optionally under the import lines it uses, so
// that `go test` compiles it and, where it has an // Output: comment, runs it.
// The skill may also use the core's examples.
func TestEveryDocGoBlockIsAnExampleFunction(t *testing.T) {
	adapter := exampleBodies(t, "example_test.go")
	core := exampleBodies(t, filepath.Join("codicefiscale", "example_test.go"))

	for _, doc := range []struct {
		file     string
		examples []*examples
		wantGo   bool
	}{
		{"ADAPTER.md", []*examples{adapter}, true},
		{filepath.Join("skills", "using-laravel-codicefiscale", "SKILL.md"), []*examples{adapter, core}, true},
		// The root README is an overview, with no Go code.
		{"README.md", nil, false},
	} {
		blocks := goBlocks(t, doc.file)
		if doc.wantGo && len(blocks) == 0 {
			t.Errorf("%s has no Go code block", doc.file)
		}
		if !doc.wantGo && len(blocks) != 0 {
			t.Errorf("%s is an overview and has Go code blocks", doc.file)
		}
		for _, block := range blocks {
			if !matchesAnExample(block, doc.examples) {
				t.Errorf("a Go block of %s is not the body of an Example function:\n%s", doc.file, block)
			}
		}
	}
}

// exampleBodies returns the dedented body of every Example function of file,
// and the import lines of the file.
func exampleBodies(t testing.TB, file string) *examples {
	t.Helper()
	src, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	parsed, err := parser.ParseFile(fset, file, src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	out := &examples{imports: map[string]bool{}}
	for _, spec := range parsed.Imports {
		out.imports[string(src[fset.Position(spec.Pos()).Offset:fset.Position(spec.End()).Offset])] = true
	}
	for _, decl := range parsed.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || !strings.HasPrefix(fn.Name.Name, "Example") || fn.Body == nil {
			continue
		}
		body := string(src[fset.Position(fn.Body.Lbrace).Offset+1 : fset.Position(fn.Body.Rbrace).Offset])
		out.bodies = append(out.bodies, normalize(body, true))
	}
	return out
}

type examples struct {
	bodies  []string
	imports map[string]bool
}

func goBlocks(t testing.TB, file string) []string {
	t.Helper()
	text, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var blocks []string
	for _, m := range regexp.MustCompile("(?s)```go\n(.*?)```").FindAllStringSubmatch(string(text), -1) {
		blocks = append(blocks, m[1])
	}
	return blocks
}

var importHeader = regexp.MustCompile(`(?s)^import (\((.*?)\)|("[^"]*"))\n`)

func matchesAnExample(block string, sets []*examples) bool {
	block = normalize(block, false)
	var header []string
	if m := importHeader.FindStringSubmatch(block); m != nil {
		for _, line := range strings.Split(m[2]+m[3], "\n") {
			if line = strings.TrimSpace(line); line != "" {
				header = append(header, line)
			}
		}
		block = normalize(block[len(m[0]):], false)
	}
	for _, ex := range sets {
		if !slices.Contains(ex.bodies, block) {
			continue
		}
		// The imports shown must be imports of the file the example is in.
		if !slices.ContainsFunc(header, func(line string) bool { return !ex.imports[line] }) {
			return true
		}
	}
	return false
}

// normalize removes blank lines at either end and trailing spaces, and, for a
// function body (indented one level), that indentation.
func normalize(code string, indented bool) string {
	lines := strings.Split(strings.Trim(code, "\n"), "\n")
	for i, line := range lines {
		if indented {
			line = strings.TrimPrefix(line, "\t")
		}
		lines[i] = strings.TrimRight(line, " \t")
	}
	return strings.Trim(strings.Join(lines, "\n"), "\n")
}
