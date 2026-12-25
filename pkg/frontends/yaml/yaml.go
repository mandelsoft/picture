// Package yaml is the YAML frontend: it reads picture descriptions in
// their YAML representation into the model (package spec), writes the YAML
// representation and renders YAML descriptions with package renderer. See
// the main README for the format.
package yaml

import (
	"bytes"

	yamlv3 "go.yaml.in/yaml/v3"

	"github.com/mandelsoft/picture/pkg/renderer"
	"github.com/mandelsoft/picture/pkg/spec"
)

// Extension is the file extension of the format.
const Extension = ".yaml"

// Parse parses a YAML description into the model.
func Parse(data []byte) (*spec.Document, error) { return spec.Parse(data) }

// ParseNode parses the YAML node of a description (the mapping of the
// document) into the model.
func ParseNode(n *yamlv3.Node) (*spec.Document, error) { return spec.ParseNode(n) }

// Node returns the YAML node of a description text (the mapping of the
// document).
func Node(data []byte) (*yamlv3.Node, error) {
	var doc yamlv3.Node
	if err := yamlv3.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	if doc.Kind == yamlv3.DocumentNode && len(doc.Content) > 0 {
		return doc.Content[0], nil
	}
	return &doc, nil
}

// Encode returns the YAML text of the node of a description.
func Encode(n *yamlv3.Node) ([]byte, error) {
	var b bytes.Buffer
	enc := yamlv3.NewEncoder(&b)
	enc.SetIndent(2)
	if err := enc.Encode(n); err != nil {
		return nil, err
	}
	return b.Bytes(), enc.Close()
}

// Render parses a YAML description and renders it to SVG.
func Render(data []byte, opts ...renderer.Options) ([]byte, error) {
	doc, err := Parse(data)
	if err != nil {
		return nil, err
	}
	return renderer.Render(doc, opts...)
}
