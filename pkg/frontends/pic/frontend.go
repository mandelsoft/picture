package pic

import (
	"go.yaml.in/yaml/v3"

	"github.com/mandelsoft/picture/pkg/frontends"
	"github.com/mandelsoft/picture/pkg/spec"
)

// Name is the name of the frontend.
const Name = "pic"

// Frontend is the frontend of the PIC like format.
var Frontend frontends.Frontend = frontend{}

func init() { frontends.Register(Frontend) }

type frontend struct{}

func (frontend) Name() string                             { return Name }
func (frontend) Extensions() []string                     { return []string{Extension} }
func (frontend) Parse(src []byte) (*spec.Document, error) { return Parse(src) }
func (frontend) ToYAML(src []byte) (*yaml.Node, error)    { return ToYAML(src) }
func (frontend) FromYAML(n *yaml.Node) ([]byte, error)    { return FromYAML(n) }
