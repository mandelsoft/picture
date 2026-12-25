package pptx

import (
	"bytes"
	"encoding/xml"
	"io"
	"strconv"
)

const relNS = "http://schemas.openxmlformats.org/officeDocument/2006/relationships"

// elem is an element of an XML document, by local names (attributes of
// the relationships namespace are prefixed with r:).
type elem struct {
	name  string
	attrs map[string]string
	kids  []*elem
	text  string
}

func parseXML(data []byte) (*elem, error) {
	d := xml.NewDecoder(bytes.NewReader(data))
	root := &elem{}
	stack := []*elem{root}
	for {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		top := stack[len(stack)-1]
		switch t := tok.(type) {
		case xml.StartElement:
			e := &elem{name: t.Name.Local, attrs: map[string]string{}}
			for _, a := range t.Attr {
				k := a.Name.Local
				if a.Name.Space == relNS {
					k = "r:" + k
				}
				e.attrs[k] = a.Value
			}
			top.kids = append(top.kids, e)
			stack = append(stack, e)
		case xml.EndElement:
			stack = stack[:len(stack)-1]
		case xml.CharData:
			top.text += string(t)
		}
	}
	if len(root.kids) == 0 {
		return root, nil
	}
	return root.kids[0], nil
}

// child returns the first child with a name.
func (e *elem) child(name string) *elem {
	if e == nil {
		return nil
	}
	for _, k := range e.kids {
		if k.name == name {
			return k
		}
	}
	return nil
}

// path returns the descendant along a path of names.
func (e *elem) path(names ...string) *elem {
	for _, n := range names {
		e = e.child(n)
	}
	return e
}

func (e *elem) children(name string) []*elem {
	if e == nil {
		return nil
	}
	var res []*elem
	for _, k := range e.kids {
		if k.name == name {
			res = append(res, k)
		}
	}
	return res
}

func (e *elem) attr(name string) string {
	if e == nil {
		return ""
	}
	return e.attrs[name]
}

func (e *elem) has(name string) bool {
	if e == nil {
		return false
	}
	_, ok := e.attrs[name]
	return ok
}

// num returns a numeric attribute, def if missing.
func (e *elem) num(name string, def float64) float64 {
	if e == nil {
		return def
	}
	v, ok := e.attrs[name]
	if !ok {
		return def
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return def
	}
	return f
}

func (e *elem) flag(name string) bool {
	v := e.attr(name)
	return v == "1" || v == "true"
}
