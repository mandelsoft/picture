package pic

import (
	"go.yaml.in/yaml/v3"
)

// arranged parses the content of an align element ([ statements ], like
// a group) or a table ([ rows ]).
func (p *parser) arranged(typ string, m *yaml.Node) error {
	open := p.advance()
	if typ == "align" || typ == "tree" || typ == "graph" {
		ctx := ctxGroup
		if typ == "graph" {
			ctx = ctxGraph
		}
		b, err := p.statements(ctx, "]")
		if err != nil {
			return err
		}
		if _, err := p.expect("]"); err != nil {
			return err
		}
		if b.elements == nil {
			b.elements = &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
		}
		if typ == "graph" {
			// the statements of a graph are its nodes
			b.mapping(m)
			for i := 0; i+1 < len(m.Content); i += 2 {
				if m.Content[i].Value == "elements" && m.Content[i+1] == b.elements {
					m.Content[i].Value = "nodes"
				}
			}
			return nil
		}
		b.mapping(m)
		return nil
	}
	rows, err := p.tableRows("]")
	if err != nil {
		return err
	}
	if _, err := p.expect("]"); err != nil {
		return err
	}
	m.Content = append(m.Content, p.key("rows", open), rows)
	return nil
}

// tableRows parses the rows of a table: [ cells ] or repetitions with
// rows as body.
func (p *parser) tableRows(closer string) (*yaml.Node, error) {
	seq := p.node(yaml.SequenceNode, "!!seq", "", p.peek())
	for {
		t := p.peek()
		switch {
		case t.kind == tNL || p.is(t, ";"):
			p.advance()
		case p.is(t, closer):
			return seq, nil
		case p.is(t, "["):
			p.advance()
			row, err := p.cells("]")
			if err != nil {
				return nil, err
			}
			if _, err := p.expect("]"); err != nil {
				return nil, err
			}
			seq.Content = append(seq.Content, row)
		case t.kind == tWord && t.text == "repeat":
			e, err := p.repeat("rows")
			if err != nil {
				return nil, err
			}
			seq.Content = append(seq.Content, e)
		default:
			return nil, p.errorf(t.start, "table row ([ cells ]) or repeat expected, found %s", t)
		}
	}
}

// cells parses the cells of a table row: elements, texts (a single
// string), ~ (empty cell) or repetitions with cells as body.
func (p *parser) cells(closer string) (*yaml.Node, error) {
	seq := p.node(yaml.SequenceNode, "!!seq", "", p.peek())
	for {
		t := p.peek()
		switch {
		case t.kind == tNL || p.is(t, ";"):
			p.advance()
			continue
		case p.is(t, closer):
			return seq, nil
		case t.kind == tWord && t.text == "~":
			p.advance()
			seq.Content = append(seq.Content, p.node(yaml.ScalarNode, "!!null", "~", t))
		case t.kind == tString && p.endOfStatement(p.peekAt(1), closer):
			p.advance()
			seq.Content = append(seq.Content, p.text(t.text, t))
		case t.kind == tWord && t.text == "repeat":
			e, err := p.repeat("cells")
			if err != nil {
				return nil, err
			}
			seq.Content = append(seq.Content, e)
		default:
			b := &body{}
			if err := p.statement(ctxGroup, closer, b); err != nil {
				return nil, err
			}
			if b.elements == nil || len(b.elements.Content) != 1 || len(b.settings) > 0 || b.vars != nil || b.functions != nil {
				return nil, p.errorf(t.start, "table cell expected (element, text or ~)")
			}
			seq.Content = append(seq.Content, b.elements.Content[0])
		}
		if t := p.peek(); !p.endOfStatement(t, closer) {
			return nil, p.unexpected(t)
		}
	}
}
