// Generates piclib.yaml (next to this file): the outlines of the
// countries of the library flags as components, from the Admin 0
// countries and the capitals (populated places) of Natural Earth (public
// domain, 1:50m, small countries from 1:10m):
//
//	curl -LO https://raw.githubusercontent.com/nvkelso/natural-earth-vector/master/geojson/ne_50m_admin_0_countries.geojson
//	curl -LO https://raw.githubusercontent.com/nvkelso/natural-earth-vector/master/geojson/ne_50m_populated_places_simple.geojson
//	curl -LO https://raw.githubusercontent.com/nvkelso/natural-earth-vector/master/geojson/ne_10m_admin_0_countries.geojson
//	node lib/std/countries/gen.js ne_50m_admin_0_countries.geojson ne_50m_populated_places_simple.geojson ne_10m_admin_0_countries.geojson
//
// Every country is projected around its middle (longitudes scaled by the
// cosine of the latitude), its larger extent scaled to 100 and simplified;
// small far away parts (overseas territories, remote islands) and Alaska
// are left out.
"use strict";

const fs = require("fs");
const path = require("path");

const D = Math.PI / 180;
const ne = JSON.parse(fs.readFileSync(process.argv[2], "utf8"));
const flags = fs.readFileSync(path.join(__dirname, "..", "flags", "piclib.yaml"), "utf8");
const isoOf = {};
for (const kv of flags.match(/flagISO: \{([^}]*)\}/)[1].split(",")) {
  const [k, v] = kv.split(":").map((x) => x.trim().replace(/"/g, ""));
  isoOf[k] = v;
}
// the countries by their ISO codes
function countriesOf(fc) {
  const res = {};
  for (const ft of fc.features) {
    const p = ft.properties;
    let c = p.ISO_A2_EH && p.ISO_A2_EH !== "-99" ? p.ISO_A2_EH : p.ISO_A2;
    if (c === "-99") c = p.WB_A2;
    if (!res[c] || p.TYPE === "Sovereign country" || p.TYPE === "Country") res[c] = ft;
  }
  return res;
}
const byISO = countriesOf(ne);
// small countries (few points at 1:50m) from the countries at 1:10m
const fine = process.argv[4] ? countriesOf(JSON.parse(fs.readFileSync(process.argv[4], "utf8"))) : {};
const points = (g) => (g.type === "Polygon" ? [g.coordinates] : g.coordinates).reduce((n, pl) => n + pl[0].length, 0);
// parts left out: Alaska (the outline of the United States: the lower 48)
const leftOut = { US: (c) => c[1] > 51 };

// the capitals: the Admin 0 capitals, for countries with several capitals
// the one named here, for the missing ones their coordinates
const places = JSON.parse(fs.readFileSync(process.argv[3], "utf8"));
const capitalNames = { BO: "Sucre", CI: "Yamoussoukro", ZA: "Pretoria", XK: "Pristina", PS: "Ramallah", SS: "Juba" };
const capitals = { NR: { name: "Yaren", lon: 166.9209, lat: -0.5477 } };
for (const pf of places.features) {
  const q = pf.properties;
  const iso = Object.keys(capitalNames).find((c) => capitalNames[c] === q.name);
  if (iso) {
    capitals[iso] = { name: q.name, lon: q.longitude, lat: q.latitude };
  } else if (q.featurecla === "Admin-0 capital" && q.adm0cap && !capitalNames[q.iso_a2] && !capitals[q.iso_a2]) {
    capitals[q.iso_a2] = { name: q.name, lon: q.longitude, lat: q.latitude };
  }
}

const f = (v) => {
  const s = (Math.round(v * 10) / 10).toString();
  return s === "-0" ? "0" : s;
};
const area = (r) => {
  let a = 0;
  for (let i = 0; i < r.length; i++) {
    const p = r[i], q = r[(i + 1) % r.length];
    a += p[0] * q[1] - q[0] * p[1];
  }
  return a / 2;
};
const centroid = (r) => {
  let x = 0, y = 0;
  for (const p of r) { x += p[0]; y += p[1]; }
  return [x / r.length, y / r.length];
};
// Douglas-Peucker simplification of a closed ring
function simplify(r, tol) {
  const keep = new Array(r.length).fill(false);
  const dp = (i, j) => {
    let m = -1, md = 0;
    const [ax, ay] = r[i], [bx, by] = r[j];
    const dx = bx - ax, dy = by - ay, l = Math.hypot(dx, dy) || 1e-12;
    for (let k = i + 1; k < j; k++) {
      const d = Math.abs((r[k][0] - ax) * dy - (r[k][1] - ay) * dx) / l;
      if (d > md) { md = d; m = k; }
    }
    if (md > tol) { keep[m] = true; dp(i, m); dp(m, j); }
  };
  // split at the farthest point from the first
  let far = 0, fd = 0;
  for (let k = 1; k < r.length; k++) {
    const d = Math.hypot(r[k][0] - r[0][0], r[k][1] - r[0][1]);
    if (d > fd) { fd = d; far = k; }
  }
  keep[0] = keep[far] = true;
  dp(0, far);
  const r2 = r.concat([r[0]]);
  const keep2 = keep.concat([true]);
  // the second half
  const dp2 = (i, j) => {
    let m = -1, md = 0;
    const [ax, ay] = r2[i], [bx, by] = r2[j];
    const dx = bx - ax, dy = by - ay, l = Math.hypot(dx, dy) || 1e-12;
    for (let k = i + 1; k < j; k++) {
      const d = Math.abs((r2[k][0] - ax) * dy - (r2[k][1] - ay) * dx) / l;
      if (d > md) { md = d; m = k; }
    }
    if (md > tol) { keep2[m] = true; dp2(i, m); dp2(m, j); }
  };
  dp2(far, r.length);
  return r.filter((_, k) => keep2[k]);
}

const out = [];
const codes = [];
const label = {};
const names = Object.keys(isoOf).sort();
for (const name of names) {
  const iso = isoOf[name];
  let ft = byISO[iso];
  if (!ft) throw new Error("no outline for " + name + " (" + iso + ")");
  if (fine[iso] && points(ft.geometry) < 120) ft = fine[iso];
  const g = ft.geometry;
  let polys = g.type === "Polygon" ? [g.coordinates] : g.coordinates;
  // across the date line: east longitudes beyond 180
  let lo = 180, hi = -180;
  for (const pl of polys) for (const [x] of pl[0]) { lo = Math.min(lo, x); hi = Math.max(hi, x); }
  const wrap = hi - lo > 180;
  polys = polys.map((pl) => pl.map((r) => r.map(([x, y]) => [wrap && x < 0 ? x + 360 : x, y])));
  // the main part and the parts near it or large
  const sized = polys.map((pl) => {
    const r = pl[0], c = centroid(r);
    let bx0 = Infinity, bx1 = -Infinity, by0 = Infinity, by1 = -Infinity;
    for (const [x, y] of r) { bx0 = Math.min(bx0, x); bx1 = Math.max(bx1, x); by0 = Math.min(by0, y); by1 = Math.max(by1, y); }
    return { pl, c, box: [bx0, by0, bx1, by1], a: Math.abs(area(r.map(([x, y]) => [x * Math.cos(c[1] * D), y]))) };
  });
  sized.sort((a, b) => b.a - a.a);
  if (leftOut[iso]) sized.splice(0, sized.length, ...sized.filter((s) => !leftOut[iso](s.c)));
  const main = sized[0];
  // near: closer to the box of the main part than a quarter of its diagonal
  const mk = Math.cos(main.c[1] * D);
  const [mx0, my0, mx1, my1] = main.box;
  const reach = Math.max(1, Math.hypot((mx1 - mx0) * mk, my1 - my0) / 4);
  const near = (s) => {
    const [x0, y0, x1, y1] = s.box;
    const dx = Math.max(0, mx0 - x1, x0 - mx1) * mk, dy = Math.max(0, my0 - y1, y0 - my1);
    return Math.hypot(dx, dy) <= reach;
  };
  let kept = sized.filter((s) => s === main || s.a >= 0.2 * main.a || near(s));
  // the projection around the middle
  let x0 = Infinity, x1 = -Infinity, y0 = Infinity, y1 = -Infinity;
  for (const s of kept) for (const [x, y] of s.pl[0]) { x0 = Math.min(x0, x); x1 = Math.max(x1, x); y0 = Math.min(y0, y); y1 = Math.max(y1, y); }
  const k = Math.cos(((y0 + y1) / 2) * D);
  const w = (x1 - x0) * k, h = y1 - y0, sc = 100 / Math.max(w, h);
  const cx = (x0 + x1) / 2, cy = (y0 + y1) / 2;
  const P = ([x, y]) => [(x - cx) * k * sc, (y - cy) * sc];
  // the rings: simplified, small islands left out (the three largest parts stay)
  const rings = [];
  kept.forEach((s, i) => {
    s.pl.forEach((r0, j) => {
      let r = r0.slice(0, -1).map(P);
      if (r.length < 3) return;
      r = simplify(r, 0.35);
      const a = area(r);
      if (r.length < 3 || (Math.abs(a) < 0.05 && (i >= 3 || j > 0))) return;
      // outer rings counterclockwise, holes clockwise (nonzero filling)
      if ((j === 0) !== (a > 0)) r.reverse();
      rings.push(r);
    });
  });
  const d = rings.map((r) => "M " + r.map(([x, y]) => f(x) + " " + f(y)).join(" L ") + " Z").join(" ");
  let lx = ft.properties.LABEL_X, ly = ft.properties.LABEL_Y;
  if (wrap && lx < 0) lx += 360;
  const [px, py] = P([lx, ly]);
  const cp = capitals[iso];
  if (!cp) throw new Error("no capital for " + name + " (" + iso + ")");
  const [qx, qy] = P([wrap && cp.lon < 0 ? cp.lon + 360 : cp.lon, cp.lat]);
  label[name] = [ft.properties.LABEL_X, ft.properties.LABEL_Y];
  codes.push(`${JSON.stringify(iso)}: ${name}`);
  const W = f(w * sc), H = f(h * sc);
  // the path data in lines of about 100 characters
  const lines = [];
  let line = "";
  for (const tok of d.split(" ")) {
    if (line.length + tok.length > 96) { lines.push(line); line = ""; }
    line += (line ? " " : "") + tok;
  }
  lines.push(line);
  out.push(`  ${name}:
    description: the outline of ${ft.properties.NAME_EN || ft.properties.NAME}
    params:
      size: {type: length, default: 100, description: "the larger extent (the outline is ${W} x ${H} at size 100)"}
      look: {type: style, default: [], description: "style of the country (fill, stroke, text, ...), overriding the default look"}
      flat: {type: bool, default: false, description: "unused: the countries are flat (for the common parameters of the libraries)"}
      label: {type: any, default: "", description: "text or element in the country (at the anchor label)"}
      capital: {type: bool, default: false, description: "a point at the capital (${cp.name}, the anchor capital)"}
      places: {type: list, default: [], description: "points at geographic coordinates: {lat: 49.0069, lon: 8.4037, label: Karlsruhe, name: karlsruhe} (degrees, north and east positive; label and name optional, the name default place1, ...): a point (class place) with the label to its right, reachable as part (de.karlsruhe); places outside of the box of the country are left out"}
      placeLook: {type: style, default: [], description: "a style for the points of the places and their labels (default style placeLook: navy points, bold labels)"}
    functions:
      # the position of a longitude and a latitude in the country
      px(lon): "r3((${wrap ? "(lon < 0 ? lon + 360 : lon)" : "lon"} - ${+cx.toPrecision(9)}) * ${+(k * sc).toPrecision(8)} * size / 100)"
      py(lat): "r3((lat - ${+cy.toPrecision(9)}) * ${+sc.toPrecision(8)} * size / 100)"
      inside(p): "abs(px(p.lon)) <= ${+(w * sc / 200).toPrecision(6)} * size && abs(py(p.lat)) <= ${+(h * sc / 200).toPrecision(6)} * size"
    outline: shape
    anchorsOf: shape
    elements:
      - name: shape
        class: country
        type: path
        at: (0;0)
        anchor: c
        size: ["\${size * ${+(w * sc / 100).toFixed(4)}}", "\${size * ${+(h * sc / 100).toFixed(4)}}"]
        anchors: {label: "(${f(px)};${f(py)})", capital: "(${f(qx)};${f(qy)})"}
        style: [countryLook, "\${look}"]
        path: >-
${lines.map((l) => "          " + l).join("\n")}
      - {if: "\${capital}", class: capital, type: circle, radius: "\${r3(1.5 + size / 50)}", at: shape.capital, style: capitalLook}
      - repeat: {var: p, index: i, values: "\${places}"}
        elements:
          - {if: "\${inside(p)}", name: "\${has(p, 'name') ? p.name : 'place' + str(i + 1)}", class: place, type: circle,
             radius: "\${r3(1.2 + size / 60)}", at: "(\${px(p.lon)};\${py(p.lat)})", style: [placeLook, "\${placeLook}"],
             text: {value: "\${has(p, 'label') ? p.label : ''}", position: e, anchor: w, gap: 3}}
      - {type: text, at: shape.label, if: "\${label != ''}", text: {value: "\${type(label) == 'mapping' ? '' : label}", element: "\${type(label) == 'mapping' ? label : null}"}}`);
}

const y = `# Generated by node lib/std/countries/gen.js, do not edit.
#
# countries: the outlines of the countries (those of the library flags), from
# Natural Earth (public domain, 1:50m, small countries 1:10m), simplified.
# lib2go: prefix Country
#
#   include: [std/countries]
#   elements:
#     - {type: countries:germany, params: {size: 120, label: DE}}
#     - {type: "countries:\${countryCodes['FR']}"}
#
# Every country is drawn in a projection around its middle, its larger extent
# is size (default 100); small far away parts (overseas territories) are left
# out. The anchor label is a point inside the country for a label, capital
# the capital (with capital: true a point).
name: std/countries
version: v1.0.0
vars:
  # the names of the countries by ISO 3166-1 alpha-2 code (Kosovo: XK):
  # type: "countries:\${countryCodes['FR']}"
  countryCodes: {${codes.join(", ")}}
functions:
  r3(v): round(v * 1000) / 1000
styles:
  placeLook:
    fill: navy
    stroke: {width: 1, color: white}
    text: {size: 10, color: navy, bold: true}
  capitalLook:
    fill: crimson
    stroke: {width: 1, color: white}
  countryLook:
    fill: "#9cc97a"
    stroke: {width: 0.8, color: "#3f6e2f", join: round}
components:
${out.join("\n")}
`;
fs.writeFileSync(path.join(__dirname, "piclib.yaml"), y);
console.log(names.length + " countries written, " + Math.round(y.length / 1024) + " KB");
