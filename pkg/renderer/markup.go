package renderer

import (
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/mandelsoft/picture/pkg/spec"
)

// span is a part of a text with markup: its text and its settings
// (overriding those of the text), script is the level of super- (positive)
// or subscripts (negative), shifts the baseline shifts of the levels
// (+1: super, -1: sub, outermost first).
type span struct {
	text   string
	set    spec.Text
	shifts []int
	// math is set for a formula ($...$): text is its source
	math bool
}

// markupParser parses the inline markup of a text.
type markupParser struct {
	src    []rune
	pos    int
	styles *spec.Styles
	res    []span
}

// parseMarkup splits a text with markup into spans.
func parseMarkup(s string, styles *spec.Styles) ([]span, error) {
	p := &markupParser{src: []rune(s), styles: styles}
	if err := p.seq(spec.Text{}, nil, ""); err != nil {
		return nil, fmt.Errorf("markup: %w", err)
	}
	return p.res, nil
}

func (p *markupParser) at(s string) bool {
	return strings.HasPrefix(string(p.src[p.pos:min(len(p.src), p.pos+len([]rune(s)))]), s)
}

// add appends text with the given settings.
func (p *markupParser) add(text string, set spec.Text, shifts []int) {
	if text == "" {
		return
	}
	if n := len(p.res); n > 0 && !p.res[n-1].math && sameSpan(p.res[n-1], set, shifts) {
		p.res[n-1].text += text
		return
	}
	p.res = append(p.res, span{text: text, set: set, shifts: shifts})
}

func sameSpan(s span, set spec.Text, shifts []int) bool {
	if len(s.shifts) != len(shifts) {
		return false
	}
	for i := range shifts {
		if s.shifts[i] != shifts[i] {
			return false
		}
	}
	a, _ := yaml.Marshal(s.set)
	b, _ := yaml.Marshal(set)
	return string(a) == string(b)
}

// seq parses the text up to end ("" for the end of the text).
func (p *markupParser) seq(set spec.Text, shifts []int, end string) error {
	start := p.pos
	var buf strings.Builder
	flush := func() { p.add(buf.String(), set, shifts); buf.Reset() }
	for p.pos < len(p.src) {
		if end != "" && p.at(end) {
			flush()
			p.pos += len([]rune(end))
			return nil
		}
		c := p.src[p.pos]
		switch {
		case c == '\\' && p.pos+1 < len(p.src):
			buf.WriteRune(p.src[p.pos+1])
			p.pos += 2
		case p.at("**"):
			flush()
			p.pos += 2
			if err := p.seq(with(set, func(t *spec.Text) { t.Bold = ptr(true) }), shifts, "**"); err != nil {
				return err
			}
		case p.at("__"):
			flush()
			p.pos += 2
			if err := p.seq(with(set, func(t *spec.Text) { t.Underline = ptr(true) }), shifts, "__"); err != nil {
				return err
			}
		case c == '*':
			flush()
			p.pos++
			if err := p.seq(with(set, func(t *spec.Text) { t.Italic = ptr(true) }), shifts, "*"); err != nil {
				return err
			}
		case p.at("^{") || p.at("_{"):
			flush()
			dir := 1
			if c == '_' {
				dir = -1
			}
			p.pos += 2
			if err := p.seq(set, append(append([]int(nil), shifts...), dir), "}"); err != nil {
				return err
			}
		case c == '[':
			flush()
			p.pos++
			if err := p.bracket(set, shifts); err != nil {
				return err
			}
		case c == '$':
			flush()
			start := p.pos
			p.pos++
			var f strings.Builder
			for p.pos < len(p.src) && p.src[p.pos] != '$' {
				if p.src[p.pos] == '\\' && p.pos+1 < len(p.src) && p.src[p.pos+1] == '$' {
					p.pos++
				}
				f.WriteRune(p.src[p.pos])
				p.pos++
			}
			if p.pos >= len(p.src) {
				return fmt.Errorf("missing $ of the formula at position %d", start)
			}
			p.pos++
			p.res = append(p.res, span{text: f.String(), set: set, shifts: shifts, math: true})
		default:
			buf.WriteRune(c)
			p.pos++
		}
	}
	if end != "" {
		return fmt.Errorf("missing %q for the markup at position %d", end, start)
	}
	flush()
	return nil
}

// bracket parses a span with settings: [text]{settings}.
func (p *markupParser) bracket(set spec.Text, shifts []int) error {
	start := p.pos - 1
	// find the settings first: the text is parsed with them
	depth, i := 0, p.pos
	for ; i < len(p.src); i++ {
		switch p.src[i] {
		case '\\':
			i++
		case '[':
			depth++
		case ']':
			depth--
		}
		if depth < 0 {
			break
		}
	}
	if i+1 >= len(p.src) || p.src[i+1] != '{' {
		return fmt.Errorf("[ at position %d: settings {...} expected after ] (use \\[ for the character)", start)
	}
	j, depth := i+1, 0
	for ; j < len(p.src); j++ {
		if p.src[j] == '{' {
			depth++
		} else if p.src[j] == '}' {
			depth--
			if depth == 0 {
				break
			}
		}
	}
	if j >= len(p.src) {
		return fmt.Errorf("[ at position %d: missing } of the settings", start)
	}
	var t spec.Text
	if err := yaml.Unmarshal([]byte(string(p.src[i+1:j+1])), &t); err != nil {
		return fmt.Errorf("[ at position %d: settings: %w", start, err)
	}
	if t.Value != "" {
		return fmt.Errorf("[ at position %d: value is not possible in settings", start)
	}
	if t.Style != "" {
		if p.styles == nil {
			return fmt.Errorf("[ at position %d: unknown style %q", start, t.Style)
		}
		st, err := p.styles.TextStyle(&t, "settings")
		if err != nil {
			return fmt.Errorf("[ at position %d: %w", start, err)
		}
		t = *st
	}
	inner := set
	spec.Merge(&inner, &t)
	inner.Value = ""
	end := j + 1
	p.src = append(append(append([]rune(nil), p.src[:i]...), '\x00'), p.src[end:]...)
	if err := p.seq(inner, shifts, "\x00"); err != nil {
		return err
	}
	return nil
}

func with(set spec.Text, f func(t *spec.Text)) spec.Text {
	f(&set)
	return set
}

func ptr[T any](v T) *T { return &v }
