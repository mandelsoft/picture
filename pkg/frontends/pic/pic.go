// Package pic implements a PIC like text format for picture descriptions.
// It is translated into the YAML representation of a description, so it
// offers the same features: elements, components with parameters, styles,
// ${...} expressions and repetitions. See README.md.
package pic

import (
	"bytes"

	"go.yaml.in/yaml/v3"

	"github.com/mandelsoft/picture/pkg/spec"
)

// Extension is the file extension of the format.
const Extension = ".pic"

// Parse parses a description into a document.
func Parse(src []byte) (*spec.Document, error) {
	n, err := ToYAML(src)
	if err != nil {
		return nil, err
	}
	return spec.ParseNode(n)
}

// YAML returns the YAML text of a description.
func YAML(src []byte) ([]byte, error) {
	n, err := ToYAML(src)
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	enc := yaml.NewEncoder(&b)
	enc.SetIndent(2)
	if err := enc.Encode(n); err != nil {
		return nil, err
	}
	return b.Bytes(), enc.Close()
}
