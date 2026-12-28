package renderer

import (
	"fmt"
	"sort"
	"strings"
)

// item is an entry in the drawing order of an ordering context.
// An ordering context is the picture or a closed component instance.
// The elements of open instances are merged into the enclosing context.
type item struct {
	n     *node
	label bool      // only the label of an open instance
	key   []float64 // layers from the context down to the element
	chain []*node   // open instances containing the element (outermost first)
}

func (it *item) member(x *node) bool {
	if it.n == x {
		return true
	}
	for _, c := range it.chain {
		if c == x {
			return true
		}
	}
	return false
}

func layerKey(nd *node, parent []float64) ([]float64, error) {
	k := append([]float64(nil), parent...)
	l := nd.el.Layer
	v := 0.0
	if l != nil && l.Value != nil {
		v = *l.Value
	}
	// the parent layer is ignored in closed groups (no enclosing context)
	if l != nil && l.Parent != nil && len(k) > 0 {
		k[len(k)-1] = *l.Parent
	}
	return append(k, v), nil
}

func collect(s *scope, chain []*node, key []float64, out *[]*item) error {
	for _, nd := range s.nodes {
		if nd.kind == pointKind {
			continue
		}
		k, err := layerKey(nd, key)
		if err != nil {
			return err
		}
		if nd.kind == instKind && nd.open {
			ch := append(append([]*node(nil), chain...), nd)
			if err := collect(nd.inner, ch, k, out); err != nil {
				return err
			}
			if nd.hasLabels() {
				*out = append(*out, &item{n: nd, label: true, key: k, chain: chain})
			}
			continue
		}
		*out = append(*out, &item{n: nd, key: k, chain: chain})
	}
	return nil
}

func less(a, b []float64) bool {
	for i := 0; i < len(a) && i < len(b); i++ {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return false
}

// orderRef resolves the target of above/below: a (dot separated) path of
// element names, looked up like element references in points: in the scope
// of nd, the enclosing scopes and the element parameters (elementref) of
// the enclosing component instance.
func orderRef(nd *node, ref string) (*node, error) {
	ref = strings.TrimSpace(ref)
	m, err := nd.scope.lookupPath(ref, nd)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", nd, err)
	}
	if m == nil {
		return nil, fmt.Errorf("%s: unknown element %q", nd, strings.Split(ref, ".")[0])
	}
	return m, nil
}

type relation struct {
	x, y  *node
	above bool
}

// order returns the drawing order of an ordering context.
func order(s *scope) ([]*item, error) {
	var items []*item
	if err := collect(s, nil, nil, &items); err != nil {
		return nil, err
	}
	natural := append([]*item(nil), items...)
	sort.SliceStable(items, func(i, j int) bool { return less(items[i].key, items[j].key) })

	// relative order constraints, in document order
	var rels []relation
	seen := map[*node]bool{}
	for _, it := range natural {
		for _, x := range append(append([]*node(nil), it.chain...), it.n) {
			if seen[x] {
				continue
			}
			seen[x] = true
			for _, r := range []struct {
				ref   string
				above bool
			}{{x.el.Above, true}, {x.el.Below, false}} {
				if r.ref == "" {
					continue
				}
				y, err := orderRef(x, r.ref)
				if err != nil {
					return nil, err
				}
				rels = append(rels, relation{x: x, y: y, above: r.above})
			}
		}
	}
	if len(rels) == 0 {
		return items, nil
	}
	for _, r := range rels {
		found := false
		for _, it := range items {
			if it.member(r.y) {
				found = true
				if it.member(r.x) {
					return nil, fmt.Errorf("%s: cannot be ordered relative to %s, one contains the other", r.x, r.y)
				}
			}
		}
		if !found {
			return nil, fmt.Errorf("%s: %s is not in the same ordering context (it is part of a closed group)", r.x, r.y)
		}
	}
	if err := checkCycles(rels); err != nil {
		return nil, err
	}
	for _, r := range rels {
		var mx, rest []*item
		for _, it := range items {
			if it.member(r.x) {
				mx = append(mx, it)
			} else {
				rest = append(rest, it)
			}
		}
		pos := -1
		for i, it := range rest {
			if it.member(r.y) {
				if r.above {
					pos = i + 1
				} else if pos < 0 {
					pos = i
				}
			}
		}
		items = append(append(append([]*item(nil), rest[:pos]...), mx...), rest[pos:]...)
	}
	return items, nil
}

func checkCycles(rels []relation) error {
	edges := map[*node][]*node{}
	for _, r := range rels {
		edges[r.x] = append(edges[r.x], r.y)
	}
	state := map[*node]int{}
	var visit func(n *node, path []string) error
	visit = func(n *node, path []string) error {
		path = append(path, n.qualified())
		switch state[n] {
		case 1:
			return fmt.Errorf("cyclic above/below relation: %s", strings.Join(path, " -> "))
		case 2:
			return nil
		}
		state[n] = 1
		for _, m := range edges[n] {
			if err := visit(m, path); err != nil {
				return err
			}
		}
		state[n] = 2
		return nil
	}
	for _, r := range rels {
		if err := visit(r.x, nil); err != nil {
			return err
		}
	}
	return nil
}

// context renders an ordering context.
func (r *renderer) context(s *scope) error {
	items, err := order(s)
	if err != nil {
		return err
	}
	for _, it := range items {
		r.lensScene(s, it)
		if it.label {
			if err := r.labels(it.n); err != nil {
				return err
			}
			continue
		}
		if err := r.node(it.n); err != nil {
			return err
		}
	}
	return nil
}

// lensScene puts the picture drawn so far into a group shown by the lenses
// of a top level item (they show the picture below them).
func (r *renderer) lensScene(s *scope, it *item) {
	if s != r.l.root || it.label || !it.n.hasLens() {
		return
	}
	r.scenes++
	r.sceneID = fmt.Sprintf("pic-scene-%d", r.scenes)
	body := r.body.String()
	r.body.Reset()
	fmt.Fprintf(&r.body, `<g id="%s">`+"\n%s%s</g>\n", r.sceneID, r.bgRect, body)
	r.bgRect = ""
}
