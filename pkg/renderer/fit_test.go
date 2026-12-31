package renderer

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("fit", func() {
	const long = "a much longer label of a box"
	size := func(el string) (float64, float64) {
		n := layoutOf("elements:\n  - " + el + "\n").root.byName["a"]
		return n.w, n.h
	}
	scale := func(el string) float64 {
		t := layoutOf("elements:\n  - " + el + "\n").root.byName["a"].el.Text
		if t.Scale == nil {
			return 1
		}
		Expect(t.Scale.W).To(BeNumerically("~", t.Scale.H, 1e-9))
		return t.Scale.W
	}

	It("adapts the shape (default), nothing (none) or the label (label)", func() {
		w, h := size("{name: a, type: box, text: \"" + long + "\"}")
		Expect(w).To(BeNumerically(">", 80))
		Expect(h).To(Equal(50.0))
		for _, f := range []string{"none", "false"} {
			w, h = size("{name: a, type: box, text: \"" + long + "\", fit: " + f + "}")
			Expect([]float64{w, h}).To(Equal([]float64{80, 50}), f)
		}
		el := "{name: a, type: box, text: \"" + long + "\", fit: label}"
		w, h = size(el)
		Expect([]float64{w, h}).To(Equal([]float64{80, 50}))
		Expect(scale(el)).To(BeNumerically("<", 1))
		// a short label is scaled up
		Expect(scale("{name: a, type: box, text: Hi, fit: label}")).To(BeNumerically(">", 1))
	})

	It("scales the label only in a direction", func() {
		Expect(scale("{name: a, type: box, text: Hi, fit: {width: label, height: label, label: shrink}}")).To(Equal(1.0))
		Expect(scale("{name: a, type: box, text: \"" + long + "\", fit: {width: label, height: label, label: shrink}}")).To(BeNumerically("<", 1))
		Expect(scale("{name: a, type: box, text: \"" + long + "\", fit: {width: label, height: label, label: grow}}")).To(Equal(1.0))
		// limits of the font size (default 12)
		Expect(scale("{name: a, type: box, text: \"" + long + "\", fit: {width: label, height: label, min: 10}}")).To(BeNumerically("~", 10.0/12, 1e-6))
		Expect(scale("{name: a, type: box, text: Hi, fit: {width: label, height: label, max: 18}}")).To(BeNumerically("~", 18.0/12, 1e-6))
	})

	It("adapts per side: the label to a given width, the height to the label", func() {
		el := "{name: a, type: box, width: 200, text: Hi, fit: {width: label, height: shape}}"
		w, h := size(el)
		k := scale(el)
		Expect(w).To(Equal(200.0))
		Expect(k).To(BeNumerically(">", 3))
		Expect(h).To(BeNumerically(">", 50))
		// only the width grows
		w, h = size("{name: a, type: box, text: \"" + long + "\", fit: {width: shape, height: none}}")
		Expect(w).To(BeNumerically(">", 80))
		Expect(h).To(Equal(50.0))
	})

	It("lets the shape just fit the label (shape: both) or only shrink", func() {
		w, h := size("{name: a, type: box, text: Hi, fit: {shape: both}}")
		Expect(w).To(BeNumerically("<", 80))
		Expect(h).To(BeNumerically("<", 50))
		w, _ = size("{name: a, type: box, text: \"" + long + "\", fit: {shape: shrink}}")
		Expect(w).To(Equal(80.0))
		w, _ = size("{name: a, type: box, text: Hi, fit: {shape: shrink}}")
		Expect(w).To(BeNumerically("<", 80))
	})

	It("adapts instances of components by their parameters, not their labels", func() {
		const comp = "components:\n  c:\n    params: {w: {type: length, default: 40}, h: {type: length, default: 20}, label: {type: any, default: \"\"}}\n    fit: {width: w, height: h, label: label}\n    elements: [{type: box, size: [\"${w}\", \"${h}\"], text: \"${label}\"}]\n"
		// the width of the box of the instance (the label may stand out)
		lay := func(fit string) string {
			return renderString(comp + "elements:\n  - {name: a, type: c, params: {label: \"" + long + "\"}" + fit + "}\n")
		}
		Expect(lay("")).NotTo(ContainSubstring(`M -20 -10 L 20 -10`))
		Expect(lay(", fit: none")).To(ContainSubstring(`M -20 -10 L 20 -10`))
		Expect(renderError(comp + "elements:\n  - {type: c, params: {label: x}, fit: label}\n")).To(MatchError(ContainSubstring("the label adapts only in shapes")))
	})

	It("reports invalid values", func() {
		Expect(renderError("elements:\n  - {type: box, text: x, fit: {width: big}}\n")).To(MatchError(ContainSubstring(`fit: invalid width "big"`)))
		Expect(renderError("elements:\n  - {type: box, text: x, fit: maybe}\n")).To(MatchError(ContainSubstring(`invalid fit "maybe"`)))
	})
})

var _ = Describe("labels not resizable", func() {
	It("keep their size in scaled instances", func() {
		const comp = "components:\n  c:\n    params: {r: {type: bool, default: true}}\n    elements: [{type: box, size: [60, 20], text: {value: x, resizable: \"${r}\"}}]\n"
		Expect(renderString(comp + "elements:\n  - {type: c, scale: 2}\n")).To(ContainSubstring(`<g transform="scale(2)"><text`))
		Expect(renderString(comp + "elements:\n  - {type: c, scale: 2, params: {r: false}}\n")).To(ContainSubstring(`<g><text`))
	})
})
