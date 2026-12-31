package composer

var _ specValue = (*TextSpec)(nil)

// TextSpec is a text specification (texts, captions, labels). A text can
// also be given by a string or an Expr.
type TextSpec struct {
	value[*TextSpec]
}

// Text returns a text specification with a value (string or Expr; nil:
// none, for example to set the style of a text given elsewhere).
func Text(v any) *TextSpec {
	t := &TextSpec{}
	t.value = newValue(t)
	if v != nil {
		t.set(FieldValue, v)
	}
	return t
}

// Font sets the font family.
func (t *TextSpec) Font(f any) *TextSpec { return t.set(FieldFont, f) }

// Size sets the font size.
func (t *TextSpec) Size(s any) *TextSpec { return t.set(FieldSize, s) }

// Color sets the color (string or Expr).
func (t *TextSpec) Color(c any) *TextSpec { return t.set(FieldColor, c) }

// Gradient paints the text with a color gradient instead of its color.
func (t *TextSpec) Gradient(g *GradientSpec) *TextSpec { return t.set(FieldGradient, g) }

// Bold sets bold.
func (t *TextSpec) Bold(v ...any) *TextSpec { return t.set(FieldBold, flag(v)) }

// Italic sets italic.
func (t *TextSpec) Italic(v ...any) *TextSpec { return t.set(FieldItalic, flag(v)) }

// Underline sets underline.
func (t *TextSpec) Underline(v ...any) *TextSpec { return t.set(FieldUnderline, flag(v)) }

// LineHeight sets the line height (factor of the font size).
func (t *TextSpec) LineHeight(h any) *TextSpec { return t.set(FieldLineHeight, h) }

// Align sets the alignment of the lines: left, center, right.
func (t *TextSpec) Align(a any) *TextSpec { return t.set(FieldAlign, a) }

// Position sets the position: an anchor of the element, for lines start,
// end, middle, v1, ... or a fraction.
func (t *TextSpec) Position(p any) *TextSpec { return t.set(FieldPosition, p) }

// Anchor sets the side of the text box put onto the position.
func (t *TextSpec) Anchor(a any) *TextSpec { return t.set(FieldAnchor, a) }

// Offset moves the text.
func (t *TextSpec) Offset(dx, dy any) *TextSpec { return t.set(FieldOffset, []any{dx, dy}) }

// Rotate rotates the text.
func (t *TextSpec) Rotate(deg any) *TextSpec { return t.set(FieldRotate, deg) }

// Upright keeps the text upright.
func (t *TextSpec) Upright(v ...any) *TextSpec { return t.set(FieldUpright, flag(v)) }

// Gap sets the distance from the line or the element.
func (t *TextSpec) Gap(g any) *TextSpec { return t.set(FieldGap, g) }

// Side sets the side of a line text: left or right.
func (t *TextSpec) Side(s any) *TextSpec { return t.set(FieldSide, s) }

// Resizable selects whether the label is scaled with enclosing groups and
// instances (false: it keeps its size).
func (t *TextSpec) Resizable(v ...any) *TextSpec { return t.set(FieldResizable, flag(v)) }

// Along puts the text along the line.
func (t *TextSpec) Along(v ...any) *TextSpec { return t.set(FieldAlong, flag(v)) }

// Fit scales the text to fit into the element.
func (t *TextSpec) Fit(v ...any) *TextSpec { return t.set(FieldFit, flag(v)) }

// Background sets the background color of the text box.
func (t *TextSpec) Background(c any) *TextSpec { return t.set(FieldBackground, c) }

// Border sets the border of the text box (shorthand or StrokeSpec).
func (t *TextSpec) Border(b any) *TextSpec { return t.set(FieldBorder, b) }

// Padding sets the padding of the text box.
func (t *TextSpec) Padding(p any) *TextSpec { return t.set(FieldPadding, p) }

// Style sets the text style (the name of a style with text fields).
func (t *TextSpec) Style(s any) *TextSpec { return t.set(FieldStyle, s) }

// Radius sets the corner radius of the text box.
func (t *TextSpec) Radius(r any) *TextSpec { return t.set(FieldRadius, r) }

// Scale scales the text: a factor or [x, y].
func (t *TextSpec) Scale(s any) *TextSpec { return t.set(FieldScale, s) }

// Opacity sets the opacity of the text.
func (t *TextSpec) Opacity(o any) *TextSpec { return t.set(FieldOpacity, o) }
