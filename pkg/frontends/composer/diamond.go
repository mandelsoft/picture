package composer

var _ Element = (*Diamond)(nil)

// Diamond is a diamond (types diamond, rhombus).
type Diamond struct {
	shape[*Diamond]
}

func newDiamond(typ, name string) *Diamond {
	d := &Diamond{}
	d.n, d.self = newNode(typ, name), d
	return d
}

// NewDiamond returns a diamond.
func NewDiamond(name ...string) *Diamond { return newDiamond("diamond", optName(name)) }

func init() {
	RegisterElementType("diamond", NewDiamond)
	RegisterElementType("rhombus", func(name ...string) *Diamond { return newDiamond("rhombus", optName(name)) })
}
