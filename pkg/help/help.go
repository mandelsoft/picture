// Package help is the online help of picture: the documentation of the
// element types, fields, functions and values of descriptions, taken from
// the comments of the model (pkg/spec) and the tables of the documentation
// (README.md) by go generate (see hack/generate) into one file per topic
// (pkg/help/topics, topics may also be written by hand), with links to
// the sections of the documentation. It is shown by the command line tool
// (picture --help topic) and by the editor in the browser (web/editor.html).
package help

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"
	"sync"

	"go.yaml.in/yaml/v3"

	"github.com/mandelsoft/picture/pkg/expr"
	"github.com/mandelsoft/picture/pkg/renderer"
	"github.com/mandelsoft/picture/pkg/spec"
)

// Repository is the URL of the files of the repository.
const Repository = "https://github.com/mandelsoft/picture/blob/main/"

// URL is the online documentation: the anchors of its sections are appended.
const URL = "https://github.com/mandelsoft/picture/blob/main/README.md"

// Index is the help index.
type Index struct {
	URL string `json:"url"`
	// Fields are the fields of the model by name (the YAML name) with the
	// types owning them (the Go types of package spec, like Element).
	Fields map[string][]Field `json:"fields"`
	// Terms are the rows of the tables of the documentation by term.
	Terms map[string][]Term `json:"terms"`
	// Functions are the functions of expressions.
	Functions map[string]string `json:"functions"`
	// Types are the built-in element types.
	Types []string `json:"types"`
	// Examples are the pictures (SVG) of the examples of the terms by name
	// (see Term.Example).
	Examples map[string]string `json:"examples"`
}

// Field is the documentation of a field.
type Field struct {
	Owner string `json:"owner"`
	Doc   string `json:"doc"`
}

// Term is a row of a table of the documentation.
type Term struct {
	Text    string `json:"text" yaml:"text"`
	Section string `json:"section" yaml:"section"`
	Anchor  string `json:"anchor" yaml:"anchor"`
	// More is the first paragraph of the section linked by Text.
	More string `json:"more,omitempty" yaml:"more,omitempty"`
	// Example is the name of the example of the term (an element type):
	// examples/elements/<example>.yaml in the repository.
	Example string `json:"example,omitempty" yaml:"example,omitempty"`
}

// Link returns the URL of the section of a term.
func (t Term) Link() string { return URL + "#" + t.Anchor }

var (
	once  sync.Once
	index *Index
)

// Get returns the help index.
func Get() *Index {
	once.Do(func() {
		index = &Index{URL: URL, Fields: map[string][]Field{}, Terms: map[string][]Term{}, Functions: map[string]string{}, Types: spec.ElementTypes, Examples: map[string]string{}}
		if err := index.load(); err != nil {
			panic(fmt.Sprintf("help topics: %s", err))
		}
		for _, n := range expr.Builtins() {
			index.Functions[n] = expr.Doc(n)
		}
		for _, f := range renderer.PointFunctions() {
			name := f[0]
			if i := strings.IndexAny(name, "( "); i > 0 {
				name = name[:i]
			}
			if _, ok := index.Functions[name]; !ok {
				index.Functions[name] = f[0] + ": " + f[1]
			}
		}
	})
	return index
}

// topics are the help topics: fields/<type>.yaml (the fields of a type) and
// terms/<term>.yaml (the entries of the documentation of a term), generated
// by go generate or written by hand.
//
//go:embed topics
var topics embed.FS

type fieldTopic struct {
	Type   string `yaml:"type"`
	Fields []struct {
		Name string `yaml:"name"`
		Doc  string `yaml:"doc"`
	} `yaml:"fields"`
}

type termTopic struct {
	Term    string `yaml:"term"`
	Entries []Term `yaml:"entries"`
}

func (x *Index) load() error {
	return fs.WalkDir(topics, "topics", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || (path.Ext(p) != ".yaml" && path.Ext(p) != ".svg") {
			return err
		}
		data, err := topics.ReadFile(p)
		if err != nil {
			return err
		}
		if path.Base(path.Dir(p)) == "examples" && path.Ext(p) == ".svg" {
			x.Examples[strings.TrimSuffix(path.Base(p), ".svg")] = string(data)
			return nil
		}
		switch path.Base(path.Dir(p)) {
		case "examples":
		case "fields":
			var t fieldTopic
			if err := yaml.Unmarshal(data, &t); err != nil {
				return fmt.Errorf("%s: %w", p, err)
			}
			for _, f := range t.Fields {
				x.Fields[f.Name] = append(x.Fields[f.Name], Field{Owner: t.Type, Doc: f.Doc})
			}
		case "terms":
			var t termTopic
			if err := yaml.Unmarshal(data, &t); err != nil {
				return fmt.Errorf("%s: %w", p, err)
			}
			x.Terms[t.Term] = append(x.Terms[t.Term], t.Entries...)
		}
		return nil
	})
}

// JSON returns the help index as JSON.
func JSON() []byte {
	data, _ := json.Marshal(Get())
	return data
}

// Owners returns the types with fields (lower case, like element).
func Owners() []string {
	set := map[string]bool{}
	for _, fs := range Get().Fields {
		for _, f := range fs {
			set[strings.ToLower(f.Owner)] = true
		}
	}
	return sortedKeys(set)
}

// Topics describes the topics of Text.
const Topics = `Help topics (picture --help topic):
  elements           the element types
  functions          the functions of expressions
  types              the types with fields (element, stroke, fill, ...)
  <type>             the fields of a type, for example element or stroke
  <type>/<field>     a field of a type, for example element/type
  <name>             an element type, field, function or value, for example rect or manhattan`

// Text returns the help text of a topic (see Topics).
func Text(topic string) (string, error) {
	h := Get()
	topic = strings.TrimSpace(topic)
	var b strings.Builder
	switch strings.ToLower(topic) {
	case "", "topics":
		return Topics + "\n", nil
	case "elements":
		b.WriteString("Element types (picture --help <type> for a type):\n\n")
		var rows [][2]string
		for _, t := range h.Types {
			rows = append(rows, [2]string{t, firstText(h.Terms[t])})
		}
		table(&b, rows)
		fmt.Fprintf(&b, "\n%s#elements\n", URL)
		return b.String(), nil
	case "functions":
		b.WriteString("Functions of expressions:\n\n")
		var rows [][2]string
		for _, n := range sortedKeys(h.Functions) {
			rows = append(rows, [2]string{n, h.Functions[n]})
		}
		table(&b, rows)
		fmt.Fprintf(&b, "\n%s#functions\n", URL)
		return b.String(), nil
	case "types", "fields":
		b.WriteString("Types with fields (picture --help <type>):\n\n")
		for _, o := range Owners() {
			fmt.Fprintf(&b, "  %s\n", o)
		}
		return b.String(), nil
	}
	if owner, field, ok := strings.Cut(topic, "/"); ok {
		fd, found := fieldOf(owner, field)
		if !found {
			return "", fmt.Errorf("no field %q of type %q (picture --help %s lists its fields)", field, owner, owner)
		}
		fmt.Fprintf(&b, "%s/%s: field of %s\n\n", strings.ToLower(owner), field, fd.Owner)
		fieldText(&b, field, fd)
		return b.String(), nil
	}
	if fs := fieldsOf(topic); len(fs) > 0 {
		fmt.Fprintf(&b, "Fields of %s (picture --help %s/<field>):\n\n", strings.ToLower(topic), strings.ToLower(topic))
		var rows [][2]string
		for _, f := range fs {
			rows = append(rows, [2]string{f[0], f[1]})
		}
		table(&b, rows)
		if !isType(topic) {
			return b.String(), nil
		}
		b.WriteString("\n")
	}
	found := b.Len() > 0
	if isType(topic) {
		found = true
		fmt.Fprintf(&b, "%s: element type\n", topic)
		terms(&b, h.Terms[topic])
	} else if ts := h.Terms[topic]; len(ts) > 0 {
		found = true
		fmt.Fprintf(&b, "%s:\n", topic)
		terms(&b, ts)
	}
	if fn, ok := h.Functions[topic]; ok {
		found = true
		fmt.Fprintf(&b, "\n%s: function\n  %s\n", topic, fn)
	}
	if fs := h.Fields[topic]; len(fs) > 0 && len(h.Terms[topic]) == 0 {
		found = true
		fmt.Fprintf(&b, "\n%s: field of %s\n", topic, owners(fs))
		for _, f := range fs {
			if f.Doc != "" {
				fmt.Fprintf(&b, "  %s: %s\n", f.Owner, f.Doc)
			}
		}
	}
	if !found {
		return "", fmt.Errorf("no help for %q\n\n%s", topic, Topics)
	}
	return strings.TrimLeft(b.String(), "\n"), nil
}

func isType(name string) bool {
	for _, t := range Get().Types {
		if t == name {
			return true
		}
	}
	return false
}

// fieldsOf returns the fields of a type (name, description) sorted.
func fieldsOf(owner string) [][2]string {
	h := Get()
	var res [][2]string
	for name, fs := range h.Fields {
		for _, f := range fs {
			if strings.EqualFold(f.Owner, owner) {
				res = append(res, [2]string{name, fieldDesc(name, f)})
			}
		}
	}
	sort.Slice(res, func(i, j int) bool { return res[i][0] < res[j][0] })
	return res
}

func fieldOf(owner, field string) (Field, bool) {
	for _, f := range Get().Fields[field] {
		if strings.EqualFold(f.Owner, owner) {
			return f, true
		}
	}
	return Field{}, false
}

// termsOf returns the entries of the documentation of a field: the ones of
// the section of its type, else (without comment in the model) all.
func termsOf(name string, f Field) []Term {
	var res []Term
	for _, t := range Get().Terms[name] {
		if strings.Contains(strings.ToLower(t.Section), strings.ToLower(f.Owner)) {
			res = append(res, t)
		}
	}
	if len(res) == 0 && f.Doc == "" {
		res = Get().Terms[name]
	}
	return res
}

// fieldDesc returns the description of a field: the documentation of the
// section of its type, else the comment of the model.
func fieldDesc(name string, f Field) string {
	if t := firstText(termsOf(name, f)); t != "" {
		return t
	}
	return f.Doc
}

func fieldText(b *strings.Builder, name string, f Field) {
	ts := termsOf(name, f)
	if f.Doc != "" && (len(ts) == 0 || len(f.Doc) > 30) {
		fmt.Fprintf(b, "  %s\n", f.Doc)
	}
	terms(b, ts)
}

func terms(b *strings.Builder, ts []Term) {
	seen := map[string]bool{}
	for _, t := range ts {
		if seen[t.Text+t.Anchor] {
			continue
		}
		seen[t.Text+t.Anchor] = true
		fmt.Fprintf(b, "  %s (%s)\n", t.Text, t.Section)
		if t.More != "" {
			fmt.Fprintf(b, "    %s\n", t.More)
		}
		fmt.Fprintf(b, "    %s\n", t.Link())
		if t.Example != "" {
			if src, err := topics.ReadFile("topics/examples/" + t.Example + ".yaml"); err == nil {
				fmt.Fprintf(b, "\n    Example (examples/elements/%s.yaml):\n\n", t.Example)
				for _, l := range strings.Split(strings.TrimRight(string(src), "\n"), "\n") {
					fmt.Fprintf(b, "      %s\n", l)
				}
				fmt.Fprintf(b, "\n    Picture: %sexamples/elements/%s.svg\n", Repository, t.Example)
			}
		}
	}
}

func firstText(ts []Term) string {
	if len(ts) == 0 {
		return ""
	}
	return ts[0].Text
}

func owners(fs []Field) string {
	var res []string
	for _, f := range fs {
		res = append(res, strings.ToLower(f.Owner))
	}
	return strings.Join(res, ", ")
}

func table(b *strings.Builder, rows [][2]string) {
	w := 0
	for _, r := range rows {
		w = max(w, len(r[0]))
	}
	for _, r := range rows {
		fmt.Fprintf(b, "  %-*s  %s\n", w, r[0], r[1])
	}
}

func sortedKeys[V any](m map[string]V) []string {
	var res []string
	for k := range m {
		res = append(res, k)
	}
	sort.Strings(res)
	return res
}
