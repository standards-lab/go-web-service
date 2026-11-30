package roottest

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

// Dir returns the module's root, the directory of the go.mod nearest the
// working directory, as `go test` runs a package's tests in their own
// directory. files are slash-separated paths under the root; one that isn't
// there fails the test, as does a working directory under no go.mod.
func Dir(t testing.TB, files ...string) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	root := wd
	for {
		_, err := os.Stat(filepath.Join(root, "go.mod"))
		if err == nil {
			break
		}
		if !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("roottest: %v", err)
		}
		parent := filepath.Dir(root)
		if parent == root {
			t.Fatalf("roottest: no go.mod at or above %s", wd)
		}
		root = parent
	}
	for _, f := range files {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(f))); err != nil {
			t.Fatalf("roottest: %v", err)
		}
	}
	return root
}
