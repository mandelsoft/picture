package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestExamplesInDocs checks that every example is shown in the
// documentation: the examples of the picture (examples, examples/elements,
// examples/lib) in the main README (docsrc/README.md), the examples written
// in PIC by hand (examples/pic) in one of the documents of docsrc.
func TestExamplesInDocs(t *testing.T) {
	root := filepath.Join("..", "..")
	readme, err := os.ReadFile(filepath.Join(root, "docsrc", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	main := string(readme)
	for _, dir := range []string{"examples", "examples/elements", "examples/lib"} {
		files, err := filepath.Glob(filepath.Join(root, dir, "*.yaml"))
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range files {
			base := dir + "/" + strings.TrimSuffix(filepath.Base(f), ".yaml")
			if !strings.Contains(main, base+".png") && !strings.Contains(main, base+".svg") && !strings.Contains(main, base+".yaml") {
				t.Errorf("the example %s.yaml is not shown in docsrc/README.md", base)
			}
		}
	}

	var all strings.Builder
	err = filepath.WalkDir(filepath.Join(root, "docsrc"), func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".md") {
			return err
		}
		data, err := os.ReadFile(p)
		all.Write(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob(filepath.Join(root, "examples", "pic", "*.pic"))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if !strings.Contains(all.String(), "pic/"+filepath.Base(f)) {
			t.Errorf("the example examples/pic/%s is not mentioned in the documentation (docsrc)", filepath.Base(f))
		}
	}
}
