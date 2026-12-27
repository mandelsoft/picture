package pptx

import (
	"bytes"
	"fmt"
	"image"
	"image/png"

	"github.com/mandelsoft/picture/pkg/renderer"
)

// media adds a media part and returns its relationship id.
func (w *shapeWriter) media(data []byte, mime string) string {
	ext := map[string]string{"image/png": "png", "image/jpeg": "jpeg", "image/gif": "gif", "image/svg+xml": "svg"}[mime]
	if ext == "" {
		ext = "png"
	}
	name := w.pkg.UnusedName("ppt/media/image%d." + ext)
	w.pkg.Set(name, data)
	if err := w.pkg.EnsureDefault(ext, mime); err != nil && w.err == nil {
		w.err = err
	}
	return w.rels.Add("image", relTarget(w.part, name))
}

// image writes an image element as picture: an SVG image with a blank
// PNG for viewers without SVG support.
func (w *shapeWriter) image(s *renderer.Shape, sh *renderer.Shadow, opacity float64) {
	img := s.Image
	if w.pkg == nil {
		return
	}
	var blip string
	if img.MIME == "image/svg+xml" {
		var b bytes.Buffer
		png.Encode(&b, image.NewNRGBA(image.Rect(0, 0, 1, 1)))
		pngID := w.media(b.Bytes(), "image/png")
		svgID := w.media(img.Data, img.MIME)
		blip = fmt.Sprintf(`<a:blip r:embed="%s">%s<a:extLst><a:ext uri="{96DAC541-7B7A-43D3-8B79-37D633B846F1}">`+
			`<asvg:svgBlip xmlns:asvg="http://schemas.microsoft.com/office/drawing/2016/SVG/main" r:embed="%s"/>`+
			`</a:ext></a:extLst></a:blip>`, pngID, blipAlpha(opacity), svgID)
	} else {
		blip = fmt.Sprintf(`<a:blip r:embed="%s">%s</a:blip>`, w.media(img.Data, img.MIME), blipAlpha(opacity))
	}
	bx := w.box(s.Frame, s.Frame.Rot, s.Outline, s.Box)
	// placement of the image in the box (1/1000 percent)
	var src, fill string
	ia, ba := img.Width/img.Height, float64(bx.w)/float64(max(bx.h, 1))
	switch img.Fit {
	case "contain":
		if ia > ba {
			d := int((1 - ba/ia) / 2 * 100000)
			fill = fmt.Sprintf(` t="%d" b="%d"`, d, d)
		} else if ia < ba {
			d := int((1 - ia/ba) / 2 * 100000)
			fill = fmt.Sprintf(` l="%d" r="%d"`, d, d)
		}
	case "cover":
		if ia > ba {
			d := int((1 - ba/ia) / 2 * 100000)
			src = fmt.Sprintf(`<a:srcRect l="%d" r="%d"/>`, d, d)
		} else if ia < ba {
			d := int((1 - ia/ba) / 2 * 100000)
			src = fmt.Sprintf(`<a:srcRect t="%d" b="%d"/>`, d, d)
		}
	}
	name := s.Name
	if name == "" {
		name = "image"
	}
	b := &w.b
	fmt.Fprintf(b, `<p:pic><p:nvPicPr><p:cNvPr id="%d" name="%s"/><p:cNvPicPr><a:picLocks noChangeAspect="1"/></p:cNvPicPr><p:nvPr/></p:nvPicPr>`,
		w.nextID(), esc(name))
	fmt.Fprintf(b, `<p:blipFill>%s%s<a:stretch><a:fillRect%s/></a:stretch></p:blipFill><p:spPr>`, blip, src, fill)
	fmt.Fprintf(b, `<a:xfrm%s><a:off x="%d" y="%d"/><a:ext cx="%d" cy="%d"/></a:xfrm>`, rotAttr(s.Frame.Rot), bx.x, bx.y, bx.w, bx.h)
	if s.Geometry == "rect" {
		b.WriteString(`<a:prstGeom prst="rect"><a:avLst/></a:prstGeom>`)
	} else {
		w.custGeom(s.Outline, bx, true)
	}
	if !s.Fill.None {
		b.WriteString(w.paint(s.Fill, opacity))
	}
	b.WriteString(w.stroke(s.Stroke, opacity, "", ""))
	b.WriteString(w.shadow(sh, opacity))
	b.WriteString(`</p:spPr></p:pic>`)
}

func blipAlpha(opacity float64) string {
	if opacity >= 1 {
		return ""
	}
	return fmt.Sprintf(`<a:alphaModFix amt="%d"/>`, int(opacity*100000))
}

// openShape writes a shape with open edges: the outline filled without
// stroke, the stroked edges as path without fill.
func (w *shapeWriter) openShape(s *renderer.Shape, sh *renderer.Shadow, text *renderer.Text, opacity float64) {
	bx := w.box(s.Frame, s.Frame.Rot, s.Outline, s.Box)
	name := s.Name
	if name == "" {
		name = "shape"
	}
	b := &w.b
	fmt.Fprintf(b, `<p:sp><p:nvSpPr><p:cNvPr id="%d" name="%s"/><p:cNvSpPr/><p:nvPr/></p:nvSpPr><p:spPr>`, w.nextID(), esc(name))
	fmt.Fprintf(b, `<a:xfrm%s><a:off x="%d" y="%d"/><a:ext cx="%d" cy="%d"/></a:xfrm>`, rotAttr(s.Frame.Rot), bx.x, bx.y, bx.w, bx.h)
	w.custGeomParts(bx, "", geomPart{s.Outline, ` stroke="0"`}, geomPart{s.StrokePath, ` fill="none"`})
	b.WriteString(w.paint(s.Fill, opacity))
	b.WriteString(w.stroke(s.Stroke, opacity, "", ""))
	b.WriteString(w.shadow(sh, opacity))
	b.WriteString(`</p:spPr>`)
	if text != nil {
		w.textBody(text, bx, s.Frame, s.Frame.Rot, opacity)
	}
	b.WriteString(`</p:sp>`)
}
