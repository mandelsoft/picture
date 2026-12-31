package main

import (
	"bytes"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	"go.yaml.in/yaml/v3"
)

const (
	componentsStart = "<!-- components -->"
	componentsEnd   = "<!-- /components -->"
	docEnd          = "<!-- --- end doc --- -->"
	// groupSize is the size from which components with the same
	// parameters are described together (for example one per country)
	groupSize = 8
)

// libraryComponents writes the reference of the components of the library
// lib/std/<name>/piclib.yaml between the components markers of its
// documentation docsrc/lib/std/<name>/README.md (inserted before the end
// of its doc section if missing): an overview and for every component its
// description, parameters (type, default and description), anchors and,
// recursively, its local components (usable through a scope). It reports
// whether the file was changed.
func libraryComponents(dir string) (bool, error) {
	name := filepath.Base(dir)
	file := filepath.Join("docsrc", "lib", "std", name, "README.md")
	data, err := os.ReadFile(file)
	if err != nil {
		return false, err
	}
	lib, err := os.ReadFile(filepath.Join(dir, "piclib.yaml"))
	if err != nil {
		return false, err
	}
	var root yaml.Node
	if err := yaml.Unmarshal(lib, &root); err != nil {
		return false, fmt.Errorf("%s: %w", dir, err)
	}
	label := name
	if n := mapValue(root.Content[0], "name"); n != nil {
		label = path.Base(n.Value)
	}
	ref := componentsReference(label, mapValue(root.Content[0], "components"))
	src := strings.ReplaceAll(string(data), "\r\n", "\n")
	start := strings.Index(src, componentsStart)
	end := strings.Index(src, componentsEnd)
	var res string
	switch {
	case start >= 0 && end > start:
		res = src[:start] + ref + src[end+len(componentsEnd):]
	default:
		i := strings.Index(src, docEnd)
		if i < 0 {
			return false, fmt.Errorf("%s: no %q", file, docEnd)
		}
		res = strings.TrimRight(src[:i], "\n") + "\n\n" + ref + "\n" + src[i:]
	}
	if res == src {
		return false, nil
	}
	return true, os.WriteFile(file, []byte(res), 0o644)
}

func mapValue(m *yaml.Node, key string) *yaml.Node {
	if m == nil || m.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

// refEntry is a component (or a group of components with the same
// parameters) of the reference.
type refEntry struct {
	title string // the qualified name, with the enclosing components
	names []string
	c     *yaml.Node
	outer string // the enclosing component, "" for components of the library
	local []*refEntry
}

func refEntries(label string, m *yaml.Node, outer string) []*refEntry {
	if m == nil || m.Kind != yaml.MappingNode {
		return nil
	}
	groups := map[string]int{}
	for i := 0; i+1 < len(m.Content); i += 2 {
		groups[paramNames(mapValue(m.Content[i+1], "params"))]++
	}
	var res []*refEntry
	shown := map[string]*refEntry{}
	for i := 0; i+1 < len(m.Content); i += 2 {
		n, c := m.Content[i].Value, m.Content[i+1]
		qn := "`" + label + ":" + n + "`"
		if outer != "" {
			qn = outer + " › `" + n + "`"
		}
		sig := paramNames(mapValue(c, "params"))
		if groups[sig] >= groupSize {
			if g := shown[sig]; g != nil {
				g.names = append(g.names, n)
				continue
			}
			e := &refEntry{names: []string{n}, c: c, outer: outer}
			shown[sig] = e
			res = append(res, e)
			continue
		}
		e := &refEntry{title: qn, names: []string{n}, c: c, outer: outer}
		e.local = refEntries(label, mapValue(c, "components"), qn)
		res = append(res, e)
	}
	for _, e := range res {
		if len(e.names) > 1 {
			var ns []string
			for _, n := range e.names[:3] {
				ns = append(ns, "`"+label+":"+n+"`")
			}
			e.title = fmt.Sprintf("%s, … (%d components)", strings.Join(ns, ", "), len(e.names))
		}
	}
	return res
}

func componentsReference(label string, comps *yaml.Node) string {
	entries := refEntries(label, comps, "")
	var b bytes.Buffer
	b.WriteString(componentsStart + "\n")
	b.WriteString("**Components**\n\n| component | description |\n|---|---|\n")
	var overview func(es []*refEntry)
	overview = func(es []*refEntry) {
		for _, e := range es {
			fmt.Fprintf(&b, "| %s | %s |\n", e.title, entryDesc(e))
			overview(e.local)
		}
	}
	overview(entries)
	var detail func(es []*refEntry)
	detail = func(es []*refEntry) {
		for _, e := range es {
			fmt.Fprintf(&b, "\n**%s**", e.title)
			if d := entryDesc(e); d != "" {
				fmt.Fprintf(&b, ": %s", d)
			}
			b.WriteString("\n")
			if e.outer != "" {
				fmt.Fprintf(&b, "\nA local component of %s: usable through a scope of it (`{type: scope, name: s, from: …}` or an instance with `scope: s`) as `s:%s`, seeing the parameters of the enclosing component.\n", e.outer, e.names[0])
			}
			if len(e.names) > 1 {
				fmt.Fprintf(&b, "\nAll %d components have these parameters (the descriptions are those of `%s`).\n", len(e.names), e.names[0])
			}
			b.WriteString("\n" + paramTable(mapValue(e.c, "params")))
			if a := anchorNames(mapValue(e.c, "anchors")); a != "" {
				fmt.Fprintf(&b, "\nOwn anchors: %s.\n", a)
			}
			if len(e.local) > 0 {
				var ns []string
				for _, l := range e.local {
					ns = append(ns, "`"+l.names[0]+"`")
				}
				fmt.Fprintf(&b, "\nLocal components: %s.\n", strings.Join(ns, ", "))
			}
			detail(e.local)
		}
	}
	detail(entries)
	b.WriteString(componentsEnd)
	return b.String()
}

func entryDesc(e *refEntry) string {
	d := desc(e.c)
	if len(e.names) > 1 {
		return "components with the same parameters, for example " + d
	}
	return d
}

func desc(c *yaml.Node) string {
	if d := mapValue(c, "description"); d != nil {
		return cell(d.Value)
	}
	return ""
}

func cell(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "|", "\\|"), "\n", " ")
}

// paramNames is the list of the names of the parameters (to group
// components with the same parameters).
func paramNames(ps *yaml.Node) string {
	if ps == nil || ps.Kind != yaml.MappingNode {
		return ""
	}
	var res []string
	for i := 0; i+1 < len(ps.Content); i += 2 {
		res = append(res, ps.Content[i].Value)
	}
	return strings.Join(res, ",")
}

func paramTable(ps *yaml.Node) string {
	if ps == nil || ps.Kind != yaml.MappingNode || len(ps.Content) == 0 {
		return "No parameters.\n"
	}
	var b bytes.Buffer
	b.WriteString("| parameter | type | default | description |\n|---|---|---|---|\n")
	for i := 0; i+1 < len(ps.Content); i += 2 {
		k, v := ps.Content[i].Value, ps.Content[i+1]
		typ, d, def := "any", "", v
		if v.Kind == yaml.MappingNode {
			def = mapValue(v, "default")
			if t := mapValue(v, "type"); t != nil {
				typ = t.Value
			}
			if x := mapValue(v, "description"); x != nil {
				d = cell(x.Value)
			}
		}
		fmt.Fprintf(&b, "| `%s` | %s | %s | %s |\n", k, typ, defaultValue(def), d)
	}
	return b.String()
}

func defaultValue(def *yaml.Node) string {
	if def == nil {
		return ""
	}
	var ds string
	if def.Kind == yaml.ScalarNode {
		ds = def.Value
		if ds == "" {
			ds = `""`
		}
	} else {
		f := *def
		setFlow(&f)
		d, _ := yaml.Marshal(&f)
		ds = strings.TrimSpace(string(d))
	}
	if r := []rune(ds); len(r) > 40 {
		ds = string(r[:37]) + "…"
	}
	return "`" + strings.ReplaceAll(ds, "|", "\\|") + "`"
}

func setFlow(n *yaml.Node) {
	n.Style = yaml.FlowStyle
	for i, c := range n.Content {
		x := *c
		setFlow(&x)
		n.Content[i] = &x
	}
}

func anchorNames(a *yaml.Node) string {
	if a == nil || a.Kind != yaml.MappingNode {
		return ""
	}
	var res []string
	for i := 0; i+1 < len(a.Content); i += 2 {
		res = append(res, "`"+a.Content[i].Value+"`")
	}
	return strings.Join(res, ", ")
}
