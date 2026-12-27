package renderer

import (
	"fmt"
	"math"
	"strings"

	"github.com/mandelsoft/picture/pkg/expr"
	"github.com/mandelsoft/picture/pkg/geom"
	"github.com/mandelsoft/picture/pkg/spec"
)

// arrangement describes the elements of an align or table element.
type arrangement struct {
	table bool
	// tree describes the nodes of a tree element
	tree *treeInfo
	// graph describes the edges of a graph element
	graph *graphInfo
	// cells are the row and column of the first elements of the inner scope
	// (tables: the cells, row by row).
	cells      []cellPos
	rows, cols int
}

type cellPos struct{ row, col int }

// buildArranged builds an align or table element: a group whose elements
// are arranged.
func (n *node) buildArranged() error {
	el := n.el
	if len(n.el.Params) > 0 {
		return fmt.Errorf("%s: a %s has no parameters", n, n.typ)
	}
	if el.Flow != "" || el.FlowGap != nil {
		return fmt.Errorf("%s: flow and flowGap are not possible for a %s (use gap)", n, n.typ)
	}
	a := &arrangement{table: n.typ == "table"}
	var elems []*spec.Element
	if a.table {
		if el.Rows == nil {
			return fmt.Errorf("%s: a table needs rows", n)
		}
		for r, row := range el.Rows {
			for c, cell := range row {
				if cell == nil {
					continue
				}
				if cell.At != nil || len(cell.Around) > 0 {
					return n.fieldError("rows", fmt.Errorf("%s: cell %d/%d: the elements of cells are placed by the table (no at or around)", n, r+1, c+1))
				}
				a.cells = append(a.cells, cellPos{r, c})
				elems = append(elems, cell)
			}
			a.cols = max(a.cols, len(row))
		}
		a.rows = len(el.Rows)
	} else if el.Rows != nil {
		return fmt.Errorf("%s: rows are only possible for a table", n)
	}
	elems = append(elems, el.Elements...)
	n.arranged = a
	gap := spec.Absolute(0)
	return n.buildContent(n.typ, &spec.ComponentBody{Flow: "right", Gap: &gap, Anchors: el.Anchors, Elements: elems}, n.styles, nil)
}

func (n *node) fieldError(field string, err error) error {
	n.field = field
	return err
}

// arrange computes the positions of the arranged elements of a scope owned
// by an align or table element.
func (s *scope) arrange() error {
	o := s.owner
	a := o.arranged
	if a.tree != nil {
		return s.arrangeTree()
	}
	if a.graph != nil {
		return s.arrangeGraph()
	}
	s.positions = map[*node]geom.Vec{}
	var nodes []*node
	for i, m := range s.nodes {
		if a.table {
			if i >= len(a.cells) {
				break
			}
		} else if m.kind == lineKind || m.el.At != nil || len(m.el.Around) > 0 {
			continue
		}
		nodes = append(nodes, m)
	}
	if len(nodes) == 0 {
		return nil
	}
	boxes := make([]geom.Rect, len(nodes))
	anchors := make([]geom.Vec, len(nodes))
	names := make([]string, len(nodes))
	for i, m := range nodes {
		boxes[i] = m.flowBox(geom.Xform{Rot: m.rot, S: m.scale})
		name := m.el.Anchor
		if name == "" {
			name = o.el.CellAnchor
		}
		if name == "" && a.table {
			// the position in the cell (align: the centroid)
			name = "c"
		}
		names[i] = name
		if a.table {
			if _, ok := compass[strings.ToLower(name)]; !ok {
				return fmt.Errorf("%s: anchor %q: the position in a table cell is c or a compass direction (n, ne, e, ...)", m, name)
			}
		}
		p, err := m.localAnchor(name)
		if err != nil {
			return err
		}
		anchors[i] = p.Mul(m.scale).Rotate(m.rot)
	}
	var cellX, cellY string
	if o.el.Cell != nil {
		cellX, cellY = o.el.Cell.X, o.el.Cell.Y
	}
	if a.table {
		return s.arrangeTable(nodes, boxes, anchors, names, cellX, cellY)
	}
	return s.arrangeAlign(nodes, boxes, anchors, cellX, cellY)
}

// arrangeAlign puts the anchors of the elements onto a line: for an axis
// without gap all anchors get the same coordinate, for an axis with gap
// the elements follow each other: with cell pack the boxes have the
// distance gap, otherwise the anchors have the distance cell(sizes) + gap.
func (s *scope) arrangeAlign(nodes []*node, boxes []geom.Rect, anchors []geom.Vec, cellX, cellY string) error {
	o := s.owner
	var gx, gy *spec.Length
	if o.el.Gap != nil {
		gx, gy = o.el.Gap.X, o.el.Gap.Y
	}
	pos := make([]geom.Vec, len(nodes))
	axis := func(gap *spec.Length, fn string, coord func(*geom.Vec) *float64, min, max, size func(geom.Rect) float64) error {
		if gap == nil {
			for i := range nodes {
				*coord(&pos[i]) = -*coord(&anchors[i])
			}
			return nil
		}
		// relative: of the largest element along the axis
		largest := 0.0
		for i := range nodes {
			largest = math.Max(largest, size(boxes[i]))
		}
		g := gap.Apply(largest)
		if fn == "" {
			fn = "max"
		}
		if strings.EqualFold(fn, "pack") {
			next := 0.0
			for i := range nodes {
				c := next - min(boxes[i])
				*coord(&pos[i]) = c
				next = c + max(boxes[i]) + g
			}
			return nil
		}
		sizes := make([]float64, len(nodes))
		for i := range nodes {
			sizes[i] = size(boxes[i])
		}
		step, err := s.cellSize(fn, sizes)
		if err != nil {
			return err
		}
		step += g
		for i := range nodes {
			*coord(&pos[i]) = float64(i)*step - *coord(&anchors[i])
		}
		return nil
	}
	if err := axis(gx, cellX, func(v *geom.Vec) *float64 { return &v.X },
		func(r geom.Rect) float64 { return r.Min.X }, func(r geom.Rect) float64 { return r.Max.X }, geom.Rect.Width); err != nil {
		return err
	}
	// y: downwards in scope coordinates (columns grow downwards)
	if err := axis(gy, cellY, func(v *geom.Vec) *float64 { return &v.Y },
		func(r geom.Rect) float64 { return r.Min.Y }, func(r geom.Rect) float64 { return r.Max.Y }, geom.Rect.Height); err != nil {
		return err
	}
	for i, m := range nodes {
		s.positions[m] = pos[i]
	}
	return nil
}

// arrangeTable puts the elements into the cells of a grid: the columns
// are as wide as their widest element (cell pack) or all as wide as
// cell(widths), the rows accordingly. The anchor of an element selects its
// position in the cell.
func (s *scope) arrangeTable(nodes []*node, boxes []geom.Rect, anchors []geom.Vec, names []string, cellX, cellY string) error {
	o := s.owner
	a := o.arranged
	// relative: of the largest element per axis
	var lw, lh float64
	for _, b := range boxes {
		lw, lh = math.Max(lw, b.Width()), math.Max(lh, b.Height())
	}
	gx, gy := o.el.Gap.Apply(0, lw, lh)
	extent := func(fn string, count int, idx func(cellPos) int, size func(geom.Rect) float64) ([]float64, error) {
		res := make([]float64, count)
		if fn == "" || strings.EqualFold(fn, "pack") {
			for i := range nodes {
				k := idx(a.cells[i])
				res[k] = math.Max(res[k], size(boxes[i]))
			}
			return res, nil
		}
		sizes := make([]float64, len(nodes))
		for i := range nodes {
			sizes[i] = size(boxes[i])
		}
		v, err := s.cellSize(fn, sizes)
		if err != nil {
			return nil, err
		}
		for k := range res {
			res[k] = v
		}
		return res, nil
	}
	widths, err := extent(cellX, a.cols, func(c cellPos) int { return c.col }, geom.Rect.Width)
	if err != nil {
		return err
	}
	heights, err := extent(cellY, a.rows, func(c cellPos) int { return c.row }, geom.Rect.Height)
	if err != nil {
		return err
	}
	starts := func(ext []float64, gap float64) []float64 {
		res := make([]float64, len(ext))
		for k := 1; k < len(ext); k++ {
			res[k] = res[k-1] + ext[k-1] + gap
		}
		return res
	}
	xs, ys := starts(widths, gx), starts(heights, gy)
	for i, m := range nodes {
		c := a.cells[i]
		d := compass[strings.ToLower(names[i])]
		w, h := widths[c.col], heights[c.row]
		target := geom.Vec{X: xs[c.col] + w/2 + d.X*w/2, Y: ys[c.row] + h/2 + d.Y*h/2}
		// the box of the element is put into the cell like its anchor
		box := boxes[i]
		bp := geom.Vec{X: (box.Min.X+box.Max.X)/2 + d.X*box.Width()/2, Y: (box.Min.Y+box.Max.Y)/2 + d.Y*box.Height()/2}
		s.positions[m] = target.Sub(bp)
	}
	return nil
}

// cellSize computes the cell size from the sizes of the elements: max,
// min, avg or a function of the document taking the list of sizes.
func (s *scope) cellSize(fn string, sizes []float64) (float64, error) {
	switch strings.ToLower(fn) {
	case "max":
		v := 0.0
		for _, x := range sizes {
			v = math.Max(v, x)
		}
		return v, nil
	case "min":
		v := math.Inf(1)
		for _, x := range sizes {
			v = math.Min(v, x)
		}
		return v, nil
	case "avg":
		v := 0.0
		for _, x := range sizes {
			v += x
		}
		return v / float64(len(sizes)), nil
	}
	var list []string
	for _, x := range sizes {
		list = append(list, expr.FormatNumber(x))
	}
	r, err := s.l.doc.Env().Eval(fmt.Sprintf("%s([%s])", fn, strings.Join(list, ", ")))
	if err != nil {
		return 0, fmt.Errorf("%s: cell %s: %w", s.owner, fn, err)
	}
	v, err := expr.Number(r)
	if err != nil {
		return 0, fmt.Errorf("%s: cell %s: %w", s.owner, fn, err)
	}
	return v, nil
}
