package spec

import (
	"github.com/mandelsoft/picture/pkg/expr"
	"reflect"
	"regexp"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

var (
	unmarshalerType = reflect.TypeOf((*yaml.Unmarshaler)(nil)).Elem()
	nodeType        = reflect.TypeOf(yaml.Node{})
)

// checkKnown reports mapping keys without corresponding struct field in t
// (recursively), like the KnownFields option of a decoder, but working on
// already parsed nodes. Types with their own UnmarshalYAML check their
// fields themselves.
func checkKnown(n *yaml.Node, t reflect.Type) error {
	if n == nil {
		return nil
	}
	if n.Kind == yaml.DocumentNode {
		if len(n.Content) == 0 {
			return nil
		}
		return checkKnown(n.Content[0], t)
	}
	if n.Kind == yaml.AliasNode {
		return checkKnown(n.Alias, t)
	}
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t == nodeType || reflect.PointerTo(t).Implements(unmarshalerType) || t.Implements(unmarshalerType) {
		return nil
	}
	switch t.Kind() {
	case reflect.Struct:
		if n.Kind != yaml.MappingNode {
			return nil // reported by the decoder
		}
		fields := map[string]reflect.Type{}
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			tag := strings.Split(f.Tag.Get("yaml"), ",")[0]
			if tag != "" && tag != "-" {
				fields[tag] = f.Type
			}
		}
		for i := 0; i+1 < len(n.Content); i += 2 {
			k := n.Content[i]
			ft, ok := fields[k.Value]
			if !ok {
				return unknownField(k, t, fields)
			}
			if err := scalarError(n.Content[i+1], ft, k.Value+": "); err != nil {
				return err
			}
			if t.ConvertibleTo(textType) && k.Value == "value" {
				// the content of a text: the value of an expression must be a text
				if err := textError(n.Content[i+1], k.Value+": "); err != nil {
					return err
				}
			}
			if err := checkDecoder(k.Value, n.Content[i+1], ft); err != nil {
				return err
			}
			if err := checkKnown(n.Content[i+1], ft); err != nil {
				return err
			}
		}
	case reflect.Slice, reflect.Array:
		if n.Kind == yaml.SequenceNode {
			for _, e := range n.Content {
				if err := scalarError(e, t.Elem(), ""); err != nil {
					return err
				}
				if err := checkKnown(e, t.Elem()); err != nil {
					return err
				}
			}
		}
	case reflect.Map:
		if n.Kind == yaml.MappingNode {
			for i := 1; i < len(n.Content); i += 2 {
				if err := checkKnown(n.Content[i], t.Elem()); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// decodeNode decodes a processed node strictly.
func decodeNode(n *yaml.Node, out any) error {
	if err := checkKnown(n, reflect.TypeOf(out)); err != nil {
		return err
	}
	return typeError(n.Decode(out))
}

var typeOfElement = reflect.TypeOf(Element{})

// unknownField reports an unknown field, with a suggestion for a similar
// known field.
func unknownField(k *yaml.Node, t reflect.Type, fields map[string]reflect.Type) error {
	what := strings.ToLower(t.Name())
	if what == "componentbody" {
		what = "component"
	}
	best, dist := "", 3
	for f := range fields {
		if d := editDistance(strings.ToLower(k.Value), strings.ToLower(f)); d < dist || (d == dist && f < best) {
			best, dist = f, d
		}
	}
	if best != "" && dist <= 2 {
		return Errorf(PosOf(k), "unknown field %q in %s (did you mean %q?)", k.Value, what, best)
	}
	return Errorf(PosOf(k), "unknown field %q in %s", k.Value, what)
}

func editDistance(a, b string) int {
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur := make([]int, len(b)+1)
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			c := prev[j-1]
			if a[i-1] != b[j-1] {
				c++
			}
			cur[j] = min(c, prev[j]+1, cur[j-1]+1)
		}
		prev = cur
	}
	return prev[len(b)]
}

// scalarError checks a value for a number, integer or boolean field of
// type t and returns a positioned error for an invalid value.
func scalarError(n *yaml.Node, t reflect.Type, prefix string) error {
	percentToNumber(n, t)
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if n == nil || n.Kind == yaml.AliasNode || (n.Kind == yaml.ScalarNode && n.Tag == "!!null") {
		return nil
	}
	var what string
	var v any
	switch t.Kind() {
	case reflect.Float32, reflect.Float64:
		what, v = "a number", new(float64)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		what, v = "an integer", new(int64)
	case reflect.Bool:
		what, v = "true or false", new(bool)
	default:
		return nil
	}
	if n.Kind != yaml.ScalarNode {
		return Errorf(PosOf(n), "%s%s expected", prefix, what)
	}
	if err := n.Decode(v); err != nil {
		return Errorf(PosOf(n), "%sinvalid value %q (%s expected)", prefix, n.Value, what)
	}
	return nil
}

// textError reports the value of an expression that is no text (a number
// or boolean) given where a text is expected.
func textError(n *yaml.Node, prefix string) error {
	if n.Kind != yaml.ScalarNode || n.Style&yaml.TaggedStyle == 0 {
		return nil
	}
	switch n.ShortTag() {
	case "!!int", "!!float":
		return Errorf(PosOf(n), "%sa text expected, found the number %s (str(...) converts it)", prefix, n.Value)
	case "!!bool":
		return Errorf(PosOf(n), "%sa text expected, found %s (str(...) converts it)", prefix, n.Value)
	}
	return nil
}

// decodeScalar decodes a scalar value of a type with its own decoder with
// a positioned error.
func decodeScalar[T any](n *yaml.Node, v *T) error {
	if err := scalarError(n, reflect.TypeOf(v), ""); err != nil {
		return err
	}
	return n.Decode(v)
}

// typeError converts a remaining yaml type error into an error with
// position (line) and a readable message.
func typeError(err error) error {
	te, ok := err.(*yaml.TypeError)
	if !ok || len(te.Errors) == 0 {
		return err
	}
	m := typeErrorPattern.FindStringSubmatch(te.Errors[0])
	if m == nil {
		return err
	}
	line, _ := strconv.Atoi(m[1])
	what := map[string]string{"float64": "a number", "bool": "true or false", "int": "an integer", "string": "a string"}[m[4]]
	if what == "" {
		what = m[4]
	}
	val := m[3]
	if val == "" {
		val = m[2]
	}
	return Errorf(Pos{Line: line}, "invalid value %q (%s expected)", val, what)
}

var typeErrorPattern = regexp.MustCompile(`^line (\d+): cannot unmarshal (!!\w+)(?: ` + "`" + `([^` + "`" + `]*)` + "`" + `)? into (?:\[\])?\*?([\w.]+)`)

// checkDecoder tries the own decoder of a field type and prefixes errors
// with the field name.
func checkDecoder(key string, v *yaml.Node, t reflect.Type) error {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if !reflect.PointerTo(t).Implements(unmarshalerType) {
		return nil
	}
	err := v.Decode(reflect.New(t).Interface())
	if e, ok := err.(*Error); ok && !strings.HasPrefix(e.Msg, key+": ") {
		e.Msg = key + ": " + e.Msg
	}
	return err
}

// percentToNumber replaces a percentage (30%) given for a number field by
// the number (0.3): a percentage is another notation of a fraction.
func percentToNumber(n *yaml.Node, t reflect.Type) {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if n == nil || n.Kind != yaml.ScalarNode || (t.Kind() != reflect.Float64 && t.Kind() != reflect.Float32) {
		return
	}
	s := strings.TrimSpace(n.Value)
	if !strings.HasSuffix(s, "%") {
		return
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(s[:len(s)-1]), 64)
	if err != nil {
		return
	}
	n.Value = strconv.FormatFloat(v/100, 'g', -1, 64)
	n.Tag = "!!float"
}

// markTexts marks the texts given with a leading backslash (\5mm) as text
// values without the backslash: a text value is a text everywhere, it is
// never read as value (expr.FromNode, fields of lengths and angles).
func markTexts(n *yaml.Node) {
	switch n.Kind {
	case yaml.ScalarNode:
		if n.ShortTag() == "!!str" && n.Style&yaml.TaggedStyle == 0 && strings.HasPrefix(n.Value, "\\") {
			n.Value = n.Value[1:]
			n.Style |= yaml.TaggedStyle
		}
	case yaml.MappingNode:
		for i := 1; i < len(n.Content); i += 2 {
			markTexts(n.Content[i])
		}
	default:
		for _, c := range n.Content {
			markTexts(c)
		}
	}
}

// isTextValue reports whether a node is a text value (\5mm, 5mm).
func isTextValue(n *yaml.Node) bool {
	return n.Kind == yaml.ScalarNode && n.ShortTag() == "!!str" && n.Style&yaml.TaggedStyle != 0
}

// Unescape returns the text of a literal given for a text: without the
// leading backslash (\5mm is 5mm).
func Unescape(s string) string { return strings.TrimPrefix(s, "\\") }

// NeedsEscape reports whether a text needs a leading backslash in YAML to
// stay a text: it would be read as value (5mm) or starts with a backslash.
func NeedsEscape(s string) bool {
	if strings.HasPrefix(s, "\\") {
		return true
	}
	if hasExpressions(s) {
		return false
	}
	_, ok := expr.LiteralValue(s)
	return ok
}
