package composer

var _ Element = (*Line)(nil)

// Line is a line (types line, connector, arrow).
type Line struct {
	common[*Line]
}

func newLine(typ, name string) *Line {
	l := &Line{}
	l.n, l.self = newNode(typ, name), l
	return l
}

// From sets the start of the line.
func (l *Line) From(p Point) *Line { return l.set(FieldFrom, p) }

// To sets the end of the line.
func (l *Line) To(p Point) *Line { return l.set(FieldTo, p) }

// Via sets the via points of the line.
func (l *Line) Via(p ...Point) *Line { return l.set(FieldVia, p) }

// Arrow sets the line end symbols: "end", "start", "both", "none", a
// shorthand like "hollow diamond" or an ArrowSpec.
func (l *Line) Arrow(v any) *Line { return l.set(FieldArrow, v) }

// Stroke sets the stroke: a shorthand like "2 dashed red", an Expr or a
// StrokeSpec.
func (l *Line) Stroke(v any) *Line { return l.set(FieldStroke, v) }

// Corners rounds or cuts the corners at the via points: a size or a
// CornerSpec.
func (l *Line) Corners(v any) *Line { return l.set(FieldCorners, v) }

// NewLine returns a line.
func NewLine(name ...string) *Line { return newLine("line", optName(name)) }

// NewConnector returns a connector (a line).
func NewConnector(name ...string) *Line { return newLine("connector", optName(name)) }

// NewArrowLine returns a line with an arrow head at its end (type arrow).
func NewArrowLine(name ...string) *Line { return newLine("arrow", optName(name)) }

func init() {
	RegisterElementType("line", NewLine)
	RegisterElementType("arrow", NewArrowLine)
	RegisterElementType("connector", NewConnector)
}
