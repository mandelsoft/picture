package renderer

// fontCheckScript is embedded into the SVG with the option fontCheck.
// When the SVG is displayed as a document (not as <img>, where scripts are
// not executed), it compares the widths of all text lines with the widths
// computed from the font metrics. Lines that differ are marked, a notice is
// shown and a warning is logged to the console.
const fontCheckScript = `<script type="text/ecmascript"><![CDATA[
(function () {
  var NS = "http://www.w3.org/2000/svg";
  function check() {
    var svg = document.documentElement, bad = [], fams = {};
    var lines = svg.querySelectorAll("tspan[data-w]");
    for (var i = 0; i < lines.length; i++) {
      var t = lines[i], exp = parseFloat(t.getAttribute("data-w"));
      var got = t.getComputedTextLength();
      if (Math.abs(got - exp) <= Math.max(0.5, exp * 0.02)) continue;
      var text = t.parentNode, fam = text.getAttribute("font-family");
      fams[fam] = true;
      bad.push(fam + ": \"" + t.textContent + "\" computed " + exp.toFixed(1) + ", rendered " + got.toFixed(1));
      var b = t.getBBox(), r = document.createElementNS(NS, "rect");
      r.setAttribute("x", b.x); r.setAttribute("y", b.y);
      r.setAttribute("width", b.width); r.setAttribute("height", b.height);
      r.setAttribute("fill", "none"); r.setAttribute("stroke", "red");
      r.setAttribute("stroke-width", "1"); r.setAttribute("stroke-dasharray", "3 2");
      r.setAttribute("class", "pic-fontcheck");
      text.parentNode.insertBefore(r, text.nextSibling);
    }
    if (!bad.length) return;
    console.warn("picture font check: " + bad.length + " text line(s) differ from the computed size, " +
      "the viewer uses other fonts than assumed (use embed or outline):\n  " + bad.join("\n  "));
    var vb = svg.viewBox.baseVal, s = Math.max(8, Math.min(14, vb.width / 50));
    var g = document.createElementNS(NS, "g"), bg = document.createElementNS(NS, "rect"),
        m = document.createElementNS(NS, "text");
    g.setAttribute("class", "pic-fontcheck");
    m.setAttribute("x", vb.x + s / 2); m.setAttribute("y", vb.y + s * 1.2);
    m.setAttribute("font-family", "sans-serif"); m.setAttribute("font-size", s);
    m.setAttribute("fill", "white");
    m.textContent = "Font check: " + bad.length + " text line(s) differ from the computed size (" +
      Object.keys(fams).join("; ") + ")";
    g.appendChild(bg); g.appendChild(m); svg.appendChild(g);
    var b = m.getBBox();
    bg.setAttribute("x", vb.x); bg.setAttribute("y", vb.y);
    bg.setAttribute("width", Math.max(vb.width, b.width + s)); bg.setAttribute("height", s * 1.7);
    bg.setAttribute("fill", "#c00000"); bg.setAttribute("fill-opacity", "0.85");
    g.addEventListener("click", function () { g.remove(); });
  }
  function run() {
    if (document.fonts && document.fonts.ready) document.fonts.ready.then(check); else check();
  }
  if (document.readyState === "complete") run(); else window.addEventListener("load", run);
})();
]]></script>
`

func (l *layout) fontCheck() bool {
	return l.opts.FontCheck || l.doc.FontCheck
}

// checkAttr returns the attribute with the computed width of a text line
// used by the font check.
func (r *renderer) checkAttr(w float64) string {
	if !r.l.fontCheck() {
		return ""
	}
	return ` data-w="` + n(w) + `"`
}

// lineAttrs returns the additional attributes of a text line: the forced
// length for fit, otherwise the computed width for the font check.
func (r *renderer) lineAttrs(b *textBlock, i int) string {
	if b.t != nil && b.t.Fit != nil && *b.t.Fit {
		if b.widths[i] == 0 {
			return ""
		}
		return ` textLength="` + n(b.widths[i]) + `" lengthAdjust="spacingAndGlyphs"`
	}
	return r.checkAttr(b.widths[i])
}
