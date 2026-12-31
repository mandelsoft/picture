package gogen

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"

	"go.yaml.in/yaml/v3"

	"github.com/mandelsoft/picture/lib"
)

// libFS is the library of the repository (yaml2go runs in its root).
var libFS = os.DirFS("lib")

// libraryComponents returns the components of the included libraries of
// the standard library by their names in the description (the label and
// the name: cloud:cloud, the name for the label .) with the Go names of
// their wrappers in package library (not hidden by components of the
// description).
func libraryComponents(include *yaml.Node, own map[string]bool) map[string]string {
	res := map[string]string{}
	if include == nil || include.Kind != yaml.SequenceNode {
		return res
	}
	for _, r := range include.Content {
		label, ref := "", ""
		switch {
		case r.Kind == yaml.ScalarNode:
			ref = r.Value
		case r.Kind == yaml.MappingNode && len(r.Content) == 2 && r.Content[0].Value != "name" && r.Content[0].Value != "ref":
			label, ref = r.Content[0].Value, r.Content[1].Value
		case r.Kind == yaml.MappingNode:
			if n := mapGet(r, "name"); n != nil {
				label = n.Value
			}
			if n := mapGet(r, "ref"); n != nil {
				ref = n.Value
			}
		}
		if i := strings.LastIndex(ref, "@"); i >= 0 {
			ref = ref[:i]
		}
		if ref == "" || strings.ContainsAny(ref, `/\`) || filepath.Ext(ref) != "" {
			continue
		}
		if label != "" {
			continue // an own label: the components are used by their names
		}
		label = ref
		p, ok := lib.Find(libFS, ref)
		if !ok {
			continue
		}
		data, err := fs.ReadFile(libFS, p)
		if err != nil {
			continue
		}
		var n yaml.Node
		if yaml.Unmarshal(data, &n) != nil || len(n.Content) == 0 {
			continue
		}
		prefix := ""
		if m := prefixLine.FindSubmatch(data); m != nil {
			prefix = string(m[1])
		}
		if c := mapGet(n.Content[0], "components"); c != nil {
			for i := 0; i+1 < len(c.Content); i += 2 {
				name := c.Content[i].Value
				q := label + ":" + name
				if label == "." {
					q = name
				}
				if !own[q] {
					res[q] = prefix + libName(name)
				}
			}
		}
	}
	return res
}

// prefixLine is the line giving the prefix of the Go names of a library
// (as hack/lib2go).
var prefixLine = regexp.MustCompile(`(?m)^# lib2go: prefix ([A-Z][A-Za-z0-9]*)\s*$`)

// libName returns the Go name of a library component or parameter (as
// hack/lib2go).
func libName(s string) string {
	var b strings.Builder
	up := true
	for _, r := range s {
		if r == '_' || r == '-' || r == ' ' {
			up = true
			continue
		}
		if up {
			r = unicode.ToUpper(r)
			up = false
		}
		b.WriteRune(r)
	}
	return b.String()
}

// libInstance writes an instance of a library component with the
// functions of package library: the parameters by their setters.
func (g *gen) libInstance(c, typ, name string, e *yaml.Node) {
	g.usesLib = true
	var params strings.Builder
	if p := mapGet(e, "params"); p != nil && p.Kind == yaml.MappingNode {
		for j := 0; j+1 < len(p.Content); j += 2 {
			fmt.Fprintf(&params, ".%s(%s)", libName(p.Content[j].Value), val(p.Content[j+1]))
		}
	}
	rest := g.setters(e, kindInstance, false, map[string]bool{"params": true, "type": true, "name": true})
	args := names(name, "d")
	if c == "d" {
		g.line("library.%s(%s)%s%s", typ, args, params.String(), rest)
		return
	}
	g.line("%s.Append(library.New%s(%s)%s%s)", c, typ, args, params.String(), rest)
}
