package ggwd_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// Check ggwd in isolation even when a developer's go.work includes a renderer.
// Scan source as well, since go list on one platform misses files selected by
// other build tags, including remote tests.
func TestNoGGFXDependency(t *testing.T) {
	const module = "github.com/ironpark/ggfx"
	forbidden := func(path string) bool { return path == module || strings.HasPrefix(path, module+"/") }
	cmd := exec.Command("go", "list", "-m", "-f", "{{.Path}} {{with .Replace}}{{.Path}}{{end}}", "all")
	cmd.Env = append(os.Environ(), "GOWORK=off")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go list -m: %v\n%s", err, out)
	}
	for name := range strings.FieldsSeq(string(out)) {
		if forbidden(name) {
			t.Errorf("ggwd module graph includes %s", name)
		}
	}

	fset := token.NewFileSet()
	err = filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" || d.Name() == "vendor" {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) != ".go" {
			return nil
		}
		f, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, spec := range f.Imports {
			name, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			if forbidden(name) {
				t.Errorf("%s imports %s", fset.Position(spec.Pos()), name)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
