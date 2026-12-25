package ooxml

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"regexp"
	"strconv"
)

// Presentation returns the name of the presentation part.
func (p *Package) Presentation() (string, error) {
	if n, ok := p.Related("", "officeDocument"); ok {
		return n, nil
	}
	return "", fmt.Errorf("no PowerPoint presentation: no main document")
}

var (
	sldIDExp = regexp.MustCompile(`<(?:\w+:)?sldId\b[^>]*?\sr:id="([^"]+)"`)
	sldSzExp = regexp.MustCompile(`<(?:\w+:)?sldSz\b[^>]*>`)
	cxExp    = regexp.MustCompile(`\scx="(\d+)"`)
	cyExp    = regexp.MustCompile(`\scy="(\d+)"`)
)

// Slides returns the parts of the slides in their order and the slide size.
func (p *Package) Slides() ([]string, Rect, error) {
	pres, err := p.Presentation()
	if err != nil {
		return nil, Rect{}, err
	}
	data, err := p.Get(pres)
	if err != nil {
		return nil, Rect{}, err
	}
	size := Rect{W: DefaultWidth, H: DefaultHeight}
	if sz := sldSzExp.Find(data); sz != nil {
		if m := cxExp.FindSubmatch(sz); m != nil {
			size.W, _ = strconv.ParseInt(string(m[1]), 10, 64)
		}
		if m := cyExp.FindSubmatch(sz); m != nil {
			size.H, _ = strconv.ParseInt(string(m[1]), 10, 64)
		}
	}
	r, err := p.Rels(pres)
	if err != nil {
		return nil, Rect{}, err
	}
	byID := map[string]string{}
	for _, e := range r.Rels {
		byID[e.ID] = Target(pres, e)
	}
	var res []string
	for _, m := range sldIDExp.FindAllSubmatch(data, -1) {
		s, ok := byID[string(m[1])]
		if !ok {
			return nil, Rect{}, fmt.Errorf("%s: unknown slide Relationship %s", pres, m[1])
		}
		res = append(res, s)
	}
	return res, size, nil
}

////////////////////////////////////////////////////////////////////////////////
// shape trees

// Span is a top level element of a shape tree.
type Span struct {
	Name       string
	Start, End int
}

// ShapeTree returns the content of the shape tree of a slide (the
// positions after its start and before its end tag) and its top level
// elements.
func ShapeTree(src []byte) (int, int, []Span, error) {
	d := xml.NewDecoder(bytes.NewReader(src))
	depth, tree, start := 0, -1, -1
	var children []Span
	for {
		off := int(d.InputOffset())
		tok, err := d.RawToken()
		if err == io.EOF {
			return 0, 0, nil, fmt.Errorf("no shape tree")
		}
		if err != nil {
			return 0, 0, nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			depth++
			switch {
			case tree < 0 && t.Name.Local == "spTree":
				tree, start = depth, int(d.InputOffset())
			case tree >= 0 && depth == tree+1:
				children = append(children, Span{Name: t.Name.Local, Start: off})
			}
		case xml.EndElement:
			switch {
			case tree >= 0 && depth == tree+1:
				children[len(children)-1].End = int(d.InputOffset())
			case depth == tree:
				return start, off, children, nil
			}
			depth--
		}
	}
}

var (
	phExp     = regexp.MustCompile(`<(?:\w+:)?ph\b[^>]*>`)
	typeExp   = regexp.MustCompile(`\stype="([^"]+)"`)
	idxExp    = regexp.MustCompile(`\sidx="([^"]+)"`)
	xfrmExp   = regexp.MustCompile(`<(?:\w+:)?off\s+x="(-?\d+)"\s+y="(-?\d+)"\s*/>\s*<(?:\w+:)?ext\s+cx="(\d+)"\s+cy="(\d+)"`)
	CNvPrExp  = regexp.MustCompile(`<(?:\w+:)?cNvPr\b[^>]*?\sid="(\d+)"`)
	RelIDExp  = regexp.MustCompile(`\sr:(?:id|embed|link|pict|dm|lo|qs|cs)="([^"]+)"`)
	TimingExp = regexp.MustCompile(`(?s)<p:timing>.*?</p:timing>|<p:timing/>`)
)

// Placeholder returns the kind of the placeholder of a shape: title, body
// or "" (no placeholder or another one).
func Placeholder(shape []byte) string {
	ph := phExp.Find(shape)
	if ph == nil {
		return ""
	}
	typ := ""
	if m := typeExp.FindSubmatch(ph); m != nil {
		typ = string(m[1])
	}
	switch typ {
	case "title", "ctrTitle":
		return "title"
	case "body", "obj", "":
		if typ == "" && idxExp.Find(ph) == nil {
			return ""
		}
		return "body"
	}
	return ""
}

func Xfrm(shape []byte) (Rect, bool) {
	m := xfrmExp.FindSubmatch(shape)
	if m == nil {
		return Rect{}, false
	}
	var v [4]int64
	for i := range v {
		v[i], _ = strconv.ParseInt(string(m[i+1]), 10, 64)
	}
	return Rect{v[0], v[1], v[2], v[3]}, true
}

// PlaceholderRect returns the area of a placeholder of a slide, layout or
// master part: of the shape itself, else inherited from the layout and
// the master.
func (p *Package) PlaceholderRect(part, kind string) (Rect, bool) {
	chain := []string{"slideLayout", "slideMaster"}
	for {
		data, err := p.Get(part)
		if err != nil {
			return Rect{}, false
		}
		_, _, children, err := ShapeTree(data)
		if err != nil {
			return Rect{}, false
		}
		for _, c := range children {
			if s := data[c.Start:c.End]; c.Name == "sp" && Placeholder(s) == kind {
				if r, ok := Xfrm(s); ok {
					return r, true
				}
			}
		}
		if len(chain) == 0 {
			break
		}
		next, ok := p.Related(part, chain[0])
		if !ok {
			break
		}
		part, chain = next, chain[1:]
	}
	return Rect{}, false
}

////////////////////////////////////////////////////////////////////////////////
// replacing slides
