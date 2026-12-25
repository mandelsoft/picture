package library_test

import (
	"os"
	"testing"

	"github.com/mandelsoft/picture/pkg/frontends/composer"
	"github.com/mandelsoft/picture/pkg/library"
	"github.com/mandelsoft/picture/pkg/renderer"
	"github.com/mandelsoft/picture/pkg/spec"
)

func TestCloud(t *testing.T) {
	d := composer.New().Background("white")
	library.Cloud(d, "net").Label("Internet").Left(0.5).Right(1).Peak("70%")
	g := d.Group("g")
	g.Append(library.NewCloud(d, "small").W(60).H(30).Look(d.Style("gold").Fill("gold")).At(d.Pt("net.s - (0;60)")))
	d.ArrowLine().From(d.Pt("g.small.*")).To(d.Pt("net.*"))
	got, err := d.Render()
	if err != nil {
		t.Fatal(err)
	}

	doc, err := spec.Parse([]byte(`
background: white
include: [cloud]
styles:
  gold: {fill: gold}
elements:
  - {name: net, type: cloud, params: {label: Internet, left: 0.5, right: 1, peak: 70%}}
  - {name: g, elements: [{name: small, type: cloud, params: {w: 60, h: 30, look: gold}, at: net.s - (0;60)}]}
  - {type: arrow, from: g.small.*, to: net.*}
`))
	if err != nil {
		t.Fatal(err)
	}
	exp, err := renderer.Render(doc)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(exp) {
		os.WriteFile("got.svg", got, 0o644)
		t.Fatalf("the composed picture differs from the description")
	}
	y, _ := d.YAML()
	if n := countInclude(string(y)); n != 1 {
		t.Fatalf("cloud included %d times:\n%s", n, y)
	}
}

func countInclude(s string) int {
	n := 0
	for i := 0; i+5 <= len(s); i++ {
		if s[i:i+5] == "cloud" && i > 0 && s[i-1] == '[' {
			n++
		}
	}
	return n
}
