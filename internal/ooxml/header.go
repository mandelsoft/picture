package ooxml

const (
	// XMLHeader is the XML declaration of parts.
	XMLHeader = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n"
	// RelTypes is the prefix of the relationship types.
	RelTypes = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/"
	relsNS   = "http://schemas.openxmlformats.org/package/2006/relationships"

	// DefaultWidth and DefaultHeight are the default slide size: 16:9,
	// 13.333 x 7.5 inch.
	DefaultWidth  = 12192000
	DefaultHeight = 6858000

	// EMUPerUnit is the size of a unit (a CSS pixel, 1/96 inch) in English
	// Metric Units.
	EMUPerUnit = 9525
)

// Rect is a rectangle in EMU.
type Rect struct{ X, Y, W, H int64 }

// Bottom returns the bottom edge.
func (r Rect) Bottom() int64 { return r.Y + r.H }
