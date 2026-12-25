package pptx

import (
	"archive/zip"
	"bytes"
	"fmt"
	"strings"

	"github.com/mandelsoft/picture/internal/ooxml"
)

// the parts of a minimal presentation (16:9) with one master, one blank
// layout and empty slides

const (
	nsDecl = `xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" ` +
		`xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships" ` +
		`xmlns:p="http://schemas.openxmlformats.org/presentationml/2006/main"`

	relsNS     = "http://schemas.openxmlformats.org/package/2006/relationships"
	ctPrefix   = "application/vnd.openxmlformats-officedocument.presentationml."
	emptyGroup = `<p:nvGrpSpPr><p:cNvPr id="1" name=""/><p:cNvGrpSpPr/><p:nvPr/></p:nvGrpSpPr>` +
		`<p:grpSpPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="0" cy="0"/><a:chOff x="0" y="0"/><a:chExt cx="0" cy="0"/></a:xfrm></p:grpSpPr>`
)

const theme = `<a:theme xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" name="picture">` +
	`<a:themeElements>` +
	`<a:clrScheme name="picture">` +
	`<a:dk1><a:sysClr val="windowText" lastClr="000000"/></a:dk1><a:lt1><a:sysClr val="window" lastClr="FFFFFF"/></a:lt1>` +
	`<a:dk2><a:srgbClr val="44546A"/></a:dk2><a:lt2><a:srgbClr val="E7E6E6"/></a:lt2>` +
	`<a:accent1><a:srgbClr val="4472C4"/></a:accent1><a:accent2><a:srgbClr val="ED7D31"/></a:accent2>` +
	`<a:accent3><a:srgbClr val="A5A5A5"/></a:accent3><a:accent4><a:srgbClr val="FFC000"/></a:accent4>` +
	`<a:accent5><a:srgbClr val="5B9BD5"/></a:accent5><a:accent6><a:srgbClr val="70AD47"/></a:accent6>` +
	`<a:hlink><a:srgbClr val="0563C1"/></a:hlink><a:folHlink><a:srgbClr val="954F72"/></a:folHlink>` +
	`</a:clrScheme>` +
	`<a:fontScheme name="picture">` +
	`<a:majorFont><a:latin typeface="Calibri Light"/><a:ea typeface=""/><a:cs typeface=""/></a:majorFont>` +
	`<a:minorFont><a:latin typeface="Calibri"/><a:ea typeface=""/><a:cs typeface=""/></a:minorFont>` +
	`</a:fontScheme>` +
	`<a:fmtScheme name="picture">` +
	`<a:fillStyleLst><a:solidFill><a:schemeClr val="phClr"/></a:solidFill><a:solidFill><a:schemeClr val="phClr"/></a:solidFill><a:solidFill><a:schemeClr val="phClr"/></a:solidFill></a:fillStyleLst>` +
	`<a:lnStyleLst><a:ln w="6350"><a:solidFill><a:schemeClr val="phClr"/></a:solidFill></a:ln><a:ln w="12700"><a:solidFill><a:schemeClr val="phClr"/></a:solidFill></a:ln><a:ln w="19050"><a:solidFill><a:schemeClr val="phClr"/></a:solidFill></a:ln></a:lnStyleLst>` +
	`<a:effectStyleLst><a:effectStyle><a:effectLst/></a:effectStyle><a:effectStyle><a:effectLst/></a:effectStyle><a:effectStyle><a:effectLst/></a:effectStyle></a:effectStyleLst>` +
	`<a:bgFillStyleLst><a:solidFill><a:schemeClr val="phClr"/></a:solidFill><a:solidFill><a:schemeClr val="phClr"/></a:solidFill><a:solidFill><a:schemeClr val="phClr"/></a:solidFill></a:bgFillStyleLst>` +
	`</a:fmtScheme>` +
	`</a:themeElements>` +
	`</a:theme>`

const master = `<p:sldMaster ` + nsDecl + `>` +
	`<p:cSld><p:bg><p:bgRef idx="1001"><a:schemeClr val="bg1"/></p:bgRef></p:bg><p:spTree>` + emptyGroup + `</p:spTree></p:cSld>` +
	`<p:clrMap bg1="lt1" tx1="dk1" bg2="lt2" tx2="dk2" accent1="accent1" accent2="accent2" accent3="accent3" accent4="accent4" accent5="accent5" accent6="accent6" hlink="hlink" folHlink="folHlink"/>` +
	`<p:sldLayoutIdLst><p:sldLayoutId id="2147483649" r:id="rId1"/></p:sldLayoutIdLst>` +
	`<p:txStyles><p:titleStyle/><p:bodyStyle/><p:otherStyle/></p:txStyles>` +
	`</p:sldMaster>`

const layout = `<p:sldLayout ` + nsDecl + ` type="blank" preserve="1">` +
	`<p:cSld name="Blank"><p:spTree>` + emptyGroup + `</p:spTree></p:cSld>` +
	`<p:clrMapOvr><a:masterClrMapping/></p:clrMapOvr>` +
	`</p:sldLayout>`

// emptySlide is a slide without shapes; shapes are inserted into its
// shape tree.
func emptySlide(shapes string) string {
	return `<p:sld ` + nsDecl + `><p:cSld><p:spTree>` + emptyGroup + shapes + `</p:spTree></p:cSld>` +
		`<p:clrMapOvr><a:masterClrMapping/></p:clrMapOvr></p:sld>`
}

func rels(entries ...string) string {
	var b strings.Builder
	b.WriteString(`<Relationships xmlns="` + relsNS + `">`)
	for i := 0; i+1 < len(entries); i += 2 {
		fmt.Fprintf(&b, `<Relationship Id="rId%d" Type="%s%s" Target="%s"/>`, i/2+1, ooxml.RelTypes, entries[i], entries[i+1])
	}
	b.WriteString(`</Relationships>`)
	return b.String()
}

// newPresentation returns a presentation with the given slides (the
// contents of their shape trees).
func newPresentation(width, height int64, slides ...string) []byte {
	var types, ids strings.Builder
	presRels := []string{"slideMaster", "slideMasters/slideMaster1.xml", "theme", "theme/theme1.xml"}
	files := map[string]string{}
	for i, s := range slides {
		n := i + 1
		name := fmt.Sprintf("slides/slide%d.xml", n)
		presRels = append(presRels, "slide", name)
		fmt.Fprintf(&ids, `<p:sldId id="%d" r:id="rId%d"/>`, 256+i, len(presRels)/2)
		fmt.Fprintf(&types, `<Override PartName="/ppt/%s" ContentType="%sslide+xml"/>`, name, ctPrefix)
		files["ppt/"+name] = ooxml.XMLHeader + emptySlide(s)
		files[fmt.Sprintf("ppt/slides/_rels/slide%d.xml.rels", n)] = ooxml.XMLHeader + rels("slideLayout", "../slideLayouts/slideLayout1.xml")
	}
	files["[Content_Types].xml"] = ooxml.XMLHeader + `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
		`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
		`<Default Extension="xml" ContentType="application/xml"/>` +
		`<Override PartName="/ppt/presentation.xml" ContentType="` + ctPrefix + `presentation.main+xml"/>` +
		`<Override PartName="/ppt/slideMasters/slideMaster1.xml" ContentType="` + ctPrefix + `slideMaster+xml"/>` +
		`<Override PartName="/ppt/slideLayouts/slideLayout1.xml" ContentType="` + ctPrefix + `slideLayout+xml"/>` +
		`<Override PartName="/ppt/theme/theme1.xml" ContentType="application/vnd.openxmlformats-officedocument.theme+xml"/>` +
		types.String() + `</Types>`
	files["_rels/.rels"] = ooxml.XMLHeader + rels("officeDocument", "ppt/presentation.xml")
	files["ppt/presentation.xml"] = ooxml.XMLHeader + `<p:presentation ` + nsDecl + ` saveSubsetFonts="1">` +
		`<p:sldMasterIdLst><p:sldMasterId id="2147483648" r:id="rId1"/></p:sldMasterIdLst>` +
		`<p:sldIdLst>` + ids.String() + `</p:sldIdLst>` +
		fmt.Sprintf(`<p:sldSz cx="%d" cy="%d"/>`, width, height) +
		`<p:notesSz cx="6858000" cy="9144000"/>` +
		`</p:presentation>`
	files["ppt/_rels/presentation.xml.rels"] = ooxml.XMLHeader + rels(presRels...)
	files["ppt/slideMasters/slideMaster1.xml"] = ooxml.XMLHeader + master
	files["ppt/slideMasters/_rels/slideMaster1.xml.rels"] = ooxml.XMLHeader + rels("slideLayout", "../slideLayouts/slideLayout1.xml", "theme", "../theme/theme1.xml")
	files["ppt/slideLayouts/slideLayout1.xml"] = ooxml.XMLHeader + layout
	files["ppt/slideLayouts/_rels/slideLayout1.xml.rels"] = ooxml.XMLHeader + rels("slideMaster", "../slideMasters/slideMaster1.xml")
	files["ppt/theme/theme1.xml"] = ooxml.XMLHeader + theme

	var b bytes.Buffer
	w := zip.NewWriter(&b)
	// [Content_Types].xml first
	order := []string{"[Content_Types].xml", "_rels/.rels"}
	for n := range files {
		if n != order[0] && n != order[1] {
			order = append(order, n)
		}
	}
	ooxml.SortStrings(order[2:])
	for _, n := range order {
		f, _ := w.Create(n)
		f.Write([]byte(files[n]))
	}
	w.Close()
	return b.Bytes()
}
