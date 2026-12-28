// Package formula parses and typesets mathematical formulas given in a
// LaTeX like notation. Known commands are written without a backslash
// (frac{a}{b}, sqrt{x}, alpha, sum_{i=1}^n), a backslash is possible
// (\frac). Other words are variables (one per letter: ab is a times b),
// texts are quoted ("speed").
package formula

import (
	"fmt"
	"strings"
	"unicode"
)

// Class is the spacing class of an atom.
type Class int

const (
	Ord   Class = iota // ordinary: variables, numbers, symbols
	Op                 // big operators and function names
	Bin                // binary operators: + - ×
	Rel                // relations: = < ≤ →
	Open               // opening brackets
	Close              // closing brackets
	Punct              // punctuation: , ;
	Inner              // fractions and the like
)

// Variant is the font variant of an atom.
type Variant int

const (
	Italic  Variant = iota // variables
	Upright                // numbers, operators, function names, texts
	Bold
	BoldItalic
)

// Node is a node of a formula.
type Node interface{ node() }

// Atom is a symbol, a variable, a number, a function name or a text.
type Atom struct {
	Text    string
	Class   Class
	Variant Variant
	// Limits places scripts of big operators and lim above and below.
	Limits bool
	// Big is set for big operators (sum, integrals): drawn larger.
	Big bool
	// Text is set for quoted texts (spaces kept).
	IsText bool
}

// Row is a sequence of nodes.
type Row struct{ Items []Node }

// Frac is a fraction (Line false: a binomial coefficient without bar).
type Frac struct {
	Num, Den Node
	NoBar    bool
}

// Scripts is a base with super- and subscript (nil if missing).
type Scripts struct{ Base, Sup, Sub Node }

// Sqrt is a root (Index nil: square root).
type Sqrt struct{ Body, Index Node }

// Delim is a body between stretched delimiters ("" or "." for none).
type Delim struct {
	Left, Right string
	Body        Node
}

// Matrix is a matrix (Cells by rows), Align "c" or "l" (cases).
type Matrix struct {
	Cells [][]Node
	Align string
}

// Accent is a body with an accent above (hat, bar, vec, dot, ddot,
// tilde, overline) or a line below (underline).
type Accent struct {
	Kind string
	Body Node
}

// Space is horizontal space in em.
type Space struct{ Em float64 }

func (*Atom) node()    {}
func (*Row) node()     {}
func (*Frac) node()    {}
func (*Scripts) node() {}
func (*Sqrt) node()    {}
func (*Delim) node()   {}
func (*Matrix) node()  {}
func (*Accent) node()  {}
func (*Space) node()   {}

type symbol struct {
	text  string
	class Class
}

// symbols are the commands for symbols.
var symbols = map[string]symbol{
	// greek
	"alpha": {"α", Ord}, "beta": {"β", Ord}, "gamma": {"γ", Ord}, "delta": {"δ", Ord}, "epsilon": {"ϵ", Ord},
	"varepsilon": {"ε", Ord}, "zeta": {"ζ", Ord}, "eta": {"η", Ord}, "theta": {"θ", Ord}, "vartheta": {"ϑ", Ord},
	"iota": {"ι", Ord}, "kappa": {"κ", Ord}, "lambda": {"λ", Ord}, "mu": {"μ", Ord}, "nu": {"ν", Ord},
	"xi": {"ξ", Ord}, "omicron": {"ο", Ord}, "pi": {"π", Ord}, "varpi": {"ϖ", Ord}, "rho": {"ρ", Ord},
	"varrho": {"ϱ", Ord}, "sigma": {"σ", Ord}, "varsigma": {"ς", Ord}, "tau": {"τ", Ord}, "upsilon": {"υ", Ord},
	"phi": {"ϕ", Ord}, "varphi": {"φ", Ord}, "chi": {"χ", Ord}, "psi": {"ψ", Ord}, "omega": {"ω", Ord},
	"Gamma": {"Γ", Ord}, "Delta": {"Δ", Ord}, "Theta": {"Θ", Ord}, "Lambda": {"Λ", Ord}, "Xi": {"Ξ", Ord},
	"Pi": {"Π", Ord}, "Sigma": {"Σ", Ord}, "Upsilon": {"Υ", Ord}, "Phi": {"Φ", Ord}, "Psi": {"Ψ", Ord},
	"Omega": {"Ω", Ord},
	// binary operators
	"pm": {"±", Bin}, "mp": {"∓", Bin}, "times": {"×", Bin}, "div": {"÷", Bin}, "cdot": {"·", Bin},
	"ast": {"∗", Bin}, "star": {"⋆", Bin}, "circ": {"∘", Bin}, "bullet": {"•", Bin}, "oplus": {"⊕", Bin},
	"otimes": {"⊗", Bin}, "cup": {"∪", Bin}, "cap": {"∩", Bin}, "setminus": {"∖", Bin}, "wedge": {"∧", Bin},
	"vee": {"∨", Bin}, "land": {"∧", Bin}, "lor": {"∨", Bin},
	// relations
	"le": {"≤", Rel}, "leq": {"≤", Rel}, "ge": {"≥", Rel}, "geq": {"≥", Rel}, "ne": {"≠", Rel}, "neq": {"≠", Rel},
	"approx": {"≈", Rel}, "sim": {"∼", Rel}, "simeq": {"≃", Rel}, "equiv": {"≡", Rel}, "cong": {"≅", Rel},
	"propto": {"∝", Rel}, "ll": {"≪", Rel}, "gg": {"≫", Rel}, "in": {"∈", Rel}, "notin": {"∉", Rel},
	"ni": {"∋", Rel}, "subset": {"⊂", Rel}, "subseteq": {"⊆", Rel}, "supset": {"⊃", Rel}, "supseteq": {"⊇", Rel},
	"to": {"→", Rel}, "rightarrow": {"→", Rel}, "leftarrow": {"←", Rel}, "leftrightarrow": {"↔", Rel},
	"Rightarrow": {"⇒", Rel}, "Leftarrow": {"⇐", Rel}, "Leftrightarrow": {"⇔", Rel}, "implies": {"⟹", Rel},
	"iff": {"⟺", Rel}, "mapsto": {"↦", Rel}, "perp": {"⊥", Rel}, "parallel": {"∥", Rel}, "mid": {"∣", Rel},
	// ordinary symbols
	"infty": {"∞", Ord}, "partial": {"∂", Ord}, "nabla": {"∇", Ord}, "hbar": {"ℏ", Ord}, "ell": {"ℓ", Ord},
	"forall": {"∀", Ord}, "exists": {"∃", Ord}, "nexists": {"∄", Ord}, "neg": {"¬", Ord}, "emptyset": {"∅", Ord},
	"aleph": {"ℵ", Ord}, "angle": {"∠", Ord}, "degree": {"°", Ord}, "prime": {"′", Ord},
	"dots": {"…", Inner}, "ldots": {"…", Inner}, "cdots": {"⋯", Inner}, "vdots": {"⋮", Ord}, "ddots": {"⋱", Ord},
	"langle": {"⟨", Open}, "rangle": {"⟩", Close}, "lfloor": {"⌊", Open}, "rfloor": {"⌋", Close},
	"lceil": {"⌈", Open}, "rceil": {"⌉", Close}, "lbrace": {"{", Open}, "rbrace": {"}", Close},
}

// bigOps are the big operators: their symbol and whether their scripts
// are limits above and below.
var bigOps = map[string]struct {
	text   string
	limits bool
}{
	"sum": {"∑", true}, "prod": {"∏", true}, "coprod": {"∐", true}, "bigcup": {"⋃", true}, "bigcap": {"⋂", true},
	"bigoplus": {"⨁", true}, "bigotimes": {"⨂", true},
	"int": {"∫", false}, "iint": {"∬", false}, "iiint": {"∭", false}, "oint": {"∮", false},
}

// functions are the names of functions, written upright (true: with
// limits like lim).
var functions = map[string]bool{
	"sin": false, "cos": false, "tan": false, "cot": false, "sec": false, "csc": false, "arcsin": false,
	"arccos": false, "arctan": false, "sinh": false, "cosh": false, "tanh": false, "coth": false, "log": false,
	"ln": false, "lg": false, "exp": false, "det": true, "dim": false, "ker": false, "gcd": true, "arg": false,
	"deg": false, "mod": false, "Re": false, "Im": false, "lim": true, "limsup": true, "liminf": true,
	"max": true, "min": true, "sup": true, "inf": true, "Pr": true,
}

// spaces are the space commands (em).
var spaces = map[string]float64{"quad": 1, "qquad": 2, "thinspace": 1.0 / 6, "medspace": 2.0 / 9, "thickspace": 5.0 / 18, "space": 0.25}

// accents are the accent commands.
var accents = map[string]bool{"hat": true, "widehat": true, "bar": true, "overline": true, "vec": true, "dot": true,
	"ddot": true, "tilde": true, "widetilde": true, "underline": true}

// fonts are the font commands: their variant or a map of the letters.
var fonts = map[string]Variant{"mathrm": Upright, "mathbf": Bold, "mathit": Italic, "boldsymbol": BoldItalic, "text": Upright, "operatorname": Upright}

// environments are the matrix commands: delimiters and alignment.
var environments = map[string][3]string{
	"matrix": {"", "", "c"}, "pmatrix": {"(", ")", "c"}, "bmatrix": {"[", "]", "c"}, "Bmatrix": {"{", "}", "c"},
	"vmatrix": {"|", "|", "c"}, "Vmatrix": {"‖", "‖", "c"}, "cases": {"{", "", "l"},
}

// operators are the operator characters and their shortcuts.
var operators = []struct {
	src   string
	text  string
	class Class
}{
	{"<=>", "⇔", Rel}, {"<->", "↔", Rel}, {"<=", "≤", Rel}, {">=", "≥", Rel}, {"!=", "≠", Rel}, {"->", "→", Rel},
	{"<-", "←", Rel}, {"=>", "⇒", Rel}, {"...", "…", Inner}, {"+", "+", Bin}, {"-", "−", Bin}, {"*", "·", Bin},
	{"/", "/", Ord}, {"=", "=", Rel}, {"<", "<", Rel}, {">", ">", Rel}, {":", ":", Rel}, {",", ",", Punct},
	{";", ";", Punct}, {"(", "(", Open}, {")", ")", Close}, {"[", "[", Open}, {"]", "]", Close}, {"|", "|", Ord},
	{"!", "!", Close}, {".", ".", Ord}, {"?", "?", Close}, {"~", "\u00a0", Ord},
}

// IsCommand reports whether a word is a known command.
func IsCommand(w string) bool {
	_, s := symbols[w]
	_, b := bigOps[w]
	_, f := functions[w]
	_, sp := spaces[w]
	_, ft := fonts[w]
	_, e := environments[w]
	return s || b || f || sp || ft || e || accents[w] || w == "frac" || w == "dfrac" || w == "binom" ||
		w == "sqrt" || w == "left" || w == "right" || w == "mathbb" || w == "mathcal"
}

type parser struct {
	src []rune
	pos int
	// matrix: & and ; separate the cells
	matrix int
}

// Parse parses a formula.
func Parse(s string) (Node, error) {
	p := &parser{src: []rune(s)}
	n, err := p.row("")
	if err != nil {
		return nil, err
	}
	if p.pos < len(p.src) {
		return nil, p.errorf("unexpected %q", string(p.src[p.pos]))
	}
	return n, nil
}

func (p *parser) errorf(f string, args ...any) error {
	return fmt.Errorf("formula: position %d: %s", p.pos+1, fmt.Sprintf(f, args...))
}

func (p *parser) skip() {
	for p.pos < len(p.src) && unicode.IsSpace(p.src[p.pos]) {
		p.pos++
	}
}

func (p *parser) at(s string) bool {
	r := []rune(s)
	if p.pos+len(r) > len(p.src) {
		return false
	}
	return string(p.src[p.pos:p.pos+len(r)]) == s
}

// row parses nodes up to the end (a closing brace, right, & or ;).
func (p *parser) row(end string) (*Row, error) {
	r := &Row{}
	for {
		p.skip()
		if p.pos >= len(p.src) {
			if end == "}" {
				return nil, p.errorf("missing }")
			}
			return r, nil
		}
		if p.at("}") || (p.matrix > 0 && (p.at("&") || p.at(";"))) || p.atWord("right") {
			return r, nil
		}
		n, err := p.scripted()
		if err != nil {
			return nil, err
		}
		if n != nil {
			r.Items = append(r.Items, n...)
		}
	}
}

// atWord reports whether the word w (also \w) is next.
func (p *parser) atWord(w string) bool {
	i := p.pos
	if i < len(p.src) && p.src[i] == '\\' {
		i++
	}
	j := i
	for j < len(p.src) && unicode.IsLetter(p.src[j]) {
		j++
	}
	return string(p.src[i:j]) == w
}

// scripted parses an atom with scripts.
func (p *parser) scripted() ([]Node, error) {
	base, err := p.atom()
	if err != nil || len(base) == 0 {
		return base, err
	}
	last := base[len(base)-1]
	var sup, sub Node
	for {
		p.skip()
		switch {
		case p.at("^") || p.at("_"):
			c := p.src[p.pos]
			p.pos++
			arg, err := p.argument()
			if err != nil {
				return nil, err
			}
			if c == '^' {
				if sup != nil {
					return nil, p.errorf("double superscript")
				}
				sup = arg
			} else {
				if sub != nil {
					return nil, p.errorf("double subscript")
				}
				sub = arg
			}
			continue
		case p.at("'"):
			// primes
			s := ""
			for p.at("'") {
				s += "′"
				p.pos++
			}
			pr := &Atom{Text: s, Class: Ord, Variant: Upright}
			if sup != nil {
				sup = &Row{Items: []Node{pr, sup}}
			} else {
				sup = pr
			}
			continue
		}
		break
	}
	if sup != nil || sub != nil {
		base[len(base)-1] = &Scripts{Base: last, Sup: sup, Sub: sub}
	}
	return base, nil
}

// argument parses the argument of a command: a group or a single atom.
func (p *parser) argument() (Node, error) {
	p.skip()
	if p.pos >= len(p.src) {
		return nil, p.errorf("argument expected")
	}
	if p.at("{") {
		p.pos++
		m := p.matrix
		p.matrix = 0
		r, err := p.row("}")
		p.matrix = m
		if err != nil {
			return nil, err
		}
		p.pos++
		return single(r), nil
	}
	n, err := p.atom()
	if err != nil {
		return nil, err
	}
	if len(n) == 0 {
		return nil, p.errorf("argument expected")
	}
	if len(n) > 1 {
		// a word of variables: only its first letter
		p.pos -= runeLen(n[1:])
		return n[0], nil
	}
	return n[0], nil
}

func runeLen(ns []Node) int {
	c := 0
	for _, n := range ns {
		if a, ok := n.(*Atom); ok {
			c += len([]rune(a.Text))
		}
	}
	return c
}

func single(r *Row) Node {
	if len(r.Items) == 1 {
		return r.Items[0]
	}
	return r
}

// atom parses the next atom (several for a word of variables).
func (p *parser) atom() ([]Node, error) {
	p.skip()
	c := p.src[p.pos]
	switch {
	case c == '{':
		p.pos++
		m := p.matrix
		p.matrix = 0
		r, err := p.row("}")
		p.matrix = m
		if err != nil {
			return nil, err
		}
		p.pos++
		return []Node{r}, nil
	case c == '"':
		start := p.pos
		p.pos++
		var b strings.Builder
		for p.pos < len(p.src) && p.src[p.pos] != '"' {
			b.WriteRune(p.src[p.pos])
			p.pos++
		}
		if p.pos >= len(p.src) {
			p.pos = start
			return nil, p.errorf("missing \" of the text")
		}
		p.pos++
		return []Node{&Atom{Text: b.String(), Class: Ord, Variant: Upright, IsText: true}}, nil
	case unicode.IsDigit(c):
		start := p.pos
		for p.pos < len(p.src) && (unicode.IsDigit(p.src[p.pos]) || p.src[p.pos] == '.' && p.pos+1 < len(p.src) && unicode.IsDigit(p.src[p.pos+1])) {
			p.pos++
		}
		return []Node{&Atom{Text: string(p.src[start:p.pos]), Class: Ord, Variant: Upright}}, nil
	case c == '\\' || unicode.IsLetter(c):
		forced := c == '\\'
		if forced {
			p.pos++
			if p.pos < len(p.src) && !unicode.IsLetter(p.src[p.pos]) {
				// \{ \} \, and the like
				ch := p.src[p.pos]
				p.pos++
				switch ch {
				case ',':
					return []Node{&Space{Em: 1.0 / 6}}, nil
				case ' ':
					return []Node{&Space{Em: 0.25}}, nil
				case '{':
					return []Node{&Atom{Text: "{", Class: Open, Variant: Upright}}, nil
				case '}':
					return []Node{&Atom{Text: "}", Class: Close, Variant: Upright}}, nil
				}
				return []Node{&Atom{Text: string(ch), Class: Ord, Variant: Upright}}, nil
			}
		}
		start := p.pos
		for p.pos < len(p.src) && unicode.IsLetter(p.src[p.pos]) {
			p.pos++
		}
		w := string(p.src[start:p.pos])
		if IsCommand(w) {
			n, err := p.command(w)
			if err != nil {
				return nil, err
			}
			return []Node{n}, nil
		}
		if forced {
			p.pos = start
			return nil, p.errorf("unknown command %q", w)
		}
		var res []Node
		for _, r := range w {
			res = append(res, &Atom{Text: string(r), Class: Ord, Variant: Italic})
		}
		return res, nil
	}
	for _, o := range operators {
		if p.at(o.src) {
			p.pos += len([]rune(o.src))
			return []Node{&Atom{Text: o.text, Class: o.class, Variant: Upright}}, nil
		}
	}
	if c == '}' || c == '^' || c == '_' || c == '&' {
		return nil, p.errorf("unexpected %q", string(c))
	}
	// any other character: an ordinary symbol
	p.pos++
	return []Node{&Atom{Text: string(c), Class: Ord, Variant: Upright}}, nil
}

// command parses a known command and its arguments.
func (p *parser) command(w string) (Node, error) {
	if s, ok := symbols[w]; ok {
		v := Upright
		if s.class == Ord && unicode.IsLower([]rune(s.text)[0]) && unicode.Is(unicode.Greek, []rune(s.text)[0]) {
			v = Italic
		}
		return &Atom{Text: s.text, Class: s.class, Variant: v}, nil
	}
	if b, ok := bigOps[w]; ok {
		return &Atom{Text: b.text, Class: Op, Variant: Upright, Limits: b.limits, Big: true}, nil
	}
	if lim, ok := functions[w]; ok {
		return &Atom{Text: w, Class: Op, Variant: Upright, Limits: lim}, nil
	}
	if em, ok := spaces[w]; ok {
		return &Space{Em: em}, nil
	}
	if v, ok := fonts[w]; ok {
		if w == "text" || w == "operatorname" {
			// the argument as text
			p.skip()
			if !p.at("{") {
				return nil, p.errorf("%s: {text} expected", w)
			}
			p.pos++
			start, depth := p.pos, 0
			for p.pos < len(p.src) && (p.src[p.pos] != '}' || depth > 0) {
				switch p.src[p.pos] {
				case '{':
					depth++
				case '}':
					depth--
				}
				p.pos++
			}
			if p.pos >= len(p.src) {
				return nil, p.errorf("missing }")
			}
			t := string(p.src[start:p.pos])
			p.pos++
			if w == "operatorname" {
				return &Atom{Text: t, Class: Op, Variant: Upright}, nil
			}
			return &Atom{Text: t, Class: Ord, Variant: Upright, IsText: true}, nil
		}
		arg, err := p.argument()
		if err != nil {
			return nil, err
		}
		setVariant(arg, v)
		return arg, nil
	}
	if w == "mathbb" || w == "mathcal" {
		arg, err := p.argument()
		if err != nil {
			return nil, err
		}
		mapLetters(arg, w)
		return arg, nil
	}
	if accents[w] {
		arg, err := p.argument()
		if err != nil {
			return nil, err
		}
		return &Accent{Kind: w, Body: arg}, nil
	}
	switch w {
	case "frac", "dfrac", "binom":
		num, err := p.argument()
		if err != nil {
			return nil, err
		}
		den, err := p.argument()
		if err != nil {
			return nil, err
		}
		if w == "binom" {
			return &Delim{Left: "(", Right: ")", Body: &Frac{Num: num, Den: den, NoBar: true}}, nil
		}
		return &Frac{Num: num, Den: den}, nil
	case "sqrt":
		p.skip()
		var idx Node
		if p.at("[") {
			p.pos++
			start := p.pos
			depth := 0
			for p.pos < len(p.src) && (p.src[p.pos] != ']' || depth > 0) {
				switch p.src[p.pos] {
				case '[':
					depth++
				case ']':
					depth--
				}
				p.pos++
			}
			if p.pos >= len(p.src) {
				return nil, p.errorf("missing ] of the root index")
			}
			n, err := Parse(string(p.src[start:p.pos]))
			if err != nil {
				return nil, err
			}
			p.pos++
			idx = n
		}
		body, err := p.argument()
		if err != nil {
			return nil, err
		}
		return &Sqrt{Body: body, Index: idx}, nil
	case "left":
		l, err := p.delimiter()
		if err != nil {
			return nil, err
		}
		body, err := p.row("")
		if err != nil {
			return nil, err
		}
		if !p.atWord("right") {
			return nil, p.errorf("left without right")
		}
		if p.src[p.pos] == '\\' {
			p.pos++
		}
		p.pos += len("right")
		r, err := p.delimiter()
		if err != nil {
			return nil, err
		}
		return &Delim{Left: l, Right: r, Body: single(body)}, nil
	case "right":
		return nil, p.errorf("right without left")
	}
	if env, ok := environments[w]; ok {
		p.skip()
		if !p.at("{") {
			return nil, p.errorf("%s: {cells} expected (& separates columns, ; rows)", w)
		}
		p.pos++
		p.matrix++
		var cells [][]Node
		row := []Node{}
		for {
			r, err := p.row("}")
			if err != nil {
				p.matrix--
				return nil, err
			}
			row = append(row, single(r))
			switch {
			case p.at("&"):
				p.pos++
				continue
			case p.at(";"):
				p.pos++
				cells = append(cells, row)
				row = []Node{}
				continue
			}
			break
		}
		p.matrix--
		p.pos++ // }
		if len(row) > 1 || len(row) == 1 && !empty(row[0]) {
			cells = append(cells, row)
		}
		m := &Matrix{Cells: cells, Align: env[2]}
		if env[0] == "" && env[1] == "" {
			return m, nil
		}
		return &Delim{Left: env[0], Right: env[1], Body: m}, nil
	}
	return nil, p.errorf("unknown command %q", w)
}

func empty(n Node) bool {
	r, ok := n.(*Row)
	return ok && len(r.Items) == 0
}

// delimiter parses the delimiter after left or right.
func (p *parser) delimiter() (string, error) {
	p.skip()
	if p.pos >= len(p.src) {
		return "", p.errorf("delimiter expected")
	}
	if p.at("\\{") || p.at("\\}") {
		p.pos += 2
		return string(p.src[p.pos-1]), nil
	}
	for _, w := range []string{"langle", "rangle", "lfloor", "rfloor", "lceil", "rceil", "lbrace", "rbrace", "Vert", "vert"} {
		if p.atWord(w) {
			if p.src[p.pos] == '\\' {
				p.pos++
			}
			p.pos += len(w)
			switch w {
			case "Vert":
				return "‖", nil
			case "vert":
				return "|", nil
			}
			return symbols[w].text, nil
		}
	}
	c := p.src[p.pos]
	switch c {
	case '(', ')', '[', ']', '{', '}', '|', '.', '<', '>':
		p.pos++
		switch c {
		case '.':
			return "", nil
		case '<':
			return "⟨", nil
		case '>':
			return "⟩", nil
		}
		return string(c), nil
	}
	return "", p.errorf("invalid delimiter %q", string(c))
}

// setVariant sets the variant of the letters of a node.
func setVariant(n Node, v Variant) {
	walk(n, func(a *Atom) {
		if a.Class == Ord && !a.IsText {
			a.Variant = v
		}
	})
}

// double-struck and calligraphic letters
var letterMaps = map[string]map[rune]string{
	"mathbb":  {'C': "ℂ", 'H': "ℍ", 'N': "ℕ", 'P': "ℙ", 'Q': "ℚ", 'R': "ℝ", 'Z': "ℤ"},
	"mathcal": {'B': "ℬ", 'E': "ℰ", 'F': "ℱ", 'H': "ℋ", 'I': "ℐ", 'L': "ℒ", 'M': "ℳ", 'R': "ℛ"},
}

func mapLetters(n Node, cmd string) {
	walk(n, func(a *Atom) {
		var b strings.Builder
		for _, r := range a.Text {
			if s, ok := letterMaps[cmd][r]; ok {
				b.WriteString(s)
				continue
			}
			base := map[string]rune{"mathbb": 0x1D538, "mathcal": 0x1D49C}[cmd]
			if r >= 'A' && r <= 'Z' {
				b.WriteRune(base + r - 'A')
				continue
			}
			b.WriteRune(r)
		}
		a.Text, a.Variant = b.String(), Upright
	})
}

func walk(n Node, f func(*Atom)) {
	switch v := n.(type) {
	case *Atom:
		f(v)
	case *Row:
		for _, c := range v.Items {
			walk(c, f)
		}
	case *Frac:
		walk(v.Num, f)
		walk(v.Den, f)
	case *Scripts:
		walk(v.Base, f)
		if v.Sup != nil {
			walk(v.Sup, f)
		}
		if v.Sub != nil {
			walk(v.Sub, f)
		}
	case *Sqrt:
		walk(v.Body, f)
	case *Delim:
		walk(v.Body, f)
	case *Accent:
		walk(v.Body, f)
	case *Matrix:
		for _, r := range v.Cells {
			for _, c := range r {
				walk(c, f)
			}
		}
	}
}
