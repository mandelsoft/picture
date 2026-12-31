package gogen

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

const pipeline = `# A pipeline
vars: {color: gold}
include: [std/k8s]
background: white
styles:
  step: {fill: "${color}"}
elements:
  - {name: a, type: box, style: step}
  - {type: k8s, at: a.e + (20;0)}
`

func TestComponent(t *testing.T) {
	code, err := Component([]byte(pipeline), ComponentOptions{Package: "diagrams", Name: "my-pipe", Outline: "a"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "pipe.go", code, 0); err != nil {
		t.Fatalf("%s\n%s", err, code)
	}
	for _, s := range []string{
		"package diagrams", `const ComponentMyPipe = "my-pipe"`, "func DefineMyPipe(d *composer.Document)",
		"if d.HasComponent(ComponentMyPipe)", `d.Include("std/k8s")`, `c1.Param("color", "", "gold")`,
		`c1.Description("A pipeline")`, `c1.Set(composer.FieldOutline, "a")`, `c1.Typed("k8s")`,
		"func MyPipe(d *composer.Document, name ...string) *MyPipeInstance",
		"func (i *MyPipeInstance) Color(v any) *MyPipeInstance",
	} {
		if !strings.Contains(string(code), s) {
			t.Errorf("missing %q in\n%s", s, code)
		}
	}
	if strings.Contains(string(code), "Background") {
		t.Errorf("background is part of the component:\n%s", code)
	}
}

func TestComponentErrors(t *testing.T) {
	for src, msg := range map[string]string{
		"defaults: {fill: red}\nelements: []\n":                         "defaults cannot be part of a component",
		"components: {pipe: {elements: []}}\nelements: [{type: box}]\n": `defines a component "pipe" itself`,
	} {
		_, err := Component([]byte(src), ComponentOptions{Package: "p", Name: "pipe"})
		if err == nil || !strings.Contains(err.Error(), msg) {
			t.Errorf("%q: error %v, expected %q", src, err, msg)
		}
	}
	if _, err := Component([]byte("elements: []\n"), ComponentOptions{Package: "1x", Name: "pipe"}); err == nil {
		t.Errorf("invalid package name accepted")
	}
}

const shapesDesc = `# Shapes
styles:
  look: {fill: gold}
components:
  badge:
    description: a badge
    params:
      label: {type: string, default: "", description: the label}
    elements: [{type: circle, style: look, text: "${label}"}]
  tag:
    params: {text: x}
    elements: [{type: box, text: "${text}"}]
`

func TestComponents(t *testing.T) {
	code, err := Component([]byte(shapesDesc), ComponentOptions{Package: "shapes", Name: "shapes"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "shapes.go", code, 0); err != nil {
		t.Fatalf("%s\n%s", err, code)
	}
	for _, s := range []string{
		"func DefineShapes(d *composer.Document)", `if d.HasComponent("badge")`, `d.Style("look")`,
		`d.Component("badge")`, `d.Component("tag")`,
		"// BadgeInstance is an instance of the component badge: a badge.",
		"func Badge(d *composer.Document, name ...string) *BadgeInstance", "// Label sets the label.",
		"func NewTag(d *composer.Document, name ...string) *TagInstance", "func (i *TagInstance) Text(v any) *TagInstance",
	} {
		if !strings.Contains(string(code), s) {
			t.Errorf("missing %q in\n%s", s, code)
		}
	}
	if _, err := Component([]byte(shapesDesc), ComponentOptions{Package: "shapes", Name: "shapes", Outline: "x"}); err == nil {
		t.Errorf("outline accepted for components")
	}
}
