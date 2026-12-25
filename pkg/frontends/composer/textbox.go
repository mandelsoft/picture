package composer

var _ Element = (*TextBox)(nil)

// TextBox is a text element: a box sized by its text.
type TextBox struct {
	shape[*TextBox]
}

// NewTextBox returns a text element.
func NewTextBox(name ...string) *TextBox {
	t := &TextBox{}
	t.n, t.self = newNode("text", optName(name)), t
	return t
}

func init() {
	RegisterElementType("text", NewTextBox)
}
