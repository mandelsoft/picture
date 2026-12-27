// Converts the flags of flag-icons (svg/*.svg, 4:3, MIT license, see
// svg/LICENSE) into components of the library flags/icons (icons.yaml):
// picture paths, which can be warped (the cloth of flag).
//
//   node lib/flags/svg2pic.js
//
// The SVG features of flag-icons are converted: paths (all commands,
// arcs as cubic curves), rects, circles, ellipses, lines, polygons, groups
// with transforms, use, markers (at the vertices), clip paths (convex: a
// polygon, else its convex hull) and the crop to the flag. Gradients are
// replaced by the average color of their stops. The names and titles of
// the flags are taken from flags.yaml (the codes of flagISO).
"use strict";
const fs = require("fs");
const path = require("path");

const W = 640, H = 480;

const f = (v) => {
  const s = (Math.round(v * 100) / 100).toString();
  return s === "-0" ? "0" : s;
};

// XML /////////////////////////////////////////////////////////////////////

function parseXML(s) {
  s = s.replace(/<!--[\s\S]*?-->/g, "").replace(/<\?[\s\S]*?\?>/g, "");
  const root = { tag: "#root", attrs: {}, children: [] };
  const stack = [root];
  const re = /<(\/?)([\w:-]+)((?:\s+[\w:-]+\s*=\s*(?:"[^"]*"|'[^']*'))*)\s*(\/?)>/g;
  let m;
  while ((m = re.exec(s))) {
    if (m[1]) {
      stack.pop();
      continue;
    }
    const el = { tag: m[2], attrs: {}, children: [] };
    for (const a of m[3].matchAll(/([\w:-]+)\s*=\s*(?:"([^"]*)"|'([^']*)')/g)) el.attrs[a[1]] = a[2] !== undefined ? a[2] : a[3];
    if (el.attrs.style) {
      for (const d of el.attrs.style.split(";")) {
        const i = d.indexOf(":");
        if (i > 0) el.attrs[d.slice(0, i).trim()] = d.slice(i + 1).trim();
      }
    }
    stack[stack.length - 1].children.push(el);
    if (!m[4]) stack.push(el);
  }
  return root.children[0];
}

function collectIDs(el, ids) {
  if (el.attrs.id) ids[el.attrs.id] = el;
  for (const c of el.children) collectIDs(c, ids);
  return ids;
}

// numbers and transforms //////////////////////////////////////////////////

const numRe = /[-+]?(?:\d*\.\d+|\d+\.?)(?:[eE][-+]?\d+)?/g;
const nums = (s) => (s || "").match(numRe)?.map(Number) || [];
const num = (s, d = 0) => (s === undefined ? d : parseFloat(s));

const I = [1, 0, 0, 1, 0, 0];
const mul = (m, n) => [
  m[0] * n[0] + m[2] * n[1], m[1] * n[0] + m[3] * n[1],
  m[0] * n[2] + m[2] * n[3], m[1] * n[2] + m[3] * n[3],
  m[0] * n[4] + m[2] * n[5] + m[4], m[1] * n[4] + m[3] * n[5] + m[5],
];
const apply = (m, [x, y]) => [m[0] * x + m[2] * y + m[4], m[1] * x + m[3] * y + m[5]];
const translate = (x, y) => [1, 0, 0, 1, x, y];
const scaleM = (x, y) => [x, 0, 0, y, 0, 0];

function parseTransform(s) {
  let m = I;
  for (const t of (s || "").matchAll(/(\w+)\s*\(([^)]*)\)/g)) {
    const a = nums(t[2]);
    let n = I;
    switch (t[1]) {
      case "matrix": n = a; break;
      case "translate": n = translate(a[0], a[1] || 0); break;
      case "scale": n = scaleM(a[0], a.length > 1 ? a[1] : a[0]); break;
      case "rotate": {
        const r = a[0] * Math.PI / 180, c = Math.cos(r), sn = Math.sin(r);
        n = [c, sn, -sn, c, 0, 0];
        if (a.length > 2) n = mul(translate(a[1], a[2]), mul(n, translate(-a[1], -a[2])));
        break;
      }
      case "skewX": n = [1, 0, Math.tan(a[0] * Math.PI / 180), 1, 0, 0]; break;
      case "skewY": n = [1, Math.tan(a[0] * Math.PI / 180), 0, 1, 0, 0]; break;
      default: throw new Error("unknown transform " + t[1]);
    }
    m = mul(m, n);
  }
  return m;
}

// path data ///////////////////////////////////////////////////////////////

// tokens of path data: commands, numbers, and the flags of arcs (single
// digits, also without separators)
function parsePath(d) {
  let i = 0;
  const sp = () => { while (i < d.length && /[\s,]/.test(d[i])) i++; };
  const number = () => {
    sp();
    numRe.lastIndex = i;
    const m = numRe.exec(d);
    if (!m || m.index !== i) throw new Error("number expected at " + i + ": " + d.slice(i, i + 20));
    i += m[0].length;
    return Number(m[0]);
  };
  const flag = () => { sp(); const c = d[i++]; if (c !== "0" && c !== "1") throw new Error("flag expected"); return c === "1"; };
  const more = () => { sp(); return i < d.length && /[-+.\d]/.test(d[i]); };
  const subs = [];
  let cur = [0, 0], start = [0, 0], sub = null, cmd = "", lastC = null, lastQ = null;
  const begin = (p) => { sub = { start: p, segs: [], closed: false }; subs.push(sub); start = p; };
  const seg = (s) => { if (!sub) begin(cur); sub.segs.push(s); cur = s.p; };
  while (true) {
    sp();
    if (i >= d.length) break;
    if (/[a-zA-Z]/.test(d[i])) cmd = d[i++];
    else if (!cmd) throw new Error("command expected");
    let rel, C;
    const pt = () => { const x = number(), y = number(); return rel ? [cur[0] + x, cur[1] + y] : [x, y]; };
    do {
      // further pairs after a move are lines (cmd l or L)
      rel = cmd === cmd.toLowerCase();
      C = cmd.toUpperCase();
      let nc = null, nq = null;
      switch (C) {
        case "M": {
          const p = pt();
          cur = p;
          begin(p);
          cmd = rel ? "l" : "L";
          break;
        }
        case "L": seg({ op: "L", p: pt() }); break;
        case "H": { const x = number(); seg({ op: "L", p: [rel ? cur[0] + x : x, cur[1]] }); break; }
        case "V": { const y = number(); seg({ op: "L", p: [cur[0], rel ? cur[1] + y : y] }); break; }
        case "C": { const c1 = pt(), c2 = pt(), p = pt(); seg({ op: "C", c1, c2, p }); nc = c2; break; }
        case "S": {
          const c1 = lastC ? [2 * cur[0] - lastC[0], 2 * cur[1] - lastC[1]] : cur;
          const c2 = pt(), p = pt();
          seg({ op: "C", c1, c2, p }); nc = c2; break;
        }
        case "Q": { const c = pt(), p = pt(); seg({ op: "Q", c, p }); nq = c; break; }
        case "T": {
          const c = lastQ ? [2 * cur[0] - lastQ[0], 2 * cur[1] - lastQ[1]] : cur;
          const p = pt();
          seg({ op: "Q", c, p }); nq = c; break;
        }
        case "A": {
          const rx = number(), ry = number(), rot = number(), large = flag(), sweep = flag();
          const p = pt();
          for (const s of arcToCubics(cur, rx, ry, rot, large, sweep, p)) seg(s);
          break;
        }
        case "Z":
          if (sub) {
            sub.closed = true;
            cur = start;
            sub = null;
          }
          break;
        default:
          throw new Error("unknown path command " + cmd);
      }
      lastC = nc;
      lastQ = nq;
      if (C === "Z") break;
    } while (more());
  }
  return subs;
}

// arcToCubics converts an elliptic arc (SVG endpoint parameters) into cubic
// curves of at most 90 degrees.
function arcToCubics(p0, rx, ry, rot, large, sweep, p) {
  if ((p0[0] === p[0] && p0[1] === p[1])) return [];
  rx = Math.abs(rx); ry = Math.abs(ry);
  if (rx === 0 || ry === 0) return [{ op: "L", p }];
  const phi = rot * Math.PI / 180, cp = Math.cos(phi), sp = Math.sin(phi);
  const dx = (p0[0] - p[0]) / 2, dy = (p0[1] - p[1]) / 2;
  const x1 = cp * dx + sp * dy, y1 = -sp * dx + cp * dy;
  const l = (x1 * x1) / (rx * rx) + (y1 * y1) / (ry * ry);
  if (l > 1) { rx *= Math.sqrt(l); ry *= Math.sqrt(l); }
  const num = rx * rx * ry * ry - rx * rx * y1 * y1 - ry * ry * x1 * x1;
  const den = rx * rx * y1 * y1 + ry * ry * x1 * x1;
  let k = Math.sqrt(Math.max(0, num / den));
  if (large === sweep) k = -k;
  const cx1 = k * rx * y1 / ry, cy1 = -k * ry * x1 / rx;
  const cx = cp * cx1 - sp * cy1 + (p0[0] + p[0]) / 2, cy = sp * cx1 + cp * cy1 + (p0[1] + p[1]) / 2;
  const ang = (ux, uy, vx, vy) => {
    const a = Math.atan2(ux * vy - uy * vx, ux * vx + uy * vy);
    return a;
  };
  const t1 = ang(1, 0, (x1 - cx1) / rx, (y1 - cy1) / ry);
  let dt = ang((x1 - cx1) / rx, (y1 - cy1) / ry, (-x1 - cx1) / rx, (-y1 - cy1) / ry);
  if (!sweep && dt > 0) dt -= 2 * Math.PI;
  if (sweep && dt < 0) dt += 2 * Math.PI;
  const n = Math.max(1, Math.ceil(Math.abs(dt) / (Math.PI / 2) - 1e-9));
  const h = dt / n, kk = 4 / 3 * Math.tan(h / 4);
  const at = (t) => [cx + rx * Math.cos(t) * cp - ry * Math.sin(t) * sp, cy + rx * Math.cos(t) * sp + ry * Math.sin(t) * cp];
  const der = (t) => [-rx * Math.sin(t) * cp - ry * Math.cos(t) * sp, -rx * Math.sin(t) * sp + ry * Math.cos(t) * cp];
  const res = [];
  for (let i = 0; i < n; i++) {
    const a = t1 + i * h, b = a + h;
    const pa = at(a), pb = i === n - 1 ? p : at(b), da = der(a), db = der(b);
    res.push({ op: "C", c1: [pa[0] + kk * da[0], pa[1] + kk * da[1]], c2: [pb[0] - kk * db[0], pb[1] - kk * db[1]], p: pb });
  }
  return res;
}

// the outlines of the basic shapes as subpaths
function ellipseSubs(cx, cy, rx, ry) {
  const k = 0.5522847498;
  const p = (x, y) => [cx + x, cy + y];
  return [{
    start: p(rx, 0), closed: true, segs: [
      { op: "C", c1: p(rx, k * ry), c2: p(k * rx, ry), p: p(0, ry) },
      { op: "C", c1: p(-k * rx, ry), c2: p(-rx, k * ry), p: p(-rx, 0) },
      { op: "C", c1: p(-rx, -k * ry), c2: p(-k * rx, -ry), p: p(0, -ry) },
      { op: "C", c1: p(k * rx, -ry), c2: p(rx, -k * ry), p: p(rx, 0) },
    ],
  }];
}

function rectSubs(a) {
  const x = num(a.x), y = num(a.y), w = num(a.width), h = num(a.height);
  let rx = a.rx !== undefined ? num(a.rx) : a.ry !== undefined ? num(a.ry) : 0;
  let ry = a.ry !== undefined ? num(a.ry) : rx;
  rx = Math.min(rx, w / 2); ry = Math.min(ry, h / 2);
  if (rx <= 0 || ry <= 0) {
    return [{ start: [x, y], closed: true, segs: [{ op: "L", p: [x + w, y] }, { op: "L", p: [x + w, y + h] }, { op: "L", p: [x, y + h] }] }];
  }
  const d = `M${x + rx} ${y}H${x + w - rx}A${rx} ${ry} 0 0 1 ${x + w} ${y + ry}V${y + h - ry}A${rx} ${ry} 0 0 1 ${x + w - rx} ${y + h}H${x + rx}A${rx} ${ry} 0 0 1 ${x} ${y + h - ry}V${y + ry}A${rx} ${ry} 0 0 1 ${x + rx} ${y}Z`;
  return parsePath(d);
}

function shapeSubs(el) {
  const a = el.attrs;
  switch (el.tag) {
    case "path": return parsePath(a.d || "");
    case "rect": return rectSubs(a);
    case "circle": return ellipseSubs(num(a.cx), num(a.cy), num(a.r), num(a.r));
    case "ellipse": return ellipseSubs(num(a.cx), num(a.cy), num(a.rx), num(a.ry));
    case "line": return [{ start: [num(a.x1), num(a.y1)], closed: false, segs: [{ op: "L", p: [num(a.x2), num(a.y2)] }] }];
    case "polygon":
    case "polyline": {
      const n = nums(a.points), pts = [];
      for (let i = 0; i + 1 < n.length; i += 2) pts.push([n[i], n[i + 1]]);
      if (pts.length < 2) return [];
      return [{ start: pts[0], closed: el.tag === "polygon", segs: pts.slice(1).map((p) => ({ op: "L", p })) }];
    }
  }
  return [];
}

const mapSub = (m, s) => ({
  start: apply(m, s.start), closed: s.closed,
  segs: s.segs.map((g) => g.op === "L" ? { op: "L", p: apply(m, g.p) }
    : g.op === "Q" ? { op: "Q", c: apply(m, g.c), p: apply(m, g.p) }
      : { op: "C", c1: apply(m, g.c1), c2: apply(m, g.c2), p: apply(m, g.p) }),
});

const subPoints = (s) => [s.start, ...s.segs.flatMap((g) => g.op === "L" ? [g.p] : g.op === "Q" ? [g.c, g.p] : [g.c1, g.c2, g.p])];

// flatten approximates a subpath by a polyline.
function flatten(s) {
  const pts = [s.start];
  let cur = s.start;
  for (const g of s.segs) {
    if (g.op === "L") {
      pts.push(g.p);
    } else {
      const ctl = g.op === "Q" ? [cur, g.c, g.p] : [cur, g.c1, g.c2, g.p];
      let len = 0;
      for (let i = 1; i < ctl.length; i++) len += Math.hypot(ctl[i][0] - ctl[i - 1][0], ctl[i][1] - ctl[i - 1][1]);
      const n = Math.max(4, Math.min(64, Math.ceil(len / 3)));
      for (let k = 1; k <= n; k++) {
        const t = k / n, u = 1 - t;
        pts.push(g.op === "Q"
          ? [u * u * cur[0] + 2 * u * t * g.c[0] + t * t * g.p[0], u * u * cur[1] + 2 * u * t * g.c[1] + t * t * g.p[1]]
          : [u * u * u * cur[0] + 3 * u * u * t * g.c1[0] + 3 * u * t * t * g.c2[0] + t * t * t * g.p[0],
            u * u * u * cur[1] + 3 * u * u * t * g.c1[1] + 3 * u * t * t * g.c2[1] + t * t * t * g.p[1]]);
      }
    }
    cur = g.p;
  }
  return pts;
}

// clipping by convex windows (counterclockwise or clockwise polygons)

function convexHull(pts) {
  const p = pts.slice().sort((a, b) => a[0] - b[0] || a[1] - b[1]);
  const cross = (o, a, b) => (a[0] - o[0]) * (b[1] - o[1]) - (a[1] - o[1]) * (b[0] - o[0]);
  const lo = [], up = [];
  for (const q of p) { while (lo.length >= 2 && cross(lo[lo.length - 2], lo[lo.length - 1], q) <= 0) lo.pop(); lo.push(q); }
  for (const q of p.reverse()) { while (up.length >= 2 && cross(up[up.length - 2], up[up.length - 1], q) <= 0) up.pop(); up.push(q); }
  return lo.slice(0, -1).concat(up.slice(0, -1));
}

// the edges of a convex window as half planes: inside(p) >= 0
function halfPlanes(win) {
  const hull = convexHull(win);
  const res = [];
  for (let i = 0; i < hull.length; i++) {
    const a = hull[i], b = hull[(i + 1) % hull.length];
    // counterclockwise hull (y down: the inside is right of the edge)
    res.push((p) => (b[0] - a[0]) * (p[1] - a[1]) - (b[1] - a[1]) * (p[0] - a[0]));
  }
  return res;
}

const eps = 0.01;
const inside = (planes, p) => planes.every((h) => h(p) >= -eps);

function clipPolygon(pts, planes) {
  for (const h of planes) {
    const out = [];
    for (let i = 0; i < pts.length; i++) {
      const a = pts[i], b = pts[(i + 1) % pts.length];
      const ha = h(a), hb = h(b);
      if (ha >= 0) out.push(a);
      if ((ha >= 0) !== (hb >= 0)) {
        const t = ha / (ha - hb);
        out.push([a[0] + t * (b[0] - a[0]), a[1] + t * (b[1] - a[1])]);
      }
    }
    pts = out;
    if (pts.length < 3) return [];
  }
  return pts;
}

function clipPolyline(pts, planes) {
  const runs = [];
  let run = null;
  for (let i = 0; i + 1 < pts.length; i++) {
    let a = pts[i], b = pts[i + 1], t0 = 0, t1 = 1, ok = true;
    for (const h of planes) {
      const ha = h(a), hb = h(b);
      if (ha < 0 && hb < 0) { ok = false; break; }
      if (ha < 0) t0 = Math.max(t0, ha / (ha - hb));
      else if (hb < 0) t1 = Math.min(t1, ha / (ha - hb));
    }
    if (!ok || t0 >= t1) { run = null; continue; }
    const p0 = [a[0] + t0 * (b[0] - a[0]), a[1] + t0 * (b[1] - a[1])], p1 = [a[0] + t1 * (b[0] - a[0]), a[1] + t1 * (b[1] - a[1])];
    if (!run || t0 > 0) { run = [p0]; runs.push(run); }
    run.push(p1);
    if (t1 < 1) run = null;
  }
  return runs.filter((r) => r.length > 1);
}

// clipSubs clips subpaths: kept as they are if inside, else flattened and
// clipped (as polygons for fills, as polylines for strokes).
function clipSubs(subs, windows, filled) {
  const res = [];
  for (const s of subs) {
    const pts = subPoints(s);
    if (windows.every((pl) => pts.every((p) => inside(pl, p)))) {
      res.push(s);
      continue;
    }
    let flat = flatten(s);
    if (filled) {
      for (const pl of windows) flat = clipPolygon(flat, pl);
      if (flat.length >= 3) res.push({ start: flat[0], closed: true, segs: flat.slice(1).map((p) => ({ op: "L", p })) });
    } else {
      if (s.closed) flat.push(s.start);
      let runs = [flat];
      for (const pl of windows) runs = runs.flatMap((r) => clipPolyline(r, pl));
      for (const r of runs) res.push({ start: r[0], closed: false, segs: r.slice(1).map((p) => ({ op: "L", p })) });
    }
  }
  return res;
}

// colors //////////////////////////////////////////////////////////////////

const names = {
  black: "#000000", white: "#ffffff", red: "#ff0000", green: "#008000", blue: "#0000ff", yellow: "#ffff00",
  gray: "#808080", grey: "#808080", navy: "#000080", gold: "#ffd700", silver: "#c0c0c0", maroon: "#800000",
  orange: "#ffa500", purple: "#800080", lime: "#00ff00", aqua: "#00ffff", teal: "#008080", olive: "#808000",
};

function rgb(c) {
  c = (c || "").trim().toLowerCase();
  if (names[c]) c = names[c];
  let m = /^#([0-9a-f]{3})$/.exec(c);
  if (m) return [...m[1]].map((x) => parseInt(x + x, 16));
  m = /^#([0-9a-f]{6})$/.exec(c);
  if (m) return [0, 2, 4].map((i) => parseInt(m[1].slice(i, i + 2), 16));
  m = /^rgb\(([^)]*)\)$/.exec(c);
  if (m) return nums(m[1]).slice(0, 3);
  return null;
}

const hex = (c) => "#" + c.map((v) => Math.round(Math.max(0, Math.min(255, v))).toString(16).padStart(2, "0")).join("");

// paint resolves a fill or stroke: null for none, else {color, opacity}.
function paint(v, st, ids) {
  if (v === undefined || v === "none" || v === "transparent") return null;
  if (v === "currentColor") v = st.color || "black";
  const m = /^url\(#([^)]+)\)/.exec(v);
  if (m) {
    const stops = gradientStops(ids[m[1]], ids);
    const cs = stops.map((s) => rgb(s)).filter((x) => x);
    if (!cs.length) return stops.length ? { color: stops[0] } : null;
    return { color: hex([0, 1, 2].map((i) => cs.reduce((a, c) => a + c[i], 0) / cs.length)) };
  }
  const c = rgb(v);
  return { color: c ? hex(c) : v };
}

function gradientStops(g, ids) {
  for (let i = 0; g && i < 10; i++) {
    const stops = g.children.filter((c) => c.tag === "stop").map((s) => s.attrs["stop-color"] || "black");
    if (stops.length) return stops;
    const href = g.attrs["xlink:href"] || g.attrs.href;
    g = href ? ids[href.slice(1)] : null;
  }
  return [];
}

// conversion //////////////////////////////////////////////////////////////

const inherited = ["fill", "stroke", "stroke-width", "fill-rule", "fill-opacity", "stroke-opacity", "stroke-linecap", "stroke-linejoin", "color"];
const skipped = new Set(["defs", "clipPath", "linearGradient", "radialGradient", "marker", "symbol", "title", "desc", "metadata", "mask", "pattern", "style"]);

function convert(svg) {
  const root = parseXML(svg);
  const ids = collectIDs(root, {});
  const vb = nums(root.attrs.viewBox);
  if (vb.length !== 4 || vb[2] !== W || vb[3] !== H) throw new Error("viewBox 0 0 640 480 expected");
  const frame = [[0, 0], [W, 0], [W, H], [0, H]];
  const out = [];

  function clipWindow(ref, ctm) {
    const cp = ids[ref];
    if (!cp) return null;
    const pts = [];
    const collect = (el, m) => {
      const mm = mul(m, parseTransform(el.attrs.transform));
      if (el.tag === "use") {
        const r = ids[(el.attrs["xlink:href"] || el.attrs.href || "").slice(1)];
        if (r) collect(r, mul(mm, translate(num(el.attrs.x), num(el.attrs.y))));
        return;
      }
      for (const s of shapeSubs(el)) pts.push(...flatten(mapSub(mm, s)));
      for (const c of el.children) collect(c, mm);
    };
    for (const c of cp.children) collect(c, ctm);
    return pts.length >= 3 ? halfPlanes(pts) : null;
  }

  function emit(el, subs, ctm, st, windows) {
    const det = Math.abs(ctm[0] * ctm[3] - ctm[1] * ctm[2]);
    const fill = paint(st.fill === undefined ? "black" : st.fill, st, ids);
    const stroke = paint(st.stroke, st, ids);
    // without degenerate subpaths (a move only)
  const tsubs = subs.filter((s) => s.segs.length > 0).map((s) => mapSub(ctm, s));
    const op = st.opacity === undefined ? 1 : st.opacity;
    if (fill) {
      const fs_ = clipSubs(tsubs.map((s) => ({ ...s, closed: true })), windows, true);
      const fo = num(st["fill-opacity"], 1) * op;
      if (fs_.length) out.push({ subs: fs_, fill: { ...fill, opacity: fo, rule: st["fill-rule"] }, stroke: null });
    }
    if (stroke) {
      const ss = clipSubs(tsubs, windows, false);
      const so = num(st["stroke-opacity"], 1) * op;
      const w = num(st["stroke-width"], 1) * Math.sqrt(det);
      if (ss.length && w > 0) out.push({ subs: ss, fill: null, stroke: { ...stroke, opacity: so, width: w, cap: st["stroke-linecap"], join: st["stroke-linejoin"] } });
    }
    // markers at the vertices
    for (const [k, which] of [["marker-start", "start"], ["marker-mid", "mid"], ["marker-end", "end"]]) {
      const ref = /^url\(#([^)]+)\)/.exec(st[k] || "");
      const mk = ref && ids[ref[1]];
      if (!mk) continue;
      const verts = subs.flatMap((s) => [s.start, ...s.segs.map((g) => g.p)]);
      const sel = which === "start" ? verts.slice(0, 1) : which === "end" ? verts.slice(-1) : verts.slice(1, -1);
      const sw = (mk.attrs.markerUnits || "strokeWidth") === "strokeWidth" ? num(st["stroke-width"], 1) : 1;
      for (const v of sel) {
        const m = mul(ctm, mul(translate(v[0], v[1]), mul(scaleM(sw, sw), translate(-num(mk.attrs.refX), -num(mk.attrs.refY)))));
        for (const c of mk.children) walk(c, m, styleOf(mk, {}), windows);
      }
    }
  }

  function styleOf(el, parent) {
    const st = {};
    for (const k of inherited) {
      if (el.attrs[k] !== undefined && el.attrs[k] !== "inherit") st[k] = el.attrs[k];
      else if (parent[k] !== undefined) st[k] = parent[k];
    }
    // the opacity of groups is approximated by the opacity of their parts
    st.opacity = (parent.opacity === undefined ? 1 : parent.opacity) * num(el.attrs.opacity, 1);
    for (const k of ["marker-start", "marker-mid", "marker-end"]) if (el.attrs[k]) st[k] = el.attrs[k];
    return st;
  }

  function walk(el, ctm, parent, windows) {
    if (skipped.has(el.tag)) return;
    if (el.attrs.display === "none" || el.attrs.visibility === "hidden") return;
    const st = styleOf(el, parent);
    let m = mul(ctm, parseTransform(el.attrs.transform));
    const cref = /^url\(#([^)]+)\)/.exec(el.attrs["clip-path"] || "");
    if (cref) {
      const win = clipWindow(cref[1], m);
      if (win) windows = windows.concat([win]);
    }
    switch (el.tag) {
      case "svg":
      case "g":
      case "a":
      case "switch":
        for (const c of el.children) walk(c, m, st, windows);
        return;
      case "use": {
        const r = ids[(el.attrs["xlink:href"] || el.attrs.href || "").slice(1)];
        if (!r) return;
        m = mul(m, translate(num(el.attrs.x), num(el.attrs.y)));
        if (r.tag === "symbol") {
          for (const c of r.children) walk(c, m, styleOf(r, st), windows);
        } else {
          walk(r, m, st, windows);
        }
        return;
      }
      default: {
        const subs = shapeSubs(el);
        if (subs.length) emit(el, subs, m, st, windows);
      }
    }
  }

  for (const c of root.children) walk(c, I, styleOf(root, {}), [halfPlanes(frame)]);
  return out;
}

// output //////////////////////////////////////////////////////////////////

// picture coordinates: centered, y up
// picture coordinates (centered, y up), rounded to 0.1
const r1 = (v) => Math.round(v * 10) / 10;
const pic = ([x, y]) => [r1(x - W / 2), r1(H / 2 - y)];
const P = (p) => p.map((v) => (v === 0 ? "0" : String(v))).join(" ");

// toPicture returns the subpaths in picture coordinates.
const toPicture = (subs) => subs.map((s) => ({
  start: pic(s.start), closed: s.closed,
  segs: s.segs.map((g) => g.op === "L" ? { op: "L", p: pic(g.p) }
    : g.op === "Q" ? { op: "Q", c: pic(g.c), p: pic(g.p) }
      : { op: "C", c1: pic(g.c1), c2: pic(g.c2), p: pic(g.p) }),
}));

// center returns the center of the bounding box of the drawn curves (a
// path is centered on it, its at must be it).
function center(subs) {
  let x0 = Infinity, y0 = Infinity, x1 = -Infinity, y1 = -Infinity;
  for (const s of subs) {
    for (const [x, y] of flatten(s)) {
      x0 = Math.min(x0, x); x1 = Math.max(x1, x); y0 = Math.min(y0, y); y1 = Math.max(y1, y);
    }
  }
  return [(x0 + x1) / 2, (y0 + y1) / 2];
}

function pathData(subs) {
  let d = "";
  for (const s of subs) {
    d += (d ? " M " : "M ") + P(s.start);
    for (const g of s.segs) {
      if (g.op === "L") d += " L " + P(g.p);
      else if (g.op === "Q") d += " Q " + P(g.c) + " " + P(g.p);
      else d += " C " + P(g.c1) + " " + P(g.c2) + " " + P(g.p);
    }
    if (s.closed) d += " Z";
  }
  return d;
}

function element(o) {
  let fill = "none", stroke = "none";
  if (o.fill) {
    const extra = [];
    if (o.fill.opacity < 1) extra.push("opacity: " + f(o.fill.opacity));
    if (o.fill.rule === "evenodd") extra.push("rule: evenodd");
    fill = extra.length ? `{color: "${o.fill.color}", ${extra.join(", ")}}` : `"${o.fill.color}"`;
  }
  if (o.stroke) {
    const s = o.stroke;
    const parts = [`width: ${f(s.width)}`, `color: "${s.color}"`];
    if (s.opacity < 1) parts.push("opacity: " + f(s.opacity));
    if (s.cap && s.cap !== "butt") parts.push("cap: " + s.cap);
    if (s.join && s.join !== "miter") parts.push("join: " + s.join);
    stroke = `{${parts.join(", ")}}`;
  }
  const subs = toPicture(o.subs);
  const [cx, cy] = center(subs);
  return `{type: path, path: "${pathData(subs)}", at: "(${f(cx)};${f(cy)})", anchor: c, fill: ${fill}, stroke: ${stroke}}`;
}

const dir = __dirname;
const flagsYAML = fs.readFileSync(path.join(dir, "flags.yaml"), "utf8");
const iso = {};
for (const m of flagsYAML.match(/flagISO: \{([^}]*)\}/)[1].matchAll(/(\w+): "([A-Z]{2})"/g)) iso[m[1]] = m[2];
const titles = {};
for (const m of flagsYAML.matchAll(/^  (\w+):\n    description: the flag of (.*)$/gm)) titles[m[1]] = m[2];

const lines = [];
const p = (s) => lines.push(s);
p("# Generated by node lib/flags/svg2pic.js, do not edit.");
p("#");
p("# flags/icons: the detailed national flags of flag-icons (version 7.10.0 by");
p("# Panayiotis Lipiridis, MIT license, see svg/LICENSE), converted from");
p("# svg/*.svg into paths: with coats of arms and emblems, in the ratio 4:3,");
p("# they can be warped (the cloth of flag, included).");
p("#");
p("#   include: [{name: fi, ref: flags/icons}]");
p("#   elements:");
p("#     - {type: fi:mexico, params: {h: 40}}");
p("#     - {type: fi:flag, params: {cloth: fi:spain, w: 120}}");
p("include: [flag]");
p("vars:");
p("  # the names of the flags by ISO 3166-1 alpha-2 code (Kosovo: XK)");
p("  flagCodes: {" + Object.keys(iso).map((n) => `"${iso[n]}": ${n}`).join(", ") + "}");
p("components:");
let count = 0, paths = 0;
for (const name of Object.keys(iso)) {
  const file = path.join(dir, "svg", iso[name].toLowerCase() + ".svg");
  const parts = convert(fs.readFileSync(file, "utf8"));
  p(`  ${name}:`);
  p(`    description: the flag of ${titles[name] || name}, detailed (flag-icons)`);
  p(`    params: {h: {type: length, default: 60, description: "height (the width is 4/3 x h)"}}`);
  p(`    outline: frame`);
  p(`    elements:`);
  p(`      - {name: frame, type: box, size: ["\${h * 4 / 3}", "\${h}"], at: (0;0), fill: none, stroke: none}`);
  p(`      - type: group`);
  p(`        at: (0;0)`);
  p(`        scale: "\${h / ${H}}"`);
  p(`        elements:`);
  for (const o of parts) p(`          - ${element(o)}`);
  p(`      - {type: box, size: ["\${h * 4 / 3}", "\${h}"], at: (0;0), fill: none, stroke: {width: 0.5, color: "#0003"}}`);
  count++;
  paths += parts.length;
}
fs.writeFileSync(path.join(dir, "icons.yaml"), lines.join("\n") + "\n");
process.stderr.write(`flags/icons: ${count} flags, ${paths} paths\n`);
