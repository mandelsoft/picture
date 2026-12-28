package pptx

import (
	"strconv"
	"strings"

	"github.com/mandelsoft/picture/pkg/formula"
)

// namespaces of formulas
const (
	nsMC   = "http://schemas.openxmlformats.org/markup-compatibility/2006"
	nsA14  = "http://schemas.microsoft.com/office/drawing/2010/main"
	nsMath = "http://schemas.openxmlformats.org/officeDocument/2006/math"
)

// omml returns a formula as Office Math (m:oMath), rpr the properties of
// its runs (a:rPr content without the element).
func omml(n formula.Node, rpr string) string {
	var b strings.Builder
	b.WriteString(`<m:oMath xmlns:m="` + nsMath + `">`)
	o := &ommlWriter{b: &b, rpr: rpr}
	o.node(n)
	b.WriteString(`</m:oMath>`)
	return b.String()
}

type ommlWriter struct {
	b   *strings.Builder
	rpr string
	// body is the operand of a big operator: the items after it up to a
	// relation or binary operator
	body []formula.Node
}

// items writes a sequence of nodes: the operands of big operators are
// part of them.
func (o *ommlWriter) items(ns []formula.Node) {
	for i := 0; i < len(ns); i++ {
		if s, ok := ns[i].(*formula.Scripts); ok {
			if a, ok := s.Base.(*formula.Atom); ok && a.Big {
				j := i + 1
				for j < len(ns) {
					if a, ok := ns[j].(*formula.Atom); ok && (a.Class == formula.Rel || a.Class == formula.Bin || a.Class == formula.Punct) {
						break
					}
					j++
				}
				o.body = ns[i+1 : j]
				o.node(s)
				i = j - 1
				continue
			}
		}
		o.node(ns[i])
	}
}

func (o *ommlWriter) run(text string, v formula.Variant) {
	o.b.WriteString(`<m:r>`)
	switch v {
	case formula.Upright:
		o.b.WriteString(`<m:rPr><m:sty m:val="p"/></m:rPr>`)
	case formula.Bold:
		o.b.WriteString(`<m:rPr><m:sty m:val="b"/></m:rPr>`)
	case formula.BoldItalic:
		o.b.WriteString(`<m:rPr><m:sty m:val="bi"/></m:rPr>`)
	}
	o.b.WriteString(`<a:rPr ` + o.rpr + `</a:rPr><m:t xml:space="preserve">` + esc(text) + `</m:t></m:r>`)
}

// arg writes an argument element (m:e, m:num …).
func (o *ommlWriter) arg(tag string, n formula.Node) {
	o.b.WriteString(`<m:` + tag + `>`)
	if n != nil {
		o.node(n)
	}
	o.b.WriteString(`</m:` + tag + `>`)
}

func (o *ommlWriter) chr(tag, c string) string {
	return `<m:` + tag + ` m:val="` + esc(c) + `"/>`
}

func (o *ommlWriter) node(n formula.Node) {
	b := o.b
	switch v := n.(type) {
	case *formula.Atom:
		o.run(v.Text, v.Variant)
	case *formula.Row:
		o.items(v.Items)
	case *formula.Space:
		o.run(strings.Repeat("\u2009", max(1, int(v.Em*4+0.5))), formula.Upright)
	case *formula.Frac:
		b.WriteString(`<m:f>`)
		if v.NoBar {
			b.WriteString(`<m:fPr><m:type m:val="noBar"/></m:fPr>`)
		}
		o.arg("num", v.Num)
		o.arg("den", v.Den)
		b.WriteString(`</m:f>`)
	case *formula.Scripts:
		if a, ok := v.Base.(*formula.Atom); ok && a.Big {
			// a big operator: n-ary with its limits
			b.WriteString(`<m:nary><m:naryPr>` + o.chr("chr", a.Text))
			if a.Limits {
				b.WriteString(`<m:limLoc m:val="undOvr"/>`)
			} else {
				b.WriteString(`<m:limLoc m:val="subSup"/>`)
			}
			if v.Sub == nil {
				b.WriteString(`<m:subHide m:val="1"/>`)
			}
			if v.Sup == nil {
				b.WriteString(`<m:supHide m:val="1"/>`)
			}
			b.WriteString(`</m:naryPr>`)
			o.arg("sub", v.Sub)
			o.arg("sup", v.Sup)
			b.WriteString(`<m:e>`)
			o.items(o.body)
			o.body = nil
			b.WriteString(`</m:e></m:nary>`)
			return
		}
		if a, ok := v.Base.(*formula.Atom); ok && a.Limits {
			// lim, max …: limits below and above
			inner := func() { o.node(v.Base) }
			if v.Sup != nil {
				b.WriteString(`<m:limUpp><m:e>`)
			}
			if v.Sub != nil {
				b.WriteString(`<m:limLow><m:e>`)
				b.WriteString(`<m:func><m:fName>`)
				inner()
				b.WriteString(`</m:fName><m:e/></m:func></m:e>`)
				o.arg("lim", v.Sub)
				b.WriteString(`</m:limLow>`)
			} else {
				inner()
			}
			if v.Sup != nil {
				b.WriteString(`</m:e>`)
				o.arg("lim", v.Sup)
				b.WriteString(`</m:limUpp>`)
			}
			return
		}
		switch {
		case v.Sup != nil && v.Sub != nil:
			b.WriteString(`<m:sSubSup>`)
			o.arg("e", v.Base)
			o.arg("sub", v.Sub)
			o.arg("sup", v.Sup)
			b.WriteString(`</m:sSubSup>`)
		case v.Sup != nil:
			b.WriteString(`<m:sSup>`)
			o.arg("e", v.Base)
			o.arg("sup", v.Sup)
			b.WriteString(`</m:sSup>`)
		default:
			b.WriteString(`<m:sSub>`)
			o.arg("e", v.Base)
			o.arg("sub", v.Sub)
			b.WriteString(`</m:sSub>`)
		}
	case *formula.Sqrt:
		b.WriteString(`<m:rad>`)
		if v.Index == nil {
			b.WriteString(`<m:radPr><m:degHide m:val="1"/></m:radPr><m:deg/>`)
		} else {
			o.arg("deg", v.Index)
		}
		o.arg("e", v.Body)
		b.WriteString(`</m:rad>`)
	case *formula.Delim:
		b.WriteString(`<m:d><m:dPr>` + o.chr("begChr", v.Left) + o.chr("endChr", v.Right) + `</m:dPr>`)
		o.arg("e", v.Body)
		b.WriteString(`</m:d>`)
	case *formula.Matrix:
		b.WriteString(`<m:m>`)
		if v.Align == "l" {
			cols := 0
			for _, r := range v.Cells {
				cols = max(cols, len(r))
			}
			b.WriteString(`<m:mPr><m:mcs><m:mc><m:mcPr><m:count m:val="` + itoa(cols) + `"/><m:mcJc m:val="left"/></m:mcPr></m:mc></m:mcs></m:mPr>`)
		}
		for _, r := range v.Cells {
			b.WriteString(`<m:mr>`)
			for _, c := range r {
				o.arg("e", c)
			}
			b.WriteString(`</m:mr>`)
		}
		b.WriteString(`</m:m>`)
	case *formula.Accent:
		switch v.Kind {
		case "overline", "underline":
			pos := "top"
			if v.Kind == "underline" {
				pos = "bot"
			}
			b.WriteString(`<m:bar><m:barPr><m:pos m:val="` + pos + `"/></m:barPr>`)
			o.arg("e", v.Body)
			b.WriteString(`</m:bar>`)
		default:
			c := map[string]string{"hat": "\u0302", "widehat": "\u0302", "bar": "\u0305", "vec": "\u20d7", "dot": "\u0307",
				"ddot": "\u0308", "tilde": "\u0303", "widetilde": "\u0303"}[v.Kind]
			b.WriteString(`<m:acc><m:accPr>` + o.chr("chr", c) + `</m:accPr>`)
			o.arg("e", v.Body)
			b.WriteString(`</m:acc>`)
		}
	}
}

func itoa(i int) string { return strconv.Itoa(i) }
