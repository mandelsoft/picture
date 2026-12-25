// Package ooxml reads and writes Office Open XML packages (the zip files of
// PowerPoint presentations): parts, relationships, content types, and
// the slides with their shape trees.
package ooxml

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// opc is an Open Packaging Conventions package (the zip file of a
// presentation): parts are read on demand, unchanged parts are copied
// as they are.
type Package struct {
	files   []*zip.File
	byName  map[string]*zip.File
	changed map[string][]byte
}

func Open(data []byte) (*Package, error) {
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("no PowerPoint presentation: %w", err)
	}
	p := &Package{byName: map[string]*zip.File{}, changed: map[string][]byte{}}
	for _, f := range r.File {
		p.files = append(p.files, f)
		p.byName[f.Name] = f
	}
	return p, nil
}

func (p *Package) Has(name string) bool {
	_, ok := p.changed[name]
	return ok || p.byName[name] != nil
}

func (p *Package) Get(name string) ([]byte, error) {
	if d, ok := p.changed[name]; ok {
		return d, nil
	}
	f := p.byName[name]
	if f == nil {
		return nil, fmt.Errorf("part %s not found", name)
	}
	r, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return io.ReadAll(r)
}

func (p *Package) Set(name string, data []byte) { p.changed[name] = data }

// bytes returns the package: the parts in their original order, new ones
// at the end.
func (p *Package) Bytes() ([]byte, error) {
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	for _, f := range p.files {
		if d, ok := p.changed[f.Name]; ok {
			if err := writePart(w, f.Name, d); err != nil {
				return nil, err
			}
			continue
		}
		if err := w.Copy(f); err != nil {
			return nil, err
		}
	}
	var added []string
	for n := range p.changed {
		if p.byName[n] == nil {
			added = append(added, n)
		}
	}
	sort.Strings(added)
	for _, n := range added {
		if err := writePart(w, n, p.changed[n]); err != nil {
			return nil, err
		}
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func writePart(w *zip.Writer, name string, data []byte) error {
	f, err := w.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate, Modified: time.Now()})
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	return err
}

// SortStrings sorts strings.
func SortStrings(s []string) { sort.Strings(s) }

////////////////////////////////////////////////////////////////////////////////
// Relationships

type Relationship struct {
	ID         string `xml:"Id,attr"`
	Type       string `xml:"Type,attr"`
	Target     string `xml:"Target,attr"`
	TargetMode string `xml:"TargetMode,attr,omitempty"`
}

type Relationships struct {
	XMLName xml.Name       `xml:"http://schemas.openxmlformats.org/package/2006/relationships Relationships"`
	Rels    []Relationship `xml:"Relationship"`
}

// relsName returns the name of the Relationships part of a part.
func RelsName(part string) string {
	if part == "" {
		return "_rels/.rels"
	}
	return path.Join(path.Dir(part), "_rels", path.Base(part)+".rels")
}

func (p *Package) Rels(part string) (*Relationships, error) {
	name := RelsName(part)
	if !p.Has(name) {
		return &Relationships{}, nil
	}
	data, err := p.Get(name)
	if err != nil {
		return nil, err
	}
	var r Relationships
	if err := xml.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return &r, nil
}

func (p *Package) SetRels(part string, r *Relationships) error {
	data, err := xml.Marshal(r)
	if err != nil {
		return err
	}
	p.Set(RelsName(part), append([]byte(XMLHeader), data...))
	return nil
}

// target returns the part a Relationship of a part refers to.
func Target(part string, r Relationship) string {
	if strings.HasPrefix(r.Target, "/") {
		return r.Target[1:]
	}
	return path.Join(path.Dir(part), r.Target)
}

// related returns the first part related to a part by a Relationship type
// (the last segment of the type URI).
func (p *Package) Related(part, typ string) (string, bool) {
	r, err := p.Rels(part)
	if err != nil {
		return "", false
	}
	for _, e := range r.Rels {
		if e.TargetMode != "External" && path.Base(e.Type) == typ {
			return Target(part, e), true
		}
	}
	return "", false
}

// NewID returns an unused relationship id.
func (r *Relationships) NewID() string {
	max := 0
	for _, e := range r.Rels {
		if n, err := strconv.Atoi(strings.TrimPrefix(e.ID, "rId")); err == nil && n > max {
			max = n
		}
	}
	id := fmt.Sprintf("rId%d", max+1)
	return id
}

func (r *Relationships) Add(typ, target string) string {
	id := r.NewID()
	r.Rels = append(r.Rels, Relationship{ID: id, Type: RelTypes + typ, Target: target})
	return id
}

////////////////////////////////////////////////////////////////////////////////
// content types

var typesExp = regexp.MustCompile(`<Types\b[^>]*>`)

// ensureDefault makes sure the content types define a default for an
// extension.
func (p *Package) EnsureDefault(ext, contentType string) error {
	data, err := p.Get("[Content_Types].xml")
	if err != nil {
		return err
	}
	if regexp.MustCompile(`(?i)<Default\s[^>]*Extension="` + ext + `"`).Match(data) {
		return nil
	}
	loc := typesExp.FindIndex(data)
	if loc == nil {
		return fmt.Errorf("[Content_Types].xml: no Types element")
	}
	def := fmt.Sprintf(`<Default Extension="%s" ContentType="%s"/>`, ext, contentType)
	p.Set("[Content_Types].xml", append(append(append([]byte{}, data[:loc[1]]...), def...), data[loc[1]:]...))
	return nil
}

// unusedName returns a part name that is not used: pattern with %d.
func (p *Package) UnusedName(pattern string) string {
	for i := 1; ; i++ {
		if n := fmt.Sprintf(pattern, i); !p.Has(n) {
			return n
		}
	}
}
