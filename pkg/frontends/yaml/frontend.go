package yaml

import (
	yamlv3 "go.yaml.in/yaml/v3"

	"github.com/mandelsoft/picture/pkg/frontends"
	"github.com/mandelsoft/picture/pkg/spec"
)

// Name is the name of the frontend.
const Name = "yaml"

// Frontend is the YAML frontend.
var Frontend frontends.Frontend = frontend{}

func init() { frontends.Register(Frontend) }

type frontend struct{}

func (frontend) Name() string                             { return Name }
func (frontend) Extensions() []string                     { return []string{Extension, ".yml"} }
func (frontend) Parse(src []byte) (*spec.Document, error) { return Parse(src) }
func (frontend) ToYAML(src []byte) (*yamlv3.Node, error)  { return Node(src) }
func (frontend) FromYAML(n *yamlv3.Node) ([]byte, error)  { return Encode(n) }
