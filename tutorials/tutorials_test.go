// Package tutorials holds the programs of the tutorials of the site, one in
// each directory. ::program shows the code and the output of one on a page
// (docs/CONTENT.md). The test runs each program and compares what it prints
// with its expected.txt.
package tutorials

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestTutorials(t *testing.T) {
	t.Parallel()
	dirs, err := filepath.Glob(filepath.Join("*", "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	if len(dirs) == 0 {
		t.Fatal("no tutorial")
	}
	bin := t.TempDir()
	for _, f := range dirs {
		dir := filepath.Dir(f)
		t.Run(dir, func(t *testing.T) {
			t.Parallel()
			want, err := os.ReadFile(filepath.Join(dir, "expected.txt"))
			if err != nil {
				t.Fatalf("reading the expected output: %v", err)
			}
			exe := filepath.Join(bin, dir)
			if out, err := exec.CommandContext(t.Context(), "go", "build", "-o", exe, "./"+dir).CombinedOutput(); err != nil {
				t.Fatalf("building: %v: %s", err, out)
			}
			got, err := exec.CommandContext(t.Context(), exe).Output()
			if err != nil {
				t.Fatalf("running: %v", err)
			}
			if !bytes.Equal(got, want) {
				t.Errorf("the program printed\n%s\nand %s/expected.txt holds\n%s", got, dir, want)
			}
		})
	}
}
