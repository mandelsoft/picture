// Generates piclib.yaml (next to this file): the national flags as
// components (rectangles of stripes, crosses, bands, stars, ...).
// Coats of arms and detailed emblems are simplified or omitted.
//
//	node lib/std/flags/gen.js
//
// Every national flag is drawn at the design height 60 and the width of its
// official ratio, in a group scaled to the parameters w and h.
"use strict";

const H0 = 60;

// geometry of the flag being drawn: W x H0 pixels, x right, y down
let W = 90;
let out = [];

const f = (v) => {
  const s = (Math.round(v * 100) / 100).toString();
  return s === "-0" ? "0" : s;
};
// scene coordinates (center origin, y up)
const X = (x) => x - W / 2;
const Y = (y) => H0 / 2 - y;

function rectP(x0, y0, x1, y1, c) {
  if (x1 - x0 <= 0 || y1 - y0 <= 0) return;
  out.push(`{type: box, size: [${f(x1 - x0)}, ${f(y1 - y0)}], at: "(${f(X((x0 + x1) / 2))};${f(Y((y0 + y1) / 2))})", fill: "${c}", stroke: none}`);
}
// rect in fractions of the flag
function rect(u0, v0, u1, v1, c) { rectP(u0 * W, v0 * H0, u1 * W, v1 * H0, c); }

// clips a polygon (pixels) to a rectangle (Sutherland-Hodgman)
function clip(pts, [x0, y0, x1, y1]) {
  const edges = [
    [(p) => p[0] >= x0, (a, b) => [x0, a[1] + (b[1] - a[1]) * (x0 - a[0]) / (b[0] - a[0])]],
    [(p) => p[0] <= x1, (a, b) => [x1, a[1] + (b[1] - a[1]) * (x1 - a[0]) / (b[0] - a[0])]],
    [(p) => p[1] >= y0, (a, b) => [a[0] + (b[0] - a[0]) * (y0 - a[1]) / (b[1] - a[1]), y0]],
    [(p) => p[1] <= y1, (a, b) => [a[0] + (b[0] - a[0]) * (y1 - a[1]) / (b[1] - a[1]), y1]],
  ];
  for (const [inside, cut] of edges) {
    const res = [];
    for (let i = 0; i < pts.length; i++) {
      const a = pts[(i + pts.length - 1) % pts.length], b = pts[i];
      if (inside(b)) {
        if (!inside(a)) res.push(cut(a, b));
        res.push(b);
      } else if (inside(a)) res.push(cut(a, b));
    }
    pts = res;
    if (!pts.length) break;
  }
  return pts;
}

// polygon in pixels, clipped to the flag (or a region)
function polyP(pts, c, region) {
  pts = clip(pts, region || [0, 0, W, H0]);
  if (pts.length < 3) return;
  const xs = pts.map((p) => p[0]), ys = pts.map((p) => p[1]);
  const bx0 = Math.min(...xs), bx1 = Math.max(...xs), by0 = Math.min(...ys), by1 = Math.max(...ys);
  if (bx1 - bx0 < 0.05 || by1 - by0 < 0.05) return;
  const p = pts.map((q) => `[${f(q[0] - bx0)}, ${f(by1 - q[1])}]`).join(", ");
  out.push(`{type: polygon, points: [${p}], size: [${f(bx1 - bx0)}, ${f(by1 - by0)}], at: "(${f(X((bx0 + bx1) / 2))};${f(Y((by0 + by1) / 2))})", anchor: c, fill: "${c}", stroke: none}`);
}
function poly(pts, c, region) { polyP(pts.map(([u, v]) => [u * W, v * H0]), c, region); }

// a band of the thickness t (fraction of the height) along the line from p
// to q (fractions), clipped to the flag (or a region in pixels)
function band(p, q, t, c, region) {
  const a = [p[0] * W, p[1] * H0], b = [q[0] * W, q[1] * H0];
  const dx = b[0] - a[0], dy = b[1] - a[1], l = Math.hypot(dx, dy);
  const ex = dx / l * 2 * (W + H0), ey = dy / l * 2 * (W + H0);
  const nx = -dy / l * t * H0 / 2, ny = dx / l * t * H0 / 2;
  const a2 = [a[0] - ex, a[1] - ey], b2 = [b[0] + ex, b[1] + ey];
  polyP([[a2[0] + nx, a2[1] + ny], [b2[0] + nx, b2[1] + ny], [b2[0] - nx, b2[1] - ny], [a2[0] - nx, a2[1] - ny]], c, region);
}

function circle(u, v, r, c) {
  out.push(`{type: circle, radius: ${f(r * H0)}, at: "(${f(X(u * W))};${f(Y(v * H0))})", fill: "${c}", stroke: none}`);
}
function ring(u, v, r, c, w) {
  out.push(`{type: circle, radius: ${f(r * H0)}, at: "(${f(X(u * W))};${f(Y(v * H0))})", fill: none, stroke: {width: ${f(w * H0)}, color: "${c}"}}`);
}
// a star with n points (radius r: fraction of the height), the first point
// in the direction a (degrees, 90: up)
function star(u, v, r, c, n = 5, a = 90, inner) {
  const i = inner || (n === 5 ? 0.382 : 0.5);
  out.push(`{type: star, sides: ${n}, inner: ${i}, size: [${f(2 * r * H0)}, ${f(2 * r * H0)}], startAngle: ${f(a)}, at: "(${f(X(u * W))};${f(Y(v * H0))})", fill: "${c}", stroke: none}`);
}
// a crescent: a circle covered by a circle of the background, moved by d
// (fractions of the height, positive: to the right) and of the radius ri
function crescent(u, v, r, c, bg, d, ri, dy = 0) {
  circle(u, v, r, c);
  circle(u + d * H0 / W, v + dy, ri, bg);
}

// stripes over the whole flag (or a part): colors and weights
function hs(colors, weights, u0 = 0, u1 = 1, v0 = 0, v1 = 1) {
  weights = weights || colors.map(() => 1);
  const sum = weights.reduce((a, b) => a + b, 0);
  let v = v0;
  colors.forEach((c, i) => {
    const d = (v1 - v0) * weights[i] / sum;
    rect(u0, v, u1, v + d, c);
    v += d;
  });
}
function vs(colors, weights, u0 = 0, u1 = 1, v0 = 0, v1 = 1) {
  weights = weights || colors.map(() => 1);
  const sum = weights.reduce((a, b) => a + b, 0);
  let u = u0;
  colors.forEach((c, i) => {
    const d = (u1 - u0) * weights[i] / sum;
    rect(u, v0, u + d, v1, c);
    u += d;
  });
}
// a cross of the thickness t (fraction of the height), its vertical bar at
// u (fraction of the width)
function cross(c, t, u = 0.5, v = 0.5) {
  const tw = t * H0 / W;
  rect(u - tw / 2, 0, u + tw / 2, 1, c);
  rect(0, v - t / 2, 1, v + t / 2, c);
}
function nordic(c, t, inner, ti) {
  cross(c, t, 0.375 * 1.0);
  if (inner) cross(inner, ti, 0.375);
}
// triangle at the hoist reaching to d (fraction of the width)
function tri(d, c, v0 = 0, v1 = 1) { poly([[0, v0], [d, (v0 + v1) / 2], [0, v1]], c); }

// the Union Jack in the region (fractions)
function unionJack(u0, v0, u1, v1) {
  const r = [u0 * W, v0 * H0, u1 * W, v1 * H0];
  const ch = (v1 - v0);
  rect(u0, v0, u1, v1, "#012169");
  const p = [u0, v0], q = [u1, v1], p2 = [u0, v1], q2 = [u1, v0];
  band(p, q, ch * 0.2, "white", r);
  band(p2, q2, ch * 0.2, "white", r);
  band(p, q, ch * 0.067, "#c8102e", r);
  band(p2, q2, ch * 0.067, "#c8102e", r);
  const um = (u0 + u1) / 2, vm = (v0 + v1) / 2;
  const tw = ch / 3 * H0 / W;
  rect(um - tw / 2, v0, um + tw / 2, v1, "white");
  rect(u0, vm - ch / 6, u1, vm + ch / 6, "white");
  const tr = ch / 5 * H0 / W;
  rect(um - tr / 2, v0, um + tr / 2, v1, "#c8102e");
  rect(u0, vm - ch / 10, u1, vm + ch / 10, "#c8102e");
}

// the ISO 3166-1 alpha-2 codes of the countries (Kosovo: XK)
const codes = {"afghanistan": "AF", "albania": "AL", "algeria": "DZ", "andorra": "AD", "angola": "AO", "antiguaAndBarbuda": "AG", "argentina": "AR", "armenia": "AM", "australia": "AU", "austria": "AT", "azerbaijan": "AZ", "bahamas": "BS", "bahrain": "BH", "bangladesh": "BD", "barbados": "BB", "belarus": "BY", "belgium": "BE", "belize": "BZ", "benin": "BJ", "bhutan": "BT", "bolivia": "BO", "bosniaAndHerzegovina": "BA", "botswana": "BW", "brazil": "BR", "brunei": "BN", "bulgaria": "BG", "burkinaFaso": "BF", "burundi": "BI", "caboVerde": "CV", "cambodia": "KH", "cameroon": "CM", "canada": "CA", "centralAfricanRepublic": "CF", "chad": "TD", "chile": "CL", "china": "CN", "colombia": "CO", "comoros": "KM", "congo": "CG", "drCongo": "CD", "costaRica": "CR", "ivoryCoast": "CI", "croatia": "HR", "cuba": "CU", "cyprus": "CY", "czechia": "CZ", "denmark": "DK", "djibouti": "DJ", "dominica": "DM", "dominicanRepublic": "DO", "ecuador": "EC", "egypt": "EG", "elSalvador": "SV", "equatorialGuinea": "GQ", "eritrea": "ER", "estonia": "EE", "eswatini": "SZ", "ethiopia": "ET", "fiji": "FJ", "finland": "FI", "france": "FR", "gabon": "GA", "gambia": "GM", "georgia": "GE", "germany": "DE", "ghana": "GH", "greece": "GR", "grenada": "GD", "guatemala": "GT", "guinea": "GN", "guineaBissau": "GW", "guyana": "GY", "haiti": "HT", "honduras": "HN", "hungary": "HU", "iceland": "IS", "india": "IN", "indonesia": "ID", "iran": "IR", "iraq": "IQ", "ireland": "IE", "israel": "IL", "italy": "IT", "jamaica": "JM", "japan": "JP", "jordan": "JO", "kazakhstan": "KZ", "kenya": "KE", "kiribati": "KI", "northKorea": "KP", "southKorea": "KR", "kosovo": "XK", "kuwait": "KW", "kyrgyzstan": "KG", "laos": "LA", "latvia": "LV", "lebanon": "LB", "lesotho": "LS", "liberia": "LR", "libya": "LY", "liechtenstein": "LI", "lithuania": "LT", "luxembourg": "LU", "madagascar": "MG", "malawi": "MW", "malaysia": "MY", "maldives": "MV", "mali": "ML", "malta": "MT", "marshallIslands": "MH", "mauritania": "MR", "mauritius": "MU", "mexico": "MX", "micronesia": "FM", "moldova": "MD", "monaco": "MC", "mongolia": "MN", "montenegro": "ME", "morocco": "MA", "mozambique": "MZ", "myanmar": "MM", "namibia": "NA", "nauru": "NR", "nepal": "NP", "netherlands": "NL", "newZealand": "NZ", "nicaragua": "NI", "niger": "NE", "nigeria": "NG", "northMacedonia": "MK", "norway": "NO", "oman": "OM", "pakistan": "PK", "palau": "PW", "palestine": "PS", "panama": "PA", "papuaNewGuinea": "PG", "paraguay": "PY", "peru": "PE", "philippines": "PH", "poland": "PL", "portugal": "PT", "qatar": "QA", "romania": "RO", "russia": "RU", "rwanda": "RW", "saintKittsAndNevis": "KN", "saintLucia": "LC", "saintVincentAndTheGrenadines": "VC", "samoa": "WS", "sanMarino": "SM", "saoTomeAndPrincipe": "ST", "saudiArabia": "SA", "senegal": "SN", "serbia": "RS", "seychelles": "SC", "sierraLeone": "SL", "singapore": "SG", "slovakia": "SK", "slovenia": "SI", "solomonIslands": "SB", "somalia": "SO", "southAfrica": "ZA", "southSudan": "SS", "spain": "ES", "sriLanka": "LK", "sudan": "SD", "suriname": "SR", "sweden": "SE", "switzerland": "CH", "syria": "SY", "taiwan": "TW", "tajikistan": "TJ", "tanzania": "TZ", "thailand": "TH", "timorLeste": "TL", "togo": "TG", "tonga": "TO", "trinidadAndTobago": "TT", "tunisia": "TN", "turkey": "TR", "turkmenistan": "TM", "tuvalu": "TV", "uganda": "UG", "ukraine": "UA", "unitedArabEmirates": "AE", "unitedKingdom": "GB", "unitedStates": "US", "uruguay": "UY", "uzbekistan": "UZ", "vanuatu": "VU", "vaticanCity": "VA", "venezuela": "VE", "vietnam": "VN", "yemen": "YE", "zambia": "ZM", "zimbabwe": "ZW"};


const flags = [];
// def adds a national flag: name, English name, ratio (width / height)
function def(name, title, ratio, draw) { flags.push({ name, title, ratio, draw }); }

// colors
const RED = "#ce1126", GREEN = "#007a3d", BLUE = "#0038a8", YEL = "#fcd116", WHITE = "white", BLACK = "black";

def("afghanistan", "Afghanistan", 1.5, () => vs([BLACK, "#be0000", "#009900"]));
def("albania", "Albania", 1.4, () => { rect(0, 0, 1, 1, "#e41e20"); star(0.5, 0.5, 0.25, BLACK, 2, 90, 0.35); });
def("algeria", "Algeria", 1.5, () => { vs(["#006233", WHITE]); crescent(0.5, 0.5, 0.25, "#d21034", WHITE, 0.06, 0.2); star(0.56, 0.5, 0.1, "#d21034", 5, 70); });
def("andorra", "Andorra", 10 / 7, () => vs(["#10069f", "#fedd00", "#d50032"], [8, 9, 8]));
def("angola", "Angola", 1.5, () => { hs(["#cc092f", BLACK]); star(0.5, 0.5, 0.13, "#ffcb00"); });
def("antiguaAndBarbuda", "Antigua and Barbuda", 1.5, () => {
  rect(0, 0, 1, 1, "#ce1126");
  const slice = (y0, y1, c) => poly([[y0 / 2, y0], [1 - y0 / 2, y0], [1 - y1 / 2, y1], [y1 / 2, y1]], c);
  slice(0, 0.42, BLACK);
  star(0.5, 0.42, 0.17, "#fcd116", 16);
  slice(0.42, 0.62, "#0072c6");
  poly([[0.31, 0.62], [0.69, 0.62], [0.5, 1]], WHITE);
});
def("argentina", "Argentina", 1.6, () => { hs(["#74acdf", WHITE, "#74acdf"]); star(0.5, 0.5, 0.12, "#f6b40e", 16); });
def("armenia", "Armenia", 2, () => hs(["#d90012", "#0033a0", "#f2a800"]));
def("australia", "Australia", 2, () => {
  rect(0, 0, 1, 1, "#012169"); unionJack(0, 0, 0.5, 0.5);
  star(0.25, 0.75, 0.15, WHITE, 7);
  for (const [u, v, r] of [[0.75, 0.83, 0.075], [0.62, 0.45, 0.075], [0.75, 0.17, 0.075], [0.87, 0.38, 0.075], [0.81, 0.54, 0.045]]) star(u, v, r, WHITE, r < 0.05 ? 5 : 7);
});
def("austria", "Austria", 1.5, () => hs(["#c8102e", WHITE, "#c8102e"]));
def("azerbaijan", "Azerbaijan", 2, () => { hs(["#0092bc", "#e4002b", "#00af66"]); crescent(0.48, 0.5, 0.15, WHITE, "#e4002b", 0.04, 0.125); star(0.55, 0.5, 0.06, WHITE, 8); });
def("bahamas", "Bahamas", 2, () => { hs(["#00778b", "#ffc72c", "#00778b"]); tri(0.43, BLACK); });
def("bahrain", "Bahrain", 5 / 3, () => {
  rect(0, 0, 1, 1, "#ce1126");
  const pts = [[0, 0], [0.25, 0]];
  for (let i = 0; i < 5; i++) { pts.push([0.4, (i + 0.5) / 5]); pts.push([0.25, (i + 1) / 5]); }
  pts.push([0, 1]); poly(pts, WHITE);
});
def("bangladesh", "Bangladesh", 5 / 3, () => { rect(0, 0, 1, 1, "#006a4e"); circle(0.45, 0.5, 1 / 3, "#f42a41"); });
def("barbados", "Barbados", 1.5, () => {
  vs(["#00267f", "#ffc726", "#00267f"]);
  rect(0.49, 0.3, 0.51, 0.75, BLACK); rect(0.44, 0.3, 0.46, 0.5, BLACK); rect(0.54, 0.3, 0.56, 0.5, BLACK); rect(0.44, 0.48, 0.56, 0.52, BLACK);
});
def("belarus", "Belarus", 2, () => { hs(["#c8313e", "#4aa657"], [2, 1]); rect(0, 0, 0.11, 1, WHITE); for (let i = 0; i < 6; i++) poly([[0.055, i / 6 + 0.02], [0.095, i / 6 + 0.083], [0.055, i / 6 + 0.146], [0.015, i / 6 + 0.083]], "#c8313e"); });
def("belgium", "Belgium", 15 / 13, () => vs([BLACK, "#fdda24", "#ef3340"]));
def("belize", "Belize", 1.5, () => { hs(["#ce1126", "#003f87", "#ce1126"], [1, 8, 1]); circle(0.5, 0.5, 0.3, WHITE); ring(0.5, 0.5, 0.27, "#4f8b3a", 0.03); });
def("benin", "Benin", 1.5, () => { hs(["#fcd116", "#e8112d"], null, 0.4, 1); rect(0, 0, 0.4, 1, "#008751"); });
def("bhutan", "Bhutan", 1.5, () => { poly([[0, 0], [1, 0], [0, 1]], "#ffd520"); poly([[1, 0], [1, 1], [0, 1]], "#ff4e12"); circle(0.5, 0.5, 0.2, WHITE); });
def("bolivia", "Bolivia", 22 / 15, () => hs(["#d52b1e", "#f9e300", "#007934"]));
def("bosniaAndHerzegovina", "Bosnia and Herzegovina", 2, () => {
  rect(0, 0, 1, 1, "#002395"); poly([[0.27, 0], [0.77, 0], [0.77, 1]], "#fecb00");
  for (let i = 0; i < 9; i++) star(0.2 + i * 0.0625, 0.06 + i * 0.12, 0.06, WHITE);
});
def("botswana", "Botswana", 1.5, () => hs(["#75aadb", WHITE, BLACK, WHITE, "#75aadb"], [9, 1, 4, 1, 9]));
def("brazil", "Brazil", 10 / 7, () => {
  rect(0, 0, 1, 1, "#009c3b"); poly([[0.085, 0.5], [0.5, 0.12], [0.915, 0.5], [0.5, 0.88]], "#ffdf00");
  circle(0.5, 0.5, 0.25, "#002776"); band([0.33, 0.45], [0.67, 0.58], 0.04, WHITE, [0.5 * W - 0.25 * H0 + 1, 0.25 * H0 + 1, 0.5 * W + 0.25 * H0 - 1, 0.75 * H0 - 1]);
});
def("brunei", "Brunei", 2, () => { rect(0, 0, 1, 1, "#f7e017"); band([0, 0.25], [1, 0.75], 0.32, WHITE); band([0, 0.43], [1, 0.93], 0.17, BLACK); circle(0.5, 0.5, 0.2, "#cf1126"); });
def("bulgaria", "Bulgaria", 5 / 3, () => hs([WHITE, "#00966e", "#d62612"]));
def("burkinaFaso", "Burkina Faso", 1.5, () => { hs(["#ef2b2d", "#009e49"]); star(0.5, 0.5, 0.17, "#fcd116"); });
def("burundi", "Burundi", 5 / 3, () => {
  poly([[0, 0], [1, 0], [0.5, 0.5]], "#ce1126"); poly([[0, 1], [1, 1], [0.5, 0.5]], "#ce1126");
  poly([[0, 0], [0.5, 0.5], [0, 1]], "#1eb53a"); poly([[1, 0], [0.5, 0.5], [1, 1]], "#1eb53a");
  band([0, 0], [1, 1], 0.15, WHITE); band([0, 1], [1, 0], 0.15, WHITE); circle(0.5, 0.5, 0.3, WHITE);
  for (const [u, v] of [[0.5, 0.36], [0.43, 0.6], [0.57, 0.6]]) star(u, v, 0.09, "#ce1126", 6);
});
def("caboVerde", "Cabo Verde", 5 / 3, () => {
  hs(["#003893", WHITE, "#cf2027", WHITE, "#003893"], [6, 1, 1, 1, 3]);
  for (let i = 0; i < 10; i++) { const a = i * 36 * Math.PI / 180; star(0.375 + Math.cos(a) * 0.23 * H0 / W, 0.625 + Math.sin(a) * 0.23, 0.045, "#f7d116"); }
});
def("cambodia", "Cambodia", 25 / 16, () => {
  hs(["#032ea1", "#e00025", "#032ea1"], [1, 2, 1]);
  poly([[0.33, 0.68], [0.36, 0.5], [0.42, 0.45], [0.46, 0.33], [0.5, 0.28], [0.54, 0.33], [0.58, 0.45], [0.64, 0.5], [0.67, 0.68]], WHITE);
});
def("cameroon", "Cameroon", 1.5, () => { vs(["#007a5e", "#ce1126", "#fcd116"]); star(0.5, 0.5, 0.13, "#fcd116"); });
def("canada", "Canada", 2, () => {
  vs(["#d80621", WHITE, "#d80621"], [1, 2, 1]);
  const leaf = [[0, 1], [0.12, 0.75], [0.3, 0.82], [0.24, 0.4], [0.5, 0.62], [0.56, 0.5], [0.82, 0.56], [0.74, 0.3], [0.86, 0.24], [0.5, -0.06], [0.56, -0.24], [0.06, -0.18], [0.06, -0.6], [-0.06, -0.6], [-0.06, -0.18], [-0.56, -0.24], [-0.5, -0.06], [-0.86, 0.24], [-0.74, 0.3], [-0.82, 0.56], [-0.56, 0.5], [-0.5, 0.62], [-0.24, 0.4], [-0.3, 0.82], [-0.12, 0.75]];
  polyP(leaf.map(([x, y]) => [W / 2 + x * 0.4 * H0, H0 / 2 - y * 0.4 * H0 + 0.04 * H0]), "#d80621");
});
def("centralAfricanRepublic", "Central African Republic", 5 / 3, () => { hs(["#003082", WHITE, "#289728", "#ffce00"]); rect(0.43, 0, 0.57, 1, "#d21034"); star(0.18, 0.125, 0.09, "#ffce00"); });
def("chad", "Chad", 1.52, () => vs(["#002664", "#fecb00", "#c60c30"]));
def("chile", "Chile", 1.5, () => { rect(0, 0, 1, 0.5, WHITE); rect(0, 0.5, 1, 1, "#d52b1e"); rect(0, 0, 1 / 3, 0.5, "#0039a6"); star(1 / 6, 0.25, 0.12, WHITE); });
def("china", "China", 1.5, () => {
  rect(0, 0, 1, 1, "#ee1c25"); star(1 / 6, 0.25, 0.15, "#ffff00");
  for (const [u, v, a] of [[1 / 3, 0.1, 120], [0.4, 0.2, 100], [0.4, 0.35, 75], [1 / 3, 0.45, 50]]) star(u, v, 0.05, "#ffff00", 5, a);
});
def("colombia", "Colombia", 1.5, () => hs(["#fcd116", "#003893", "#ce1126"], [2, 1, 1]));
def("comoros", "Comoros", 5 / 3, () => {
  hs(["#ffc61e", WHITE, "#ce1126", "#3a75c4"]); tri(0.45, "#3d8e33");
  crescent(0.16, 0.5, 0.2, WHITE, "#3d8e33", 0.07, 0.18);
  for (let i = 0; i < 4; i++) star(0.2, 0.32 + i * 0.12, 0.035, WHITE);
});
def("congo", "Republic of the Congo", 1.5, () => { poly([[0, 0], [1, 0], [0, 1]], "#009543"); poly([[1, 0], [1, 1], [0, 1]], "#dc241f"); band([0, 1], [1, 0], 0.3, "#fbde4a"); });
def("drCongo", "Democratic Republic of the Congo", 4 / 3, () => { rect(0, 0, 1, 1, "#007fff"); band([0, 1], [1, 0], 0.3, "#f7d618"); band([0, 1], [1, 0], 0.22, "#ce1021"); star(0.17, 0.2, 0.15, "#f7d618"); });
def("costaRica", "Costa Rica", 5 / 3, () => hs(["#002b7f", WHITE, "#ce1126", WHITE, "#002b7f"], [1, 1, 2, 1, 1]));
def("ivoryCoast", "Côte d'Ivoire", 1.5, () => vs(["#f77f00", WHITE, "#009e60"]));
def("croatia", "Croatia", 2, () => {
  hs(["#ff0000", WHITE, "#171796"]);
  for (let i = 0; i < 5; i++) for (let j = 0; j < 5; j++) rect(0.44 + i * 0.024, 0.32 + j * 0.072, 0.44 + (i + 1) * 0.024, 0.32 + (j + 1) * 0.072, (i + j) % 2 ? WHITE : "#ff0000");
});
def("cuba", "Cuba", 2, () => { hs(["#002a8f", WHITE, "#002a8f", WHITE, "#002a8f"]); tri(0.43, "#cf142b"); star(0.15, 0.5, 0.13, WHITE); });
def("cyprus", "Cyprus", 1.5, () => { rect(0, 0, 1, 1, WHITE); poly([[0.3, 0.5], [0.42, 0.36], [0.6, 0.33], [0.72, 0.26], [0.66, 0.36], [0.6, 0.48], [0.45, 0.55]], "#d57800"); });
def("czechia", "Czechia", 1.5, () => { hs([WHITE, "#d7141a"]); tri(0.5, "#11457e"); });
def("denmark", "Denmark", 37 / 28, () => { rect(0, 0, 1, 1, "#c8102e"); cross(WHITE, 4 / 28, 14 / 37); });
def("djibouti", "Djibouti", 1.5, () => { hs(["#6ab2e7", "#12ad2b"]); tri(0.5, WHITE); star(0.18, 0.5, 0.11, "#d7141a"); });
def("dominica", "Dominica", 2, () => {
  rect(0, 0, 1, 1, "#006b3f");
  cross("#fcd116", 0.1); cross(BLACK, 0.066); cross(WHITE, 0.033);
  circle(0.5, 0.5, 0.25, "#d41c30");
  for (let i = 0; i < 10; i++) { const a = (i * 36 - 90) * Math.PI / 180; star(0.5 + Math.cos(a) * 0.19 * H0 / W, 0.5 + Math.sin(a) * 0.19, 0.035, "#00a651"); }
});
def("dominicanRepublic", "Dominican Republic", 1.6, () => {
  rect(0, 0, 1, 1, WHITE);
  rect(0, 0, 0.44, 0.42, "#002d62"); rect(0.56, 0.58, 1, 1, "#002d62"); rect(0.56, 0, 1, 0.42, "#ce1126"); rect(0, 0.58, 0.44, 1, "#ce1126");
});
def("ecuador", "Ecuador", 2, () => { hs(["#ffdd00", "#034ea2", "#ed1c24"], [2, 1, 1]); circle(0.5, 0.45, 0.13, "#6a3f1f"); });
def("egypt", "Egypt", 1.5, () => { hs(["#ce1126", WHITE, BLACK]); poly([[0.46, 0.4], [0.54, 0.4], [0.55, 0.55], [0.5, 0.6], [0.45, 0.55]], "#c09300"); });
def("elSalvador", "El Salvador", 1.79, () => { hs(["#0f47af", WHITE, "#0f47af"]); ring(0.5, 0.5, 0.1, "#ffcc00", 0.02); });
def("equatorialGuinea", "Equatorial Guinea", 1.5, () => { hs(["#3e9a00", WHITE, "#e32118"]); tri(0.2, "#0073ce"); });
def("eritrea", "Eritrea", 2, () => { poly([[0, 0], [1, 0], [1, 0.5], [0, 0]], "#12ad2b"); poly([[0, 1], [1, 1], [1, 0.5]], "#4189dd"); poly([[0, 0], [1, 0.5], [0, 1]], "#ea0437"); ring(0.25, 0.5, 0.17, "#ffc726", 0.04); });
def("estonia", "Estonia", 11 / 7, () => hs(["#0072ce", BLACK, WHITE]));
def("eswatini", "Eswatini", 1.5, () => { hs(["#3e5eb9", "#ffd900", "#b10c0c", "#ffd900", "#3e5eb9"], [3, 1, 8, 1, 3]); poly([[0.28, 0.5], [0.5, 0.32], [0.72, 0.5], [0.5, 0.68]], WHITE); poly([[0.5, 0.32], [0.72, 0.5], [0.5, 0.68]], BLACK); });
def("ethiopia", "Ethiopia", 2, () => { hs(["#078930", "#fcdd09", "#da121a"]); circle(0.5, 0.5, 0.21, "#0f47af"); star(0.5, 0.5, 0.16, "#fcdd09"); });
def("fiji", "Fiji", 2, () => { rect(0, 0, 1, 1, "#68bfe5"); unionJack(0, 0, 0.5, 0.5); rect(0.68, 0.3, 0.82, 0.7, WHITE); rect(0.68, 0.3, 0.82, 0.4, "#ce1126"); });
def("finland", "Finland", 18 / 11, () => { rect(0, 0, 1, 1, WHITE); cross("#002f6c", 3 / 11, 6.5 / 18); });
def("france", "France", 1.5, () => vs(["#002395", WHITE, "#ed2939"]));
def("gabon", "Gabon", 4 / 3, () => hs(["#009e60", "#fcd116", "#3a75c4"]));
def("gambia", "Gambia", 1.5, () => hs(["#ce1126", WHITE, "#0c1c8c", WHITE, "#3a7728"], [6, 1, 4, 1, 6]));
def("georgia", "Georgia", 1.5, () => {
  rect(0, 0, 1, 1, WHITE); cross("#ff0000", 0.2);
  for (const [u, v] of [[0.2, 0.2], [0.8, 0.2], [0.2, 0.8], [0.8, 0.8]]) { rect(u - 0.012, v - 0.1, u + 0.012, v + 0.1, "#ff0000"); rect(u - 0.066, v - 0.018, u + 0.066, v + 0.018, "#ff0000"); }
});
def("germany", "Germany", 5 / 3, () => hs([BLACK, "#dd0000", "#ffce00"]));
def("ghana", "Ghana", 1.5, () => { hs(["#ce1126", "#fcd116", "#006b3f"]); star(0.5, 0.5, 0.15, BLACK); });
def("greece", "Greece", 1.5, () => {
  hs(["#0d5eaf", WHITE, "#0d5eaf", WHITE, "#0d5eaf", WHITE, "#0d5eaf", WHITE, "#0d5eaf"]);
  rect(0, 0, 0.37, 5 / 9, "#0d5eaf"); rect(0.37 / 2 - 0.074 / 2, 0, 0.37 / 2 + 0.074 / 2, 5 / 9, WHITE); rect(0, 2 / 9, 0.37, 3 / 9, WHITE);
});
def("grenada", "Grenada", 5 / 3, () => {
  rect(0, 0, 1, 1, "#ce1126");
  const m = 1 / 7, mu = m * H0 / W;
  poly([[mu, m], [1 - mu, m], [0.5, 0.5]], "#fcd116"); poly([[mu, 1 - m], [1 - mu, 1 - m], [0.5, 0.5]], "#fcd116");
  poly([[mu, m], [0.5, 0.5], [mu, 1 - m]], "#007a5e"); poly([[1 - mu, m], [0.5, 0.5], [1 - mu, 1 - m]], "#007a5e");
  circle(0.5, 0.5, 0.11, "#ce1126"); star(0.5, 0.5, 0.08, "#fcd116");
  for (const u of [0.3, 0.5, 0.7]) { star(u, m / 2, 0.05, "#fcd116"); star(u, 1 - m / 2, 0.05, "#fcd116"); }
});
def("guatemala", "Guatemala", 1.6, () => { vs(["#4997d0", WHITE, "#4997d0"]); ring(0.5, 0.5, 0.12, "#6c9c3a", 0.03); });
def("guinea", "Guinea", 1.5, () => vs(["#ce1126", "#fcd116", "#009460"]));
def("guineaBissau", "Guinea-Bissau", 2, () => { hs(["#fcd116", "#009e49"], null, 1 / 3, 1); rect(0, 0, 1 / 3, 1, "#ce1126"); star(1 / 6, 0.5, 0.17, BLACK); });
def("guyana", "Guyana", 5 / 3, () => { rect(0, 0, 1, 1, "#009e49"); poly([[0, 0], [1, 0.5], [0, 1]], WHITE); poly([[0, 0.03], [0.95, 0.5], [0, 0.97]], "#fcd116"); poly([[0, 0], [0.5, 0.5], [0, 1]], BLACK); poly([[0, 0.05], [0.45, 0.5], [0, 0.95]], "#ce1126"); });
def("haiti", "Haiti", 5 / 3, () => { hs(["#00209f", "#d21034"]); rect(0.4, 0.36, 0.6, 0.64, WHITE); circle(0.5, 0.5, 0.08, "#016a16"); });
def("honduras", "Honduras", 2, () => { hs(["#0073cf", WHITE, "#0073cf"]); for (const [u, v] of [[0.5, 0.5], [0.4, 0.42], [0.4, 0.58], [0.6, 0.42], [0.6, 0.58]]) star(u, v, 0.05, "#0073cf"); });
def("hungary", "Hungary", 2, () => hs(["#ce2939", WHITE, "#477050"]));
def("iceland", "Iceland", 25 / 18, () => { rect(0, 0, 1, 1, "#02529c"); cross(WHITE, 4 / 18, 9 / 25); cross("#dc1e35", 2 / 18, 9 / 25); });
def("india", "India", 1.5, () => { hs(["#ff9933", WHITE, "#138808"]); ring(0.5, 0.5, 0.13, "#000080", 0.02); circle(0.5, 0.5, 0.03, "#000080"); star(0.5, 0.5, 0.12, "#000080", 24, 90, 0.15); circle(0.5, 0.5, 0.09, WHITE); circle(0.5, 0.5, 0.03, "#000080"); });
def("indonesia", "Indonesia", 1.5, () => hs(["#ce1126", WHITE]));
def("iran", "Iran", 7 / 4, () => { hs(["#239f40", WHITE, "#da0000"]); circle(0.5, 0.5, 0.1, "#da0000"); circle(0.5, 0.5, 0.06, WHITE); });
def("iraq", "Iraq", 1.5, () => { hs(["#ce1126", WHITE, BLACK]); for (const u of [0.38, 0.47, 0.56, 0.62]) rect(u, 0.42, u + 0.03, 0.58, "#007a3d"); });
def("ireland", "Ireland", 2, () => vs(["#169b62", WHITE, "#ff883e"]));
def("israel", "Israel", 11 / 8, () => {
  rect(0, 0, 1, 1, WHITE); rect(0, 0.1, 1, 0.25, "#0038b8"); rect(0, 0.75, 1, 0.9, "#0038b8");
  const r = 0.2 * H0, cx = W / 2, cy = H0 / 2;
  for (const s of [1, -1]) out.push(`{type: polygon, points: [[0, ${f(s > 0 ? 0 : 1.5 * r)}], [${f(Math.sqrt(3) * r)}, ${f(s > 0 ? 0 : 1.5 * r)}], [${f(Math.sqrt(3) * r / 2)}, ${f(s > 0 ? 1.5 * r : 0)}]], size: [${f(Math.sqrt(3) * r)}, ${f(1.5 * r)}], at: "(${f(X(cx))};${f(Y(cy) + (s > 0 ? 0.25 * r : -0.25 * r))})", anchor: c, fill: none, stroke: {width: ${f(0.035 * H0)}, color: "#0038b8"}}`);
});
def("italy", "Italy", 1.5, () => vs(["#009246", WHITE, "#ce2b37"]));
def("jamaica", "Jamaica", 2, () => { poly([[0, 0], [1, 0], [0.5, 0.5]], "#009b3a"); poly([[0, 1], [1, 1], [0.5, 0.5]], "#009b3a"); poly([[0, 0], [0.5, 0.5], [0, 1]], BLACK); poly([[1, 0], [0.5, 0.5], [1, 1]], BLACK); band([0, 0], [1, 1], 0.15, "#fed100"); band([0, 1], [1, 0], 0.15, "#fed100"); });
def("japan", "Japan", 1.5, () => { rect(0, 0, 1, 1, WHITE); circle(0.5, 0.5, 0.3, "#bc002d"); });
def("jordan", "Jordan", 2, () => { hs([BLACK, WHITE, "#007a3d"]); tri(0.5, "#ce1126"); star(0.17, 0.5, 0.09, WHITE, 7); });
def("kazakhstan", "Kazakhstan", 2, () => { rect(0, 0, 1, 1, "#00afca"); star(0.5, 0.45, 0.25, "#fec50c", 32, 90, 0.75); circle(0.5, 0.45, 0.15, "#fec50c"); rect(0.03, 0, 0.08, 1, "#fec50c"); });
def("kenya", "Kenya", 1.5, () => { hs([BLACK, WHITE, "#bb0000", WHITE, "#006600"], [6, 1, 6, 1, 6]); poly([[0.5, 0.15], [0.56, 0.5], [0.5, 0.85], [0.44, 0.5]], "#bb0000"); });
def("kiribati", "Kiribati", 2, () => {
  rect(0, 0, 1, 0.5, "#ce1126"); star(0.5, 0.5, 0.25, "#fcd116", 17, 90, 0.6); circle(0.5, 0.5, 0.12, "#fcd116");
  hs(["#003f87", WHITE, "#003f87", WHITE, "#003f87", WHITE], null, 0, 1, 0.5, 1);
});
def("northKorea", "North Korea", 2, () => { hs(["#024fa2", WHITE, "#ed1c27", WHITE, "#024fa2"], [6, 1, 17, 1, 6]); circle(0.35, 0.5, 0.21, WHITE); star(0.35, 0.5, 0.2, "#ed1c27"); });
def("southKorea", "South Korea", 1.5, () => {
  rect(0, 0, 1, 1, WHITE); circle(0.5, 0.5, 0.25, "#cd2e3a");
  polyP(Array.from({ length: 33 }, (_, i) => { const a = Math.PI * i / 32; return [W / 2 + Math.cos(a) * 0.25 * H0, H0 / 2 + Math.sin(a) * 0.25 * H0]; }), "#0047a0");
  circle(0.5 - 0.125 * H0 / W, 0.5, 0.125, "#cd2e3a"); circle(0.5 + 0.125 * H0 / W, 0.5, 0.125, "#0047a0");
  for (const [p, q] of [[[0.15, 0.15], [0.27, 0.3]], [[0.85, 0.15], [0.73, 0.3]], [[0.15, 0.85], [0.27, 0.7]], [[0.85, 0.85], [0.73, 0.7]]]) band(p, q, 0.1, BLACK, [Math.min(p[0], q[0]) * W, Math.min(p[1], q[1]) * H0, Math.max(p[0], q[0]) * W, Math.max(p[1], q[1]) * H0]);
});
def("kosovo", "Kosovo", 1.4, () => {
  rect(0, 0, 1, 1, "#244aa5"); poly([[0.38, 0.4], [0.5, 0.33], [0.62, 0.38], [0.64, 0.52], [0.58, 0.7], [0.45, 0.72], [0.36, 0.58]], "#d0a650");
  for (let i = 0; i < 6; i++) star(0.33 + i * 0.068, 0.24 - Math.sin((i + 0.5) / 6 * Math.PI) * 0.06, 0.04, WHITE);
});
def("kuwait", "Kuwait", 2, () => { hs(["#007a3d", WHITE, "#ce1126"]); poly([[0, 0], [0.25, 1 / 3], [0.25, 2 / 3], [0, 1]], BLACK); });
def("kyrgyzstan", "Kyrgyzstan", 5 / 3, () => { rect(0, 0, 1, 1, "#e8112d"); star(0.5, 0.5, 0.3, "#ffef00", 40, 90, 0.6); circle(0.5, 0.5, 0.17, "#ffef00"); ring(0.5, 0.5, 0.12, "#e8112d", 0.025); });
def("laos", "Laos", 1.5, () => { hs(["#ce1126", "#002868", "#ce1126"], [1, 2, 1]); circle(0.5, 0.5, 0.2, WHITE); });
def("latvia", "Latvia", 2, () => hs(["#9e3039", WHITE, "#9e3039"], [2, 1, 2]));
def("lebanon", "Lebanon", 1.5, () => { hs(["#ed1c24", WHITE, "#ed1c24"], [1, 2, 1]); poly([[0.5, 0.28], [0.62, 0.66], [0.38, 0.66]], "#00a651"); rect(0.48, 0.66, 0.52, 0.72, "#00a651"); });
def("lesotho", "Lesotho", 1.5, () => { hs(["#00209f", WHITE, "#009543"], [3, 4, 3]); poly([[0.5, 0.33], [0.6, 0.6], [0.4, 0.6]], BLACK); });
def("liberia", "Liberia", 19 / 10, () => {
  hs(Array.from({ length: 11 }, (_, i) => (i % 2 ? WHITE : "#bf0a30")));
  rect(0, 0, 5 / 11 * 10 / 19, 5 / 11, "#002868"); star(5 / 22 * 10 / 19, 5 / 22, 0.13, WHITE);
});
def("libya", "Libya", 2, () => { hs(["#e70013", BLACK, "#239e46"], [1, 2, 1]); crescent(0.48, 0.5, 0.12, WHITE, BLACK, 0.03, 0.1); star(0.54, 0.5, 0.055, WHITE); });
def("liechtenstein", "Liechtenstein", 5 / 3, () => { hs(["#002b7f", "#ce1126"]); poly([[0.15, 0.32], [0.2, 0.15], [0.25, 0.22], [0.3, 0.15], [0.35, 0.32]], "#ffd83d"); });
def("lithuania", "Lithuania", 5 / 3, () => hs(["#fdb913", "#006a44", "#c1272d"]));
def("luxembourg", "Luxembourg", 5 / 3, () => hs(["#ed2939", WHITE, "#00a1de"]));
def("madagascar", "Madagascar", 1.5, () => { hs(["#fc3d32", "#007e3a"], null, 1 / 3, 1); rect(0, 0, 1 / 3, 1, WHITE); });
def("malawi", "Malawi", 1.5, () => { hs([BLACK, "#ce1126", "#339e35"]); star(0.5, 1 / 3, 0.23, "#ce1126", 31, 90, 0.65); rect(0, 1 / 3, 1, 2 / 3, "#ce1126"); circle(0.5, 1 / 3, 0.12, "#ce1126"); rect(0, 1 / 3, 1, 2 / 3, "#ce1126"); });
def("malaysia", "Malaysia", 2, () => {
  hs(Array.from({ length: 14 }, (_, i) => (i % 2 ? WHITE : "#cc0001")));
  rect(0, 0, 0.5, 8 / 14, "#010066"); crescent(0.2, 4 / 14, 0.2, "#ffcc00", "#010066", 0.05, 0.17); star(0.33, 4 / 14, 0.14, "#ffcc00", 14, 90, 0.4);
});
def("maldives", "Maldives", 1.5, () => { rect(0, 0, 1, 1, "#d21034"); rect(0.17, 0.25, 0.83, 0.75, "#007e3a"); crescent(0.52, 0.5, 0.17, WHITE, "#007e3a", 0.06, 0.15); });
def("mali", "Mali", 1.5, () => vs(["#14b53a", "#fcd116", "#ce1126"]));
def("malta", "Malta", 1.5, () => { vs([WHITE, "#cf142b"]); rect(0.1, 0.1, 0.2, 0.25, "#9a9a9a"); rect(0.13, 0.06, 0.17, 0.29, "#9a9a9a"); rect(0.07, 0.15, 0.23, 0.2, "#9a9a9a"); });
def("marshallIslands", "Marshall Islands", 19 / 10, () => { rect(0, 0, 1, 1, "#003893"); poly([[0, 1], [1, 0], [1, 0.12], [0, 1]], "#dd7500"); poly([[0, 1], [1, 0.12], [1, 0.24]], WHITE); star(0.2, 0.27, 0.17, WHITE, 24, 90, 0.45); });
def("mauritania", "Mauritania", 1.5, () => { hs(["#d01c1f", "#00a95c", "#d01c1f"], [1, 4, 1]); crescent(0.5, 0.45, 0.22, "#ffd700", "#00a95c", 0, 0.22, -0.1); star(0.5, 0.36, 0.08, "#ffd700"); });
def("mauritius", "Mauritius", 1.5, () => hs(["#ea2839", "#1a206d", "#ffd500", "#00a551"]));
def("mexico", "Mexico", 7 / 4, () => { vs(["#006847", WHITE, "#ce1126"]); circle(0.5, 0.5, 0.14, "#8c5a2b"); ring(0.5, 0.5, 0.17, "#006847", 0.02); });
def("micronesia", "Micronesia", 19 / 10, () => { rect(0, 0, 1, 1, "#75b2dd"); for (const [u, v] of [[0.5, 0.25], [0.5, 0.75], [0.37, 0.5], [0.63, 0.5]]) star(u, v, 0.09, WHITE); });
def("moldova", "Moldova", 2, () => { vs(["#0046ae", "#ffd200", "#cc092f"]); poly([[0.45, 0.35], [0.55, 0.35], [0.55, 0.6], [0.5, 0.68], [0.45, 0.6]], "#b07e00"); });
def("monaco", "Monaco", 5 / 4, () => hs(["#ce1126", WHITE]));
def("mongolia", "Mongolia", 2, () => { vs(["#c4272f", "#015197", "#c4272f"]); circle(1 / 6, 0.33, 0.06, "#f9cf02"); rect(1 / 6 - 0.04, 0.42, 1 / 6 + 0.04, 0.8, "#f9cf02"); });
def("montenegro", "Montenegro", 2, () => { rect(0, 0, 1, 1, "#d3ae3b"); rect(0.025, 0.05, 0.975, 0.95, "#c40308"); circle(0.5, 0.5, 0.2, "#d3ae3b"); });
def("morocco", "Morocco", 1.5, () => { rect(0, 0, 1, 1, "#c1272d"); out.push(`{type: star, sides: 5, inner: 0.382, size: [${f(0.5 * H0)}, ${f(0.5 * H0)}], at: "(0;0)", fill: none, stroke: {width: ${f(0.03 * H0)}, color: "#006233"}}`); });
def("mozambique", "Mozambique", 1.5, () => { hs(["#009a44", WHITE, BLACK, WHITE, "#fce100"], [6, 1, 6, 1, 6]); tri(0.45, "#d21034"); star(0.15, 0.5, 0.12, "#fce100"); });
def("myanmar", "Myanmar", 1.5, () => { hs(["#fecb00", "#34b233", "#ea2839"]); star(0.5, 0.55, 0.37, WHITE); });
def("namibia", "Namibia", 1.5, () => { poly([[0, 0], [1, 0], [0, 1]], "#003580"); poly([[1, 0], [1, 1], [0, 1]], "#009543"); band([0, 1], [1, 0], 0.3, WHITE); band([0, 1], [1, 0], 0.22, "#d21034"); star(0.18, 0.25, 0.15, "#ffce00", 12, 90, 0.6); });
def("nauru", "Nauru", 2, () => { rect(0, 0, 1, 1, "#002b7f"); rect(0, 11 / 24, 1, 13 / 24, "#ffc61e"); star(0.25, 0.72, 0.12, WHITE, 12, 90, 0.45); });
def("nepal", "Nepal", 0.82, () => {
  polyP([[0, 0], [W, 0.56 * H0], [0.3 * W, 0.56 * H0], [W, H0], [0, H0]], "#003893");
  polyP([[0.04 * W, 0.06 * H0], [0.87 * W, 0.53 * H0], [0.2 * W, 0.53 * H0], [0.87 * W, 0.96 * H0], [0.04 * W, 0.96 * H0]], "#dc143c");
  star(0.28, 0.36, 0.08, WHITE, 12, 90, 0.6); star(0.3, 0.75, 0.11, WHITE, 12, 90, 0.6);
});
def("netherlands", "Netherlands", 1.5, () => hs(["#ae1c28", WHITE, "#21468b"]));
def("newZealand", "New Zealand", 2, () => {
  rect(0, 0, 1, 1, "#012169"); unionJack(0, 0, 0.5, 0.5);
  for (const [u, v, r] of [[0.75, 0.82, 0.08], [0.66, 0.42, 0.07], [0.75, 0.18, 0.065], [0.85, 0.37, 0.065]]) { star(u, v, r, WHITE); star(u, v, r * 0.75, "#c8102e"); }
});
def("nicaragua", "Nicaragua", 5 / 3, () => { hs(["#0067c6", WHITE, "#0067c6"]); poly([[0.5, 0.38], [0.57, 0.6], [0.43, 0.6]], "#c8a400"); });
def("niger", "Niger", 7 / 6, () => { hs(["#e05206", WHITE, "#0db02b"]); circle(0.5, 0.5, 0.13, "#e05206"); });
def("nigeria", "Nigeria", 2, () => vs(["#008751", WHITE, "#008751"]));
def("northMacedonia", "North Macedonia", 2, () => {
  rect(0, 0, 1, 1, "#ce2028");
  for (const [p, q] of [[[0, 0], [0.5, 0.5]], [[1, 0], [0.5, 0.5]], [[0, 1], [0.5, 0.5]], [[1, 1], [0.5, 0.5]]]) { const s = 0.06; poly([[p[0] - s * (p[1] ? 1 : -1) * 0, p[1]], [p[0] + (p[0] ? -0.1 : 0.1), p[1]], q], "#f9d616"); }
  for (const [p, q] of [[[0.5, 0], [0.5, 0.5]], [[0.5, 1], [0.5, 0.5]], [[0, 0.5], [0.5, 0.5]], [[1, 0.5], [0.5, 0.5]]]) poly(p[1] === 0.5 ? [[p[0], 0.4], [p[0], 0.6], q] : [[0.45, p[1]], [0.55, p[1]], q], "#f9d616");
  circle(0.5, 0.5, 0.15, "#ce2028"); circle(0.5, 0.5, 0.125, "#f9d616");
});
def("norway", "Norway", 11 / 8, () => { rect(0, 0, 1, 1, "#ba0c2f"); cross(WHITE, 4 / 16, 8 / 22); cross("#00205b", 2 / 16, 8 / 22); });
def("oman", "Oman", 2, () => { hs([WHITE, "#db161b", "#008000"]); rect(0, 0, 0.25, 1, "#db161b"); rect(0.06, 0.1, 0.19, 0.25, WHITE); });
def("pakistan", "Pakistan", 1.5, () => { rect(0, 0, 0.25, 1, WHITE); rect(0.25, 0, 1, 1, "#01411c"); crescent(0.62, 0.5, 0.3, WHITE, "#01411c", 0.06, 0.27, -0.04); star(0.72, 0.36, 0.1, WHITE, 5, 120); });
def("palau", "Palau", 8 / 5, () => { rect(0, 0, 1, 1, "#4aadd6"); circle(0.45, 0.5, 0.3, "#ffde00"); });
def("palestine", "Palestine", 2, () => { hs([BLACK, WHITE, "#009736"]); tri(1 / 3, "#ee2a35"); });
def("panama", "Panama", 1.5, () => { rect(0, 0, 0.5, 0.5, WHITE); rect(0.5, 0, 1, 0.5, "#d21034"); rect(0, 0.5, 0.5, 1, "#005293"); rect(0.5, 0.5, 1, 1, WHITE); star(0.25, 0.25, 0.1, "#005293"); star(0.75, 0.75, 0.1, "#d21034"); });
def("papuaNewGuinea", "Papua New Guinea", 4 / 3, () => {
  poly([[0, 0], [1, 0], [1, 1]], "#ce1126"); poly([[0, 0], [1, 1], [0, 1]], BLACK);
  for (const [u, v, r] of [[0.25, 0.42, 0.05], [0.18, 0.58, 0.05], [0.32, 0.6, 0.05], [0.25, 0.8, 0.05], [0.28, 0.67, 0.03]]) star(u, v, r, WHITE);
  poly([[0.55, 0.2], [0.85, 0.18], [0.7, 0.3], [0.8, 0.45], [0.6, 0.35]], "#fcd116");
});
def("paraguay", "Paraguay", 5 / 3, () => { hs(["#d52b1e", WHITE, "#0038a8"]); ring(0.5, 0.5, 0.12, "#0038a8", 0.02); star(0.5, 0.5, 0.05, "#fedf00"); });
def("peru", "Peru", 1.5, () => vs(["#d91023", WHITE, "#d91023"]));
def("philippines", "Philippines", 2, () => {
  hs(["#0038a8", "#ce1126"]); tri(0.433, WHITE);
  star(0.15, 0.5, 0.16, "#fcd116", 8, 90, 0.5); circle(0.15, 0.5, 0.07, "#fcd116");
  for (const [u, v] of [[0.05, 0.12], [0.05, 0.88], [0.37, 0.5]]) star(u, v, 0.045, "#fcd116");
});
def("poland", "Poland", 8 / 5, () => hs([WHITE, "#dc143c"]));
def("portugal", "Portugal", 1.5, () => { vs(["#006600", "#ff0000"], [2, 3]); circle(0.4, 0.5, 0.17, "#ffe000"); rect(0.36, 0.38, 0.44, 0.58, WHITE); rect(0.36, 0.38, 0.44, 0.58, "#ff0000"); rect(0.37, 0.4, 0.43, 0.56, WHITE); });
def("qatar", "Qatar", 28 / 11, () => {
  rect(0, 0, 1, 1, "#8a1538");
  const pts = [[0, 0], [0.3, 0]];
  for (let i = 0; i < 9; i++) { pts.push([0.38, (i + 0.5) / 9]); pts.push([0.3, (i + 1) / 9]); }
  pts.push([0, 1]); poly(pts, WHITE);
});
def("romania", "Romania", 1.5, () => vs(["#002b7f", "#fcd116", "#ce1126"]));
def("russia", "Russia", 1.5, () => hs([WHITE, "#0039a6", "#d52b1e"]));
def("rwanda", "Rwanda", 1.5, () => { hs(["#00a1de", "#fad201", "#20603d"], [2, 1, 1]); star(0.84, 0.25, 0.14, "#e5be01", 24, 90, 0.6); circle(0.84, 0.25, 0.07, "#00a1de"); circle(0.84, 0.25, 0.055, "#e5be01"); });
def("saintKittsAndNevis", "Saint Kitts and Nevis", 1.5, () => {
  poly([[0, 0], [1, 0], [0, 1]], "#009e49"); poly([[1, 0], [1, 1], [0, 1]], "#ce1126");
  band([0, 1], [1, 0], 0.42, "#fcd116"); band([0, 1], [1, 0], 0.3, BLACK);
  star(0.38, 0.6, 0.1, WHITE, 5, 110); star(0.62, 0.4, 0.1, WHITE, 5, 110);
});
def("saintLucia", "Saint Lucia", 2, () => { rect(0, 0, 1, 1, "#66ccff"); poly([[0.5, 0.12], [0.69, 0.9], [0.31, 0.9]], WHITE); poly([[0.5, 0.2], [0.66, 0.9], [0.34, 0.9]], BLACK); poly([[0.5, 0.5], [0.69, 0.9], [0.31, 0.9]], "#fcd116"); });
def("saintVincentAndTheGrenadines", "Saint Vincent and the Grenadines", 1.5, () => {
  vs(["#002674", "#fcd116", "#009e60"], [1, 2, 1]);
  for (const [u, v] of [[0.42, 0.4], [0.58, 0.4], [0.5, 0.62]]) poly([[u, v - 0.12], [u + 0.05, v], [u, v + 0.12], [u - 0.05, v]], "#009e60");
});
def("samoa", "Samoa", 2, () => { rect(0, 0, 1, 1, "#ce1126"); rect(0, 0, 0.5, 0.5, "#002b7f"); for (const [u, v, r] of [[0.25, 0.1, 0.06], [0.15, 0.25, 0.06], [0.33, 0.22, 0.05], [0.25, 0.4, 0.07], [0.29, 0.31, 0.03]]) star(u, v, r, WHITE); });
def("sanMarino", "San Marino", 4 / 3, () => { hs([WHITE, "#5eb6e4"]); poly([[0.42, 0.35], [0.58, 0.35], [0.58, 0.62], [0.5, 0.7], [0.42, 0.62]], "#f1bf31"); });
def("saoTomeAndPrincipe", "São Tomé and Príncipe", 2, () => { hs(["#12ad2b", "#ffce00", "#12ad2b"], [2, 3, 2]); tri(0.25, "#d21034"); star(0.5, 0.5, 0.12, BLACK); star(0.75, 0.5, 0.12, BLACK); });
def("saudiArabia", "Saudi Arabia", 1.5, () => { rect(0, 0, 1, 1, "#006c35"); for (let i = 0; i < 5; i++) rect(0.3 + i * 0.08, 0.3, 0.34 + i * 0.08, 0.5, WHITE); rect(0.28, 0.62, 0.72, 0.66, WHITE); rect(0.28, 0.6, 0.32, 0.68, WHITE); });
def("senegal", "Senegal", 1.5, () => { vs(["#00853f", "#fdef42", "#e31b23"]); star(0.5, 0.5, 0.15, "#00853f"); });
def("serbia", "Serbia", 1.5, () => { hs(["#c6363c", "#0c4076", WHITE]); poly([[0.28, 0.3], [0.4, 0.3], [0.4, 0.6], [0.34, 0.68], [0.28, 0.6]], "#c6363c"); });
def("seychelles", "Seychelles", 2, () => {
  polyP([[0, H0], [0, 0], [W / 3, 0]], "#003f87"); polyP([[0, H0], [W / 3, 0], [2 * W / 3, 0]], "#fcd856");
  polyP([[0, H0], [2 * W / 3, 0], [W, 0], [W, H0 / 3]], "#d62828"); polyP([[0, H0], [W, H0 / 3], [W, 2 * H0 / 3]], WHITE); polyP([[0, H0], [W, 2 * H0 / 3], [W, H0]], "#007a3d");
});
def("sierraLeone", "Sierra Leone", 1.5, () => hs(["#1eb53a", WHITE, "#0072c6"]));
def("singapore", "Singapore", 1.5, () => {
  hs(["#ef3340", WHITE]); crescent(0.18, 0.25, 0.15, WHITE, "#ef3340", 0.05, 0.14);
  for (let i = 0; i < 5; i++) { const a = (i * 72 - 90) * Math.PI / 180; star(0.27 + Math.cos(a) * 0.075 * H0 / W, 0.25 + Math.sin(a) * 0.075, 0.035, WHITE); }
});
def("slovakia", "Slovakia", 1.5, () => {
  hs([WHITE, "#0b4ea2", "#ee1c25"]);
  poly([[0.18, 0.22], [0.42, 0.22], [0.42, 0.62], [0.3, 0.8], [0.18, 0.62]], WHITE); poly([[0.19, 0.24], [0.41, 0.24], [0.41, 0.61], [0.3, 0.77], [0.19, 0.61]], "#ee1c25");
  rect(0.29, 0.3, 0.31, 0.66, WHITE); rect(0.24, 0.38, 0.36, 0.42, WHITE); rect(0.26, 0.48, 0.34, 0.52, WHITE);
});
def("slovenia", "Slovenia", 2, () => { hs([WHITE, "#005da4", "#ed1c24"]); poly([[0.2, 0.2], [0.33, 0.2], [0.33, 0.48], [0.265, 0.58], [0.2, 0.48]], "#005da4"); poly([[0.21, 0.42], [0.24, 0.34], [0.265, 0.38], [0.29, 0.34], [0.32, 0.42]], WHITE); });
def("solomonIslands", "Solomon Islands", 2, () => {
  poly([[0, 0], [1, 0], [0, 1]], "#0051ba"); poly([[1, 0], [1, 1], [0, 1]], "#215b33"); band([0, 1], [1, 0], 0.08, "#fcd116");
  for (const [u, v] of [[0.08, 0.15], [0.26, 0.15], [0.17, 0.28], [0.08, 0.41], [0.26, 0.41]]) star(u, v, 0.06, WHITE);
});
def("somalia", "Somalia", 1.5, () => { rect(0, 0, 1, 1, "#4189dd"); star(0.5, 0.5, 0.2, WHITE); });
def("southAfrica", "South Africa", 1.5, () => {
  rect(0, 0, 1, 0.5, "#e03c31"); rect(0, 0.5, 1, 1, "#001489");
  polyP([[0, 0], [W / 3, H0 / 2 - H0 / 10], [W, H0 / 2 - H0 / 10], [W, H0 / 2 + H0 / 10], [W / 3, H0 / 2 + H0 / 10], [0, H0]], WHITE);
  polyP([[0, H0 * 0.07], [W / 3 + 4, H0 * 0.43], [W, H0 * 0.43], [W, H0 * 0.57], [W / 3 + 4, H0 * 0.57], [0, H0 * 0.93]], "#007749");
  polyP([[0, H0 * 0.17], [W * 0.27, H0 / 2], [0, H0 * 0.83]], "#ffb81c"); polyP([[0, H0 * 0.25], [W * 0.21, H0 / 2], [0, H0 * 0.75]], BLACK);
});
def("southSudan", "South Sudan", 2, () => { hs([BLACK, WHITE, "#da121a", WHITE, "#078930"], [6, 1, 6, 1, 6]); tri(0.43, "#0f47af"); star(0.14, 0.5, 0.13, "#fcdd09"); });
def("spain", "Spain", 1.5, () => { hs(["#aa151b", "#f1bf00", "#aa151b"], [1, 2, 1]); poly([[0.28, 0.38], [0.38, 0.38], [0.38, 0.58], [0.33, 0.63], [0.28, 0.58]], "#aa151b"); });
def("sriLanka", "Sri Lanka", 2, () => { rect(0, 0, 1, 1, "#ffb700"); rect(0.03, 0.06, 0.13, 0.94, "#005f56"); rect(0.13, 0.06, 0.23, 0.94, "#eb7400"); rect(0.26, 0.06, 0.97, 0.94, "#8d153a"); poly([[0.45, 0.3], [0.75, 0.3], [0.8, 0.5], [0.7, 0.7], [0.5, 0.7], [0.42, 0.5]], "#ffb700"); });
def("sudan", "Sudan", 2, () => { hs(["#d21034", WHITE, BLACK]); tri(1 / 3, "#007229"); });
def("suriname", "Suriname", 1.5, () => { hs(["#377e3f", WHITE, "#b40a2d", WHITE, "#377e3f"], [2, 1, 4, 1, 2]); star(0.5, 0.5, 0.15, "#ecc81d"); });
def("sweden", "Sweden", 1.6, () => { rect(0, 0, 1, 1, "#006aa7"); cross("#fecc00", 2 / 10, 6 / 16); });
def("switzerland", "Switzerland", 1, () => { rect(0, 0, 1, 1, "#da291c"); rect(0.2, 0.4, 0.8, 0.6, WHITE); rect(0.4, 0.2, 0.6, 0.8, WHITE); });
def("syria", "Syria", 1.5, () => { hs(["#ce1126", WHITE, BLACK]); star(1 / 3, 0.5, 0.1, "#007a3d"); star(2 / 3, 0.5, 0.1, "#007a3d"); });
def("taiwan", "Taiwan", 1.5, () => { rect(0, 0, 1, 1, "#fe0000"); rect(0, 0, 0.5, 0.5, "#000095"); star(0.25, 0.25, 0.19, WHITE, 12, 90, 0.55); circle(0.25, 0.25, 0.1, "#000095"); circle(0.25, 0.25, 0.085, WHITE); });
def("tajikistan", "Tajikistan", 2, () => { hs(["#cc0000", WHITE, "#006600"], [2, 3, 2]); poly([[0.45, 0.55], [0.47, 0.45], [0.5, 0.5], [0.53, 0.45], [0.55, 0.55]], "#f8c300"); for (let i = 0; i < 7; i++) { const a = (180 + i * 30) * Math.PI / 180; star(0.5 + Math.cos(a) * 0.17 * H0 / W, 0.45 + Math.sin(a) * 0.17, 0.03, "#f8c300"); } });
def("tanzania", "Tanzania", 1.5, () => { poly([[0, 0], [1, 0], [0, 1]], "#1eb53a"); poly([[1, 0], [1, 1], [0, 1]], "#00a3dd"); band([0, 1], [1, 0], 0.4, "#fcd116"); band([0, 1], [1, 0], 0.3, BLACK); });
def("thailand", "Thailand", 1.5, () => hs(["#a51931", WHITE, "#2d2a4a", WHITE, "#a51931"], [1, 1, 2, 1, 1]));
def("timorLeste", "Timor-Leste", 2, () => { rect(0, 0, 1, 1, "#dc241f"); tri(0.5, "#ffc726"); tri(1 / 3, BLACK); star(0.11, 0.5, 0.15, WHITE, 5, 60); });
def("togo", "Togo", 1.618, () => { hs(["#006a4e", "#ffce00", "#006a4e", "#ffce00", "#006a4e"]); rect(0, 0, 0.6 / 1.618, 0.6, "#d21034"); star(0.3 / 1.618, 0.3, 0.17, WHITE); });
def("tonga", "Tonga", 2, () => { rect(0, 0, 1, 1, "#c10000"); rect(0, 0, 5 / 12, 0.5, WHITE); rect(5 / 24 - 0.035, 0.07, 5 / 24 + 0.035, 0.43, "#c10000"); rect(0.07, 0.18, 0.35, 0.32, "#c10000"); });
def("trinidadAndTobago", "Trinidad and Tobago", 5 / 3, () => { rect(0, 0, 1, 1, "#ce1126"); band([0, 0], [1, 1], 0.4, WHITE); band([0, 0], [1, 1], 0.3, BLACK); });
def("tunisia", "Tunisia", 1.5, () => { rect(0, 0, 1, 1, "#e70013"); circle(0.5, 0.5, 0.25, WHITE); crescent(0.5, 0.5, 0.19, "#e70013", WHITE, 0.05, 0.155); star(0.53, 0.5, 0.09, "#e70013", 5, 70); });
def("turkey", "Turkey", 1.5, () => { rect(0, 0, 1, 1, "#e30a17"); crescent(0.38, 0.5, 0.25, WHITE, "#e30a17", 0.0625, 0.2); star(0.53, 0.5, 0.125, WHITE, 5, 180); });
def("turkmenistan", "Turkmenistan", 1.5, () => {
  rect(0, 0, 1, 1, "#00843d"); rect(0.12, 0, 0.29, 1, "#d22630");
  for (let i = 0; i < 5; i++) poly([[0.205, 0.05 + i * 0.19], [0.27, 0.13 + i * 0.19], [0.205, 0.21 + i * 0.19], [0.14, 0.13 + i * 0.19]], "#ffa400");
  crescent(0.42, 0.22, 0.15, WHITE, "#00843d", 0.05, 0.13);
  for (const [u, v] of [[0.5, 0.1], [0.55, 0.18], [0.55, 0.28], [0.45, 0.14], [0.45, 0.3]]) star(u, v, 0.03, WHITE);
});
def("tuvalu", "Tuvalu", 2, () => { rect(0, 0, 1, 1, "#5b97b1"); unionJack(0, 0, 0.5, 0.5); for (const [u, v] of [[0.6, 0.8], [0.68, 0.65], [0.72, 0.88], [0.8, 0.5], [0.84, 0.7], [0.9, 0.3], [0.93, 0.15], [0.62, 0.55], [0.75, 0.3]]) star(u, v, 0.05, "#ffce00"); });
def("uganda", "Uganda", 1.5, () => { hs([BLACK, "#fcdc04", "#d90000", BLACK, "#fcdc04", "#d90000"]); circle(0.5, 0.5, 0.18, WHITE); poly([[0.47, 0.38], [0.55, 0.4], [0.52, 0.55], [0.55, 0.64], [0.46, 0.62], [0.49, 0.5]], "#9ca69c"); });
def("ukraine", "Ukraine", 1.5, () => hs(["#0057b7", "#ffd700"]));
def("unitedArabEmirates", "United Arab Emirates", 2, () => { hs(["#00732f", WHITE, BLACK]); rect(0, 0, 0.25, 1, "#ff0000"); });
def("unitedKingdom", "United Kingdom", 2, () => unionJack(0, 0, 1, 1));
def("unitedStates", "United States", 1.9, () => {
  hs(Array.from({ length: 13 }, (_, i) => (i % 2 ? WHITE : "#b22234")));
  const cw = 0.4, ch = 7 / 13;
  rect(0, 0, cw, ch, "#3c3b6e");
  for (let r = 0; r < 9; r++) for (let k = 0; k < (r % 2 ? 5 : 6); k++) star((r % 2 ? 2 * k + 2 : 2 * k + 1) * cw / 12, (r + 1) * ch / 10, 0.031, WHITE);
});
def("uruguay", "Uruguay", 1.5, () => {
  hs(Array.from({ length: 9 }, (_, i) => (i % 2 ? "#0038a8" : WHITE)));
  rect(0, 0, 0.37, 5 / 9, WHITE); star(0.185, 5 / 18, 0.2, "#fcd116", 16, 90, 0.55); circle(0.185, 5 / 18, 0.1, "#fcd116");
});
def("uzbekistan", "Uzbekistan", 2, () => {
  hs(["#0099b5", "#ce1126", WHITE, "#ce1126", "#1eb53a"], [10, 0.6, 9, 0.6, 10]);
  crescent(0.12, 0.17, 0.12, WHITE, "#0099b5", 0.04, 0.11);
  for (let r = 0; r < 3; r++) for (let k = 0; k < 3 + r; k++) star(0.37 - k * 0.055, 0.08 + r * 0.09, 0.025, WHITE);
});
def("vanuatu", "Vanuatu", 5 / 3, () => {
  hs(["#d21034", "#009543"]); band([0, 0], [0.4, 0.5], 0.12, BLACK); band([0, 1], [0.4, 0.5], 0.12, BLACK);
  rect(0.35, 0.44, 1, 0.56, BLACK); polyP([[0, 0], [0.43 * W, H0 / 2], [0, H0]], BLACK);
  band([0, 0.04], [0.4, 0.5], 0.06, "#fdce12", [0, 0, 0.41 * W, H0 / 2]); band([0, 0.96], [0.4, 0.5], 0.06, "#fdce12", [0, H0 / 2, 0.41 * W, H0]); rect(0.38, 0.47, 1, 0.53, "#fdce12");
  ring(0.15, 0.5, 0.12, "#fdce12", 0.03);
});
def("vaticanCity", "Vatican City", 1, () => { vs(["#ffe000", WHITE]); circle(0.75, 0.5, 0.12, "#ffe000"); });
def("venezuela", "Venezuela", 1.5, () => { hs(["#ffcc00", "#00247d", "#cf142b"]); for (let i = 0; i < 8; i++) { const a = (200 + i * 140 / 7) * Math.PI / 180; star(0.5 + Math.cos(a) * 0.22 * H0 / W, 0.62 + Math.sin(a) * 0.22, 0.035, WHITE); } });
def("vietnam", "Vietnam", 1.5, () => { rect(0, 0, 1, 1, "#da251d"); star(0.5, 0.5, 0.3, "#ffff00"); });
def("yemen", "Yemen", 1.5, () => hs(["#ce1126", WHITE, BLACK]));
def("zambia", "Zambia", 1.5, () => { rect(0, 0, 1, 1, "#198a00"); vs(["#de2010", BLACK, "#ef7d00"], null, 0.6, 1, 0.33, 1); poly([[0.82, 0.12], [0.94, 0.16], [0.88, 0.22]], "#ef7d00"); });
def("zimbabwe", "Zimbabwe", 2, () => {
  hs(["#319208", "#ffd200", "#de2010", BLACK, "#de2010", "#ffd200", "#319208"]);
  polyP([[0, 0], [0.43 * W * 0.8, H0 / 2], [0, H0]], BLACK); polyP([[0, 0.03 * H0], [0.33 * W, H0 / 2], [0, 0.97 * H0]], WHITE);
  star(0.12, 0.5, 0.15, "#de2010"); star(0.12, 0.5, 0.08, "#ffd200");
});

// the YAML of the library
const lines = [];
const p = (s) => lines.push(s);
p("# Generated by node lib/std/flags/gen.js, do not edit.");
p("#");
p("# flags: the national flags as rectangles, and the waving flag of the");
p("# library flag (included) to show them.");
p("#");
p("#   include: [std/flags]");
p("#   elements:");
p("#     - {type: flags:flag, params: {cloth: flags:germany}}");
p("#     - {type: flags:france, params: {h: 40}}");
p("#");
p("# The national flags are flat rectangles in their official ratios, of the");
p("# height h (default 60, the width follows the ratio). Coats of arms and");
p("# detailed emblems are simplified or omitted.");
p("name: std/flags");
p("version: v1.0.0");
p("# the flag of the library flag in the namespace of flags (flags:flag)");
p("include: [.: std/flag]");
p("vars:");
p("  # the names of the national flags by ISO 3166-1 alpha-2 code (Kosovo: XK):");
p("  # type: \"flags:${flagCodes['FR']}\"");
p("  flagCodes: {" + flags.map((x) => { if (!codes[x.name]) throw new Error("no code for " + x.name); return "\"" + codes[x.name] + "\": " + x.name; }).join(", ") + "}");
p("  # the ISO codes by the names of the flags");
p("  flagISO: {" + flags.map((x) => x.name + ": \"" + codes[x.name] + "\"").join(", ") + "}");
p("components:");
// the detailed flags of flag-icons by Panayiotis Lipiridis (MIT license, see
// README.md): the images svg/<iso>.svg beside piclib.yaml (4x3)
p(`  icon:
    description: "a detailed national flag (with coat of arms and emblem): the image svg/<code>.svg of flag-icons (MIT) of the library entry, drawn as paths (vector): it can wave (the cloth of flag)"
    params:
      code: {type: string, default: DE, description: "the country: ISO 3166-1 alpha-2 code (DE, FR, ..., Kosovo: XK) or the name of its flag (germany)"}
      h: {type: length, default: 60, description: "height (the width is 4/3 x h, or h if square)"}
      square: {type: bool, default: false, description: "square (h x h): the middle of the 4x3 image"}
      vector: {type: bool, default: true, description: "drawn as paths (it can wave), else as image (smaller SVG output)"}
    vars:
      iso: "\${has(flagCodes, upper(code)) ? lower(code) : lower(flagISO[code])}"
    elements:
      - type: image
        name: flag
        src: "svg/\${iso}.svg"
        size: ["\${square ? h : h * 4 / 3}", "\${h}"]
        fit: "\${square ? 'cover' : 'fill'}"
        vector: "\${vector}"
        at: (0;0)`);
for (const fl of flags) {
  W = H0 * fl.ratio;
  out = [];
  fl.draw();
  p(`  ${fl.name}:`);
  p(`    description: the flag of ${fl.title}`);
  const w = `\${h * ${f(fl.ratio)}}`;
  p(`    params: {h: {type: length, default: ${H0}, description: "height (the width follows the official ratio, ${f(fl.ratio)} x h)"}}`);
  p(`    outline: frame`);
  p(`    elements:`);
  p(`      - {name: frame, type: box, size: ["${w}", "\${h}"], at: (0;0), fill: none, stroke: none}`);
  p(`      - type: group`);
  p(`        at: (0;0)`);
  p(`        scale: "\${h / ${H0}}"`);
  p(`        elements:`);
  for (const e of out) p(`          - ${e}`);
  p(`      - {type: box, size: ["${w}", "\${h}"], at: (0;0), fill: none, stroke: {width: 0.5, color: "#0003"}}`);
}
require("fs").writeFileSync(require("path").join(__dirname, "piclib.yaml"), lines.join("\n") + "\n");
// the names for the documentation and the example
process.stdout.write(flags.map((x) => x.name).join(" ") + "\n");
