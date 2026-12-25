package pptx

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"math"
	"path"
	"strconv"

	"github.com/mandelsoft/picture/internal/ooxml"
)

// margin of the picture on the slide: 1/4 inch
const margin = 228600

// content is the content placed on a slide.
type content interface {
	// size returns the size in units.
	size() (float64, float64)
	// shapes returns the shapes in the area of the slide part: id is the
	// first free shape id, rels the ooxml.Relationships of the slide.
	shapes(p *ooxml.Package, part string, rels *ooxml.Relationships, area ooxml.Rect, id int) ([]byte, error)
}

// picture is the picture placed on a slide.
type picture struct {
	svg, png      []byte
	width, height float64 // in units
	descr         string
}

// replaceSlide replaces the content of a slide (1-based) by a picture or
// shapes,
// optionally keeping the title of the slide.
func replaceSlide(p *ooxml.Package, n int, keepTitle bool, c content) error {
	slides, size, err := p.Slides()
	if err != nil {
		return err
	}
	if n < 1 || n > len(slides) {
		return fmt.Errorf("slide %d not found (the presentation has %d slides)", n, len(slides))
	}
	part := slides[n-1]
	src, err := p.Get(part)
	if err != nil {
		return err
	}
	start, end, children, err := ooxml.ShapeTree(src)
	if err != nil {
		return fmt.Errorf("%s: %w", part, err)
	}

	// the shapes kept and the area of the picture
	var kept, ext []byte
	area := ooxml.Rect{margin, margin, size.W - 2*margin, size.H - 2*margin}
	title := false
	for _, c := range children {
		s := src[c.Start:c.End]
		switch {
		case c.Name == "nvGrpSpPr" || c.Name == "grpSpPr":
			kept = append(kept, s...)
		case c.Name == "extLst":
			ext = s
		case keepTitle && c.Name == "sp" && ooxml.Placeholder(s) == "title" && !title:
			kept = append(kept, s...)
			title = true
		}
	}
	if title {
		t, ok := p.PlaceholderRect(part, "title")
		if !ok {
			t = ooxml.Rect{H: size.H / 6}
		}
		if b, ok := p.PlaceholderRect(part, "body"); ok && b.Y >= t.Bottom() {
			area = b
		} else {
			area = ooxml.Rect{margin, t.Bottom() + margin, size.W - 2*margin, size.H - t.Bottom() - 2*margin}
		}
	}
	if !title {
		// a picture of the size of the slide (e.g. read from a slide) covers it
		w, h := c.size()
		if math.Abs(w*ooxml.EMUPerUnit-float64(size.W)) < ooxml.EMUPerUnit && math.Abs(h*ooxml.EMUPerUnit-float64(size.H)) < ooxml.EMUPerUnit {
			area = ooxml.Rect{0, 0, size.W, size.H}
		}
	}
	if area.W <= 0 || area.H <= 0 {
		return fmt.Errorf("slide %d: no space for the picture", n)
	}

	// ooxml.Relationships: the layout, notes and the parts referenced by the
	// kept content
	doc := append(append(append(append([]byte{}, src[:start]...), kept...), ext...), src[end:]...)
	doc = ooxml.TimingExp.ReplaceAll(doc, nil) // animations of removed shapes
	r, err := p.Rels(part)
	if err != nil {
		return err
	}
	refs := map[string]bool{}
	for _, m := range ooxml.RelIDExp.FindAllSubmatch(doc, -1) {
		refs[string(m[1])] = true
	}
	var rels ooxml.Relationships
	for _, e := range r.Rels {
		if t := path.Base(e.Type); refs[e.ID] || t == "slideLayout" || t == "notesSlide" {
			rels.Rels = append(rels.Rels, e)
		}
	}

	id := 1
	for _, m := range ooxml.CNvPrExp.FindAllSubmatch(kept, -1) {
		if v, _ := strconv.Atoi(string(m[1])); v >= id {
			id = v + 1
		}
	}
	w, h := c.size()
	shape, err := c.shapes(p, part, &rels, fit(area, w, h), id)
	if err != nil {
		return err
	}
	if err := p.SetRels(part, &rels); err != nil {
		return err
	}
	out := append(append(append(append(append([]byte{}, src[:start]...), kept...), shape...), ext...), src[end:]...)
	out = ooxml.TimingExp.ReplaceAll(out, nil)
	p.Set(part, out)
	return nil
}

// relTarget returns the relative target of a ooxml.Relationship of part to
// another part.
func relTarget(part, to string) string {
	return "../" + path.Base(path.Dir(to)) + "/" + path.Base(to)
}

// fit returns the area of the picture: as large as possible in the area,
// centered, keeping its aspect ratio.
func fit(area ooxml.Rect, width, height float64) ooxml.Rect {
	w, h := width*ooxml.EMUPerUnit, height*ooxml.EMUPerUnit
	s := min(float64(area.W)/w, float64(area.H)/h)
	cw, ch := int64(w*s), int64(h*s)
	return ooxml.Rect{area.X + (area.W-cw)/2, area.Y + (area.H-ch)/2, cw, ch}
}

func picShape(id int, pic picture, r ooxml.Rect, pngID, svgID string) []byte {
	var descr bytes.Buffer
	xml.EscapeText(&descr, []byte(pic.descr))
	return []byte(fmt.Sprintf(`<p:pic><p:nvPicPr><p:cNvPr id="%d" name="picture" descr="%s"/>`+
		`<p:cNvPicPr><a:picLocks noChangeAspect="1"/></p:cNvPicPr><p:nvPr/></p:nvPicPr>`+
		`<p:blipFill><a:blip r:embed="%s"><a:extLst><a:ext uri="{96DAC541-7B7A-43D3-8B79-37D633B846F1}">`+
		`<asvg:svgBlip xmlns:asvg="http://schemas.microsoft.com/office/drawing/2016/SVG/main" r:embed="%s"/>`+
		`</a:ext></a:extLst></a:blip><a:stretch><a:fillRect/></a:stretch></p:blipFill>`+
		`<p:spPr><a:xfrm><a:off x="%d" y="%d"/><a:ext cx="%d" cy="%d"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom></p:spPr>`+
		`</p:pic>`, id, descr.String(), pngID, svgID, r.X, r.Y, r.W, r.H))
}

func (pic picture) size() (float64, float64) { return pic.width, pic.height }

func (pic picture) shapes(p *ooxml.Package, part string, rels *ooxml.Relationships, area ooxml.Rect, id int) ([]byte, error) {
	svgName := p.UnusedName("ppt/media/picture%d.svg")
	p.Set(svgName, pic.svg)
	pngName := p.UnusedName("ppt/media/picture%d.png")
	p.Set(pngName, pic.png)
	if err := p.EnsureDefault("svg", "image/svg+xml"); err != nil {
		return nil, err
	}
	if err := p.EnsureDefault("png", "image/png"); err != nil {
		return nil, err
	}
	pngID := rels.Add("image", relTarget(part, pngName))
	svgID := rels.Add("image", relTarget(part, svgName))
	return picShape(id, pic, area, pngID, svgID), nil
}
