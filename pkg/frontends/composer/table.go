package composer

import (
	"go.yaml.in/yaml/v3"
)

var _ Element = (*Table)(nil)

// Table is a table: elements in rows and columns. Its rows are added with
// Row and Repeat.
type Table struct {
	common[*Table]
	*Rows
}

// NewTable returns a table. Its rows are added to it.
func NewTable(name ...string) *Table {
	t := &Table{Rows: &Rows{}}
	t.n, t.self = newNode("table", optName(name)), t
	t.n.rows = t.Rows
	return t
}

// Gap sets the distance between columns and rows: a number or a GapSpec.
func (t *Table) Gap(v any) *Table { return t.set(FieldGap, v) }

// Cell sets the cell size: pack (default), max, min, avg, a function name
// or a CellSpec.
func (t *Table) Cell(v any) *Table { return t.set(FieldCell, v) }

// CellAnchor sets the default position of the elements in their cells: c
// (default) or a compass direction.
func (t *Table) CellAnchor(anchor any) *Table { return t.set(FieldCellAnchor, anchor) }

// Anchors defines named anchors.
func (t *Table) Anchors(anchors map[string]Point) *Table { return t.set(FieldAnchors, anchors) }

// Rows are the rows of a table or of a repetition of rows.
type Rows struct {
	rows []any // *Row, *repeat
}

// Row adds a row. Its cells are added to the returned row.
func (r *Rows) Row() *Row {
	row := &Row{Container: &Container{}}
	r.rows = append(r.rows, row)
	return row
}

// Repeat adds a repetition of rows. The repeated rows are added to the
// returned rows.
func (r *Rows) Repeat(s Spec) *Rows {
	rep := &repeat{spec: s, rows: &Rows{}}
	r.rows = append(r.rows, rep)
	return rep.rows
}

func (r *Rows) node() (*yaml.Node, error) {
	seq := sequence()
	for _, it := range r.rows {
		var n *yaml.Node
		var err error
		switch it := it.(type) {
		case *Row:
			n, err = it.Container.node(true)
			if n != nil {
				n.Style = yaml.FlowStyle
			}
		case *repeat:
			n, err = it.node(false)
		}
		if err != nil {
			return nil, err
		}
		seq.Content = append(seq.Content, n)
	}
	return seq, nil
}

// Row is a row of a table: its cells are elements (added with the methods
// of Container), texts and empty cells.
type Row struct {
	*Container
}

// Cell adds a text cell (a text element).
func (r *Row) Cell(text string) *Row {
	r.items = append(r.items, text)
	return r
}

// Empty adds an empty cell.
func (r *Row) Empty() *Row {
	r.items = append(r.items, nil)
	return r
}

// Repeat adds a repetition of cells. The repeated cells are added to the
// returned row.
func (r *Row) Repeat(s Spec) *Row {
	return &Row{Container: r.Container.Repeat(s)}
}

func init() {
	RegisterElementType("table", NewTable)
}
