package renderer

import (
	"fmt"

	"github.com/mandelsoft/picture/pkg/spec"
)

// collapseGroups replaces the closed groups of a graph by nodes: the
// frame of a closed group is shown as a node with its caption (or text)
// inside, its members are omitted, edges to its members are redirected
// to it (edges inside of the group are omitted, duplicates are merged).
// Enclosing groups contain the node of the closed group instead of its
// members. The graph element of the node is replaced by the result.
func (n *node) collapseGroups() error {
	if d := n.el.GroupDefaults; d != nil {
		res := *n.el
		res.GroupDefaults = nil
		res.Groups = nil
		for _, gr := range n.el.Groups {
			if gr != nil {
				c := &spec.Element{}
				spec.Merge(c, d)
				spec.Merge(c, gr)
				gr = c
			}
			res.Groups = append(res.Groups, gr)
		}
		n.el = &res
	}
	el := n.el
	names := map[string]int{}
	for i, gr := range el.Groups {
		if gr == nil {
			continue
		}
		name := gr.Name
		if name == "" {
			name = fmt.Sprintf("group_%d", i+1)
		}
		names[name] = i
	}
	closed := make([]bool, len(el.Groups))
	any := false
	if c := el.Collapsed; c != nil {
		if c.All != nil && *c.All {
			for i := range closed {
				closed[i] = true
			}
		}
		for _, name := range c.Names {
			i, ok := names[name]
			if !ok {
				return n.fieldError("collapsed", fmt.Errorf("%s: collapsed: unknown group %q", n, name))
			}
			closed[i] = true
		}
	}
	for i, gr := range el.Groups {
		if gr != nil && gr.Collapsed != nil {
			if gr.Collapsed.Names != nil {
				return n.fieldError("groups", fmt.Errorf("%s: groups[%d]: collapsed: true or false expected", n, i+1))
			}
			if gr.Collapsed.All != nil {
				closed[i] = *gr.Collapsed.All
			}
		}
	}
	for _, c := range closed {
		any = any || c
	}
	if !any {
		return n.stripCollapsed()
	}
	// the direct members of the groups (names of nodes and groups)
	direct := make([][]string, len(el.Groups))
	for i, gr := range el.Groups {
		if gr == nil {
			continue
		}
		for _, p := range gr.Around {
			if r := pointRef(p); r != "" {
				direct[i] = append(direct[i], r)
			}
		}
	}
	// hidden: the outermost closed group a node or group is part of
	hidden := map[string]string{}
	var hide func(group string, i int, depth int) error
	hide = func(group string, i int, depth int) error {
		if depth > len(el.Groups) {
			return fmt.Errorf("%s: groups: group %s contains itself", n, group)
		}
		for _, m := range direct[i] {
			if _, ok := hidden[m]; !ok {
				hidden[m] = group
			}
			if j, ok := names[m]; ok {
				if err := hide(group, j, depth+1); err != nil {
					return err
				}
			}
		}
		return nil
	}
	// outermost closed groups: not contained in another closed group
	inClosed := map[string]bool{}
	for i := range el.Groups {
		if closed[i] {
			var mark func(i, depth int)
			mark = func(i, depth int) {
				for _, m := range direct[i] {
					if j, ok := names[m]; ok && depth < len(el.Groups) && !inClosed[m] {
						inClosed[m] = true
						mark(j, depth+1)
					}
				}
			}
			mark(i, 0)
		}
	}
	res := *el
	res.Groups = nil
	res.Elements = nil
	res.Collapsed = nil
	var nodes []*spec.Element
	for i, gr := range el.Groups {
		if gr == nil {
			res.Groups = append(res.Groups, gr)
			continue
		}
		name := gr.Name
		if name == "" {
			name = fmt.Sprintf("group_%d", i+1)
		}
		if inClosed[name] {
			continue // part of a closed group
		}
		c := &spec.Element{}
		spec.Merge(c, gr)
		c.Name, c.Collapsed = name, nil
		if closed[i] {
			if err := hide(name, i, 0); err != nil {
				return err
			}
			// the node of the closed group, its caption inside
			c.Around, c.Gap = nil, nil
			if c.Text == nil && c.Caption != nil {
				t := *c.Caption
				t.Position, t.Anchor, t.Offset, t.Gap = "", "", nil, nil
				c.Text = &t
			}
			c.Caption = nil
			if c.Type == "" && len(c.Style) == 0 {
				c.Type = "box"
			}
			nodes = append(nodes, c)
			continue
		}
		res.Groups = append(res.Groups, c)
	}
	// enclosing groups contain the closed groups instead of their members
	for _, c := range res.Groups {
		if c == nil {
			continue
		}
		var around []*spec.Point
		seen := map[string]bool{}
		for _, p := range c.Around {
			r := pointRef(p)
			if h, ok := hidden[r]; ok {
				r = h
				p, _ = spec.ParsePoint(h)
			}
			if r != "" {
				if seen[r] {
					continue
				}
				seen[r] = true
			}
			around = append(around, p)
		}
		c.Around = around
	}
	// the elements: the nodes of the closed groups first
	res.Elements = append(res.Elements, nodes...)
	edges := map[[2]string]bool{}
	redirect := func(p *spec.Point) (*spec.Point, string) {
		r := pointRef(p)
		h, ok := hidden[r]
		if !ok {
			return p, r
		}
		t := p.Terms[0]
		if len(t.Path) > 0 && spec.IsClipAnchor(t.Path[len(t.Path)-1]) || spec.IsClipAnchor(t.Anchor) {
			q, _ := spec.ParsePoint(h + ".*")
			return q, h
		}
		q, _ := spec.ParsePoint(h)
		return q, h
	}
	for _, e := range el.Elements {
		if e == nil {
			res.Elements = append(res.Elements, e)
			continue
		}
		if spec.InferType(e) != "line" {
			if _, ok := hidden[e.Name]; ok && e.Name != "" {
				continue
			}
			res.Elements = append(res.Elements, e)
			continue
		}
		from, a := redirect(e.From)
		to, b := redirect(e.To)
		if a != "" && a == b {
			continue // inside of a closed group
		}
		if (from != e.From || to != e.To) && a != "" && b != "" {
			if edges[[2]string{a, b}] {
				continue // merged
			}
			c := &spec.Element{}
			spec.Merge(c, e)
			c.From, c.To = from, to
			e = c
		}
		if a != "" && b != "" {
			edges[[2]string{a, b}] = true
		}
		res.Elements = append(res.Elements, e)
	}
	n.el = &res
	return nil
}

// stripCollapsed removes the collapsed settings of the groups.
func (n *node) stripCollapsed() error {
	res := *n.el
	res.Collapsed = nil
	res.Groups = nil
	for _, gr := range n.el.Groups {
		if gr != nil && gr.Collapsed != nil {
			c := &spec.Element{}
			spec.Merge(c, gr)
			c.Collapsed = nil
			gr = c
		}
		res.Groups = append(res.Groups, gr)
	}
	n.el = &res
	return nil
}

// normalizeGraph checks the nodes, edges and groups of a graph and
// replaces them by the elements of the graph (nodes and lines) and frames
// around the members of the groups.
func (n *node) normalizeGraph() error {
	el := n.el
	if len(el.Elements) > 0 {
		return n.fieldError("elements", fmt.Errorf("%s: a graph has nodes and edges (no elements)", n))
	}
	res := *el
	res.Nodes, res.Edges, res.Elements = nil, nil, nil
	for i, e := range el.Nodes {
		if e == nil {
			return n.fieldError("nodes", fmt.Errorf("%s: nodes[%d] is empty", n, i+1))
		}
		if spec.InferType(e) == "line" {
			return n.fieldError("nodes", fmt.Errorf("%s: nodes[%d]: lines are edges", n, i+1))
		}
		res.Elements = append(res.Elements, e)
	}
	if el.Edges != nil {
		if el.Edges.Spec != nil {
			return n.fieldError("edges", fmt.Errorf("%s: edges: the list of the edges expected (the defaults are given by edgeDefaults)", n))
		}
		for i, e := range el.Edges.List {
			if e == nil {
				return n.fieldError("edges", fmt.Errorf("%s: edges[%d] is empty", n, i+1))
			}
			l := e
			if l.Type == "" && len(l.Style) == 0 {
				if el.EdgeDefaults == nil || (el.EdgeDefaults.Type == "" && len(el.EdgeDefaults.Style) == 0) {
					c := *e
					c.Type = "line"
					l = &c
				}
			}
			if l.From == nil || l.To == nil {
				return n.fieldError("edges", fmt.Errorf("%s: edges[%d]: from and to expected", n, i+1))
			}
			res.Elements = append(res.Elements, l)
		}
	}
	res.Groups = nil
	for i, gr := range el.Groups {
		if gr == nil {
			return n.fieldError("groups", fmt.Errorf("%s: groups[%d] is empty", n, i+1))
		}
		if len(gr.Around) > 0 {
			return n.fieldError("groups", fmt.Errorf("%s: groups[%d]: the members are given by members", n, i+1))
		}
		c := *gr
		c.Members = nil
		c.Around = nil
		for _, m := range gr.Members {
			p, err := spec.ParsePoint(m)
			if err != nil || pointRef(p) != m {
				return n.fieldError("groups", fmt.Errorf("%s: groups[%d]: members: node or group name expected, found %q", n, i+1, m))
			}
			c.Around = append(c.Around, p)
		}
		res.Groups = append(res.Groups, &c)
	}
	n.el = &res
	return nil
}
