package spec

import (
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Fitting is the field fit of an element: for images their placement in
// the box (contain, cover, fill), for shapes and instances of components
// who adapts to whom when the label does not fit (autosize): the shape to
// the label (shape, the default, also true), the label to the shape
// (label) or nothing (none, also false), or per side:
//
//	fit: {width: label, height: shape, label: shrink, shape: both, min: 6}
type Fitting struct {
	// Value is the short form: contain, cover, fill (images), shape, true,
	// label, none, false.
	Value string `yaml:"-"`
	// Width and Height say who adapts in this side: shape (the shape
	// follows the label), label (the label is scaled to the shape) or none.
	// Default: shape for a side not given, none for a given one.
	Width  string `yaml:"width" values:"shape,label,none"`
	Height string `yaml:"height" values:"shape,label,none"`
	// Shape is the direction the shape adapts: grow (default: its default
	// size is the minimum), shrink (its default size is the maximum) or
	// both (just the size of the label).
	Shape string `yaml:"shape" values:"grow,shrink,both"`
	// Label is the direction the label is scaled: grow (only larger),
	// shrink (only smaller, if it does not fit) or both (default: just
	// filling the room).
	Label string `yaml:"label" values:"grow,shrink,both"`
	// Min and Max limit the font size of a scaled text label (absolute),
	// beyond them it stays (and may stand out of the shape).
	Min *Length `yaml:"min"`
	Max *Length `yaml:"max"`
}

var fitShort = []string{"contain", "cover", "fill", "shape", "true", "label", "none", "false"}

func (f *Fitting) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.MappingNode {
		type plain Fitting
		if err := decodeStrict(n, (*plain)(f)); err != nil {
			return err
		}
		return f.check()
	}
	if n.Kind != yaml.ScalarNode {
		return fmt.Errorf("fit: one of %s or {width: ..., height: ..., shape: ..., label: ...} expected", strings.Join(fitShort, ", "))
	}
	v := strings.ToLower(n.Value)
	for _, s := range fitShort {
		if v == s {
			f.Value = v
			return nil
		}
	}
	return fmt.Errorf("invalid fit %q (use %s or {width: ..., height: ..., shape: ..., label: ...})", n.Value, strings.Join(fitShort, ", "))
}

func (f *Fitting) check() error {
	in := func(field, v string, vals ...string) error {
		if v == "" {
			return nil
		}
		for _, x := range vals {
			if strings.EqualFold(v, x) {
				return nil
			}
		}
		return fmt.Errorf("fit: invalid %s %q (use %s)", field, v, strings.Join(vals, ", "))
	}
	for _, e := range []error{
		in("width", f.Width, "shape", "label", "none"),
		in("height", f.Height, "shape", "label", "none"),
		in("shape", f.Shape, "grow", "shrink", "both"),
		in("label", f.Label, "grow", "shrink", "both"),
	} {
		if e != nil {
			return e
		}
	}
	return nil
}

// MarshalYAML returns the short form or the settings.
func (f Fitting) MarshalYAML() (any, error) {
	if f.Value != "" {
		return f.Value, nil
	}
	type plain Fitting
	return plain(f), nil
}

// FitValue returns the short form of the field fit of an element
// (lower case, "" if not given or given per side).
func (el *Element) FitValue() string {
	if el.Fit == nil {
		return ""
	}
	return el.Fit.Value
}

// FitPlan is the resolved field fit of a shape or instance: who adapts per
// side and the directions.
type FitPlan struct {
	Width, Height string // shape, label or none
	Shape, Label  string // grow, shrink or both
	Min, Max      float64
}

// Off reports whether nothing adapts.
func (p FitPlan) Off() bool { return p.Width == "none" && p.Height == "none" }

// Scales reports whether the label is scaled in a side.
func (p FitPlan) Scales() bool { return p.Width == "label" || p.Height == "label" }

// FitPlanOf resolves the field fit for a shape or instance with the sides
// given (fixedW, fixedH).
func FitPlanOf(f *Fitting, fixedW, fixedH bool) FitPlan {
	side := func(fixed bool) string {
		if fixed {
			return "none"
		}
		return "shape"
	}
	p := FitPlan{Width: side(fixedW), Height: side(fixedH), Shape: "grow", Label: "both"}
	if f == nil {
		return p
	}
	switch f.Value {
	case "false", "none":
		p.Width, p.Height = "none", "none"
		return p
	case "label":
		if fixedW {
			p.Width = "label"
		}
		if fixedH {
			p.Height = "label"
		}
		if !fixedW && !fixedH {
			// no side given: the default size is the size
			p.Width, p.Height = "label", "label"
		}
		return p
	case "":
	default:
		return p
	}
	if f.Width != "" {
		p.Width = strings.ToLower(f.Width)
	}
	if f.Height != "" {
		p.Height = strings.ToLower(f.Height)
	}
	if f.Shape != "" {
		p.Shape = strings.ToLower(f.Shape)
	}
	if f.Label != "" {
		p.Label = strings.ToLower(f.Label)
	}
	if f.Min != nil {
		p.Min = f.Min.Value
	}
	if f.Max != nil {
		p.Max = f.Max.Value
	}
	return p
}
