// Generates piclib.yaml (next to this file): the globe with the land of
// the countries of Natural Earth (public domain, 1:50m) in orthographic
// views, a grid, and anchors for the continents and the countries of the
// library countries:
//
//	curl -LO https://raw.githubusercontent.com/nvkelso/natural-earth-vector/master/geojson/ne_50m_admin_0_countries.geojson
//	node lib/std/globe/gen.js ne_50m_admin_0_countries.geojson
"use strict";

const fs = require("fs");
const path = require("path");
const D = Math.PI / 180;
const views={europe:[15,25],asia:[95,28],america:[-80,15],north:[0,90],south:[0,-90],australia:[135,-28]};
function vec(lon,lat){return [Math.cos(lat*D)*Math.cos(lon*D),Math.cos(lat*D)*Math.sin(lon*D),Math.sin(lat*D)];}
function proj(v,l0,p0){ // v: unit vector; view axes
  const c=[Math.cos(p0*D)*Math.cos(l0*D),Math.cos(p0*D)*Math.sin(l0*D),Math.sin(p0*D)]; // toward viewer
  const e=[-Math.sin(l0*D),Math.cos(l0*D),0]; // east
  let n=[-Math.sin(p0*D)*Math.cos(l0*D),-Math.sin(p0*D)*Math.sin(l0*D),Math.cos(p0*D)]; // north
  const dot=(a,b)=>a[0]*b[0]+a[1]*b[1]+a[2]*b[2];
  return {x:dot(v,e),y:dot(v,n),z:dot(v,c)};}
function slerp(a,b,t){const v=[a[0]+(b[0]-a[0])*t,a[1]+(b[1]-a[1])*t,a[2]+(b[2]-a[2])*t];const l=Math.hypot(...v);return v.map(x=>x/l);}
function dense(pts,closed){const out=[];const n=pts.length;for(let i=0;i<(closed?n:n-1);i++){const a=vec(...pts[i]),b=vec(...pts[(i+1)%n]);
  const ang=Math.acos(Math.max(-1,Math.min(1,a[0]*b[0]+a[1]*b[1]+a[2]*b[2])))/D;const k=Math.max(1,Math.ceil(ang/3));for(let j=0;j<k;j++)out.push(slerp(a,b,j/k));}
  if(!closed)out.push(vec(...pts[n-1]));return out;}
const R=100,f=v=>(Math.round(v*10)/10).toString();
function horizon(a,b,l0,p0){let lo=0,hi=1;for(let i=0;i<30;i++){const m=(lo+hi)/2;(proj(slerp(a,b,m),l0,p0).z>=0)===(proj(a,l0,p0).z>=0)?lo=m:hi=m;}const q=proj(slerp(a,b,(lo+hi)/2),l0,p0);const h=Math.hypot(q.x,q.y);return Math.atan2(q.y/h,q.x/h);}
function arc(a1,a2){let d=a2-a1;while(d>Math.PI)d-=2*Math.PI;while(d<-Math.PI)d+=2*Math.PI;const k=Math.max(1,Math.ceil(Math.abs(d)/(3*D)));const o=[];for(let j=1;j<=k;j++){const t=a1+d*j/k;o.push([Math.cos(t),Math.sin(t)]);}return o;}
function polygon(pts,l0,p0){const v=dense(pts,true);const vis=v.map(p=>proj(p,l0,p0).z>=0);
  if(vis.every(x=>!x))return "";const pt=p=>{const q=proj(p,l0,p0);return [q.x,q.y];};
  let out=[];
  if(vis.every(x=>x)){out=v.map(pt);}
  else{let s=vis.indexOf(true);while(vis[(s-1+v.length)%v.length])s=(s-1+v.length)%v.length; // start at the first of a visible run
    const n=v.length;let exitA=null;
    for(let k=0;k<n;k++){const i=(s+k)%n,j=(i+1)%n;
      if(vis[i])out.push(pt(v[i]));
      if(vis[i]&&!vis[j]){exitA=horizon(v[i],v[j],l0,p0);out.push([Math.cos(exitA),Math.sin(exitA)]);}
      if(!vis[i]&&vis[j]){const ea=horizon(v[j],v[i],l0,p0);if(exitA!==null)out.push(...arc(exitA,ea));exitA=null;}}}
  return "M "+out.map(p=>f(p[0]*R)+" "+f(p[1]*R)).join(" L ")+" Z";}
function polyline(pts,l0,p0){const v=dense(pts,false);let s="",run=false;
  for(let i=0;i<v.length;i++){const q=proj(v[i],l0,p0);if(q.z>=0){s+=(run?" L ":" M ")+f(q.x*R)+" "+f(q.y*R);run=true;}else run=false;}return s.trim();}
const frame="M -100 0 L -99.9 0.1 L -99.9 -0.1 Z M 100 0 L 99.9 0.1 L 99.9 -0.1 Z M 0 100 L 0.1 99.9 L -0.1 99.9 Z M 0 -100 L 0.1 -99.9 L -0.1 -99.9 Z";

const ne = JSON.parse(fs.readFileSync(process.argv[2], "utf8"));
const cap = (s) => s[0].toUpperCase() + s.slice(1);

// the land: the outer rings of the countries, simplified (in degrees)
function simplify(r, tol) {
  if (r.length < 4) return r;
  const keep = new Array(r.length).fill(false);
  keep[0] = keep[r.length - 1] = true;
  const st = [[0, r.length - 1]];
  while (st.length) {
    const [i, j] = st.pop();
    let m = -1, md = 0;
    const [ax, ay] = r[i], [bx, by] = r[j];
    const dx = bx - ax, dy = by - ay, l = Math.hypot(dx, dy);
    for (let k = i + 1; k < j; k++) {
      const d = l < 1e-12 ? Math.hypot(r[k][0] - ax, r[k][1] - ay) : Math.abs((r[k][0] - ax) * dy - (r[k][1] - ay) * dx) / l;
      if (d > md) { md = d; m = k; }
    }
    if (md > tol) { keep[m] = true; st.push([i, m], [m, j]); }
  }
  return r.filter((_, k) => keep[k]);
}
const ringArea = (r) => { let a = 0; for (let i = 0; i < r.length; i++) { const p = r[i], q = r[(i + 1) % r.length]; a += p[0] * q[1] - q[0] * p[1]; } return a / 2; };
const land = [];
const hasLand = new Set();
for (const ft of ne.features) {
  const g = ft.geometry;
  for (const pl of g.type === "Polygon" ? [g.coordinates] : g.coordinates) {
    let r = simplify(pl[0], 0.3).slice(0, -1);
    const lat = r.reduce((s, p) => s + p[1], 0) / r.length;
    if (r.length >= 3 && Math.abs(ringArea(r)) * Math.cos(lat * D) >= 0.4) { land.push(r); hasLand.add(ft); }
  }
}
// the countries: their label points
const flags = fs.readFileSync(path.join(__dirname, "..", "flags", "piclib.yaml"), "utf8");
const isoOf = {};
for (const kv of flags.match(/flagISO: \{([^}]*)\}/)[1].split(",")) {
  const [k, v] = kv.split(":").map((x) => x.trim().replace(/"/g, ""));
  isoOf[k] = v;
}
const byISO = {};
for (const ft of ne.features) {
  const p = ft.properties;
  let c = p.ISO_A2_EH && p.ISO_A2_EH !== "-99" ? p.ISO_A2_EH : p.ISO_A2;
  if (c === "-99") c = p.WB_A2;
  if (!byISO[c] || p.TYPE === "Sovereign country" || p.TYPE === "Country") byISO[c] = ft;
}
const res = {};
for (const [name, [l0, p0]] of Object.entries(views)) {
  const l = land.map((p) => polygon(p, l0, p0)).filter((x) => x).join(" ");
  const g = [];
  for (let lon = -180; lon < 180; lon += 30) { const p = []; for (let lat = -90; lat <= 90; lat += 10) p.push([lon, lat]); g.push(polyline(p, l0, p0)); }
  for (let lat = -60; lat <= 60; lat += 30) { const p = []; for (let lon = -180; lon <= 180; lon += 10) p.push([lon, lat]); g.push(polyline(p, l0, p0)); }
  res[name] = { land: frame + " " + l, grid: frame + " " + g.filter((x) => x).join(" ") };
}
// a point in the views (radius 100), on the horizon if hidden
const at = (lon, lat, l0, p0) => {
  const q = proj(vec(lon, lat), l0, p0);
  let x = q.x, y = q.y;
  if (q.z < 0) { const h = Math.hypot(x, y) || 1; x /= h; y /= h; }
  return [Math.round(x * 1000) / 10, Math.round(y * 1000) / 10];
};
const centers = { europe: [15, 50], africa: [20, 5], asia: [90, 45], namerica: [-100, 45], samerica: [-60, -15], australia: [134, -25], antarctica: [0, -90] };
const an = {};
const cx = {}, cy = {};
// the countries without visible land (too small): dots in the views
const small = {};
const smalls = Object.keys(isoOf).sort().filter((n) => !hasLand.has(byISO[isoOf[n]]));
for (const [v, [l0, p0]] of Object.entries(views)) {
  an[v] = {};
  for (const [c, [lon, lat]] of Object.entries(centers)) an[v][c] = at(lon, lat, l0, p0);
  cx[v] = {}; cy[v] = {};
  for (const name of Object.keys(isoOf).sort()) {
    const p = byISO[isoOf[name]].properties;
    const [x, y] = at(p.LABEL_X, p.LABEL_Y, l0, p0);
    cx[v][name] = x; cy[v][name] = y;
  }
  small[v] = smalls.filter((n) => proj(vec(byISO[isoOf[n]].properties.LABEL_X, byISO[isoOf[n]].properties.LABEL_Y), l0, p0).z >= 0).map((n) => [cx[v][n], cy[v][n]]);
}
console.log("small countries (dots): " + smalls.length);
// the countries as focus: the view showing them best and their outline in it
const zOf = (lon, lat, [l0, p0]) => proj(vec(lon, lat), l0, p0).z;
const gviews = Object.entries(views);
const focus = {};
for (const name of Object.keys(isoOf).sort()) {
  const ft = byISO[isoOf[name]];
  const pr = ft.properties;
  let best = gviews[0];
  for (const e of gviews) if (zOf(pr.LABEL_X, pr.LABEL_Y, e[1]) > zOf(pr.LABEL_X, pr.LABEL_Y, best[1])) best = e;
  const [l0, p0] = best[1];
  const g = ft.geometry;
  const parts = [];
  for (const pl of g.type === "Polygon" ? [g.coordinates] : g.coordinates) {
    const r = simplify(pl[0], 0.12).slice(0, -1);
    if (r.length >= 3) { const d = polygon(r, l0, p0); if (d) parts.push(d); }
  }
  focus[name] = [best[0], frame + " " + parts.join(" ")];
}
function wrap(str){const w=[];let line="";for(const tok of str.split(" ")){if(line.length+tok.length>100){w.push(line);line="";}line+=(line?" ":"")+tok;}w.push(line);return w.map(l=>"        "+l).join("\n");}
let fns="";for(const v in res){fns+=`      land${cap(v)}(): >-\n        '${"\n"}${wrap(res[v].land)}'\n      grid${cap(v)}(): >-\n        '${"\n"}${wrap(res[v].grid)}'\n`;}
fns=fns.replace(/'\n        /g,"'");
const vs=Object.keys(res);const conts=Object.keys(centers);
let afns="      # the middles of the continents (radius 100), on the horizon if hidden\n      u(v): \"r3(v * size / 200 * (southUp ? -1 : 1))\"\n      cx(c): \"has(globeX, view) ? globeX[view][c] : 0\"\n      cy(c): \"has(globeY, view) ? globeY[view][c] : 0\"\n";
for(const c of conts){for(const [i,ax] of [[0,"x"],[1,"y"]]){afns+=`      ${ax}${cap(c)}(): "${vs.map(v=>`view == '${v}' ? ${an[v][c][i]}`).join(" : ")} : 0"\n`;}}
const anchors=conts.map(c=>`      ${c}: "(\${u(x${cap(c)}())};\${u(y${cap(c)}())})"`).join("\n");
const countryAnchors="      # the countries (australia: the continent)\n"+Object.keys(isoOf).sort().filter(n=>!conts.includes(n)).map(n=>`      ${n}: "(\${u(cx('${n}'))};\${u(cy('${n}'))})"`).join("\n");
const sel=k=>vs.map(v=>`view == '${v}' ? ${k}${cap(v)}()`).join(" : ")+" : ''";
const y=`# Generated by node lib/std/globe/gen.js, do not edit.
#
# globe: a globe with the continents seen from a side or a pole, and a grid
# of meridians and parallels.
#
#   include: [std/globe]
#   elements:
#     - {name: g, type: globe, params: {label: World}}
#     - {type: globe, params: {view: asia, size: 40, flat: true}}
#
# The outline of the instances is the circle of the globe. The continents
# are the countries of Natural Earth (public domain), simplified, in an
# orthographic projection. Besides the continents, every country of the
# library countries is an anchor (germany, unitedStates, ...): its middle,
# on the horizon if it is on the far side.
name: std/globe
version: v1.0.0
vars:
  # the middles of the countries in the views (radius 100)
  globeX: ${JSON.stringify(cx)}
  globeY: ${JSON.stringify(cy)}
  # the visible countries without visible land (too small): their points
  globeSmall: ${JSON.stringify(small)}
  # the countries as focus: the view showing them best, their outline in it
  globeFocus: ${JSON.stringify(focus)}
  # the middles of the views (longitude, latitude)
  globeViews: ${JSON.stringify(Object.assign({none: [0, 0]}, views))}
components:
  globe:
    description: a globe with continents and a grid
    params:
      label: {type: any, default: "", description: "the label: a text or an element"}
      size: {type: length, default: 80, description: the diameter}
      view: {type: string, default: europe, description: "the side seen: europe (Europe and Africa), asia, america, australia (the southern hemisphere), north or south (from the pole), or none (only a grid)"}
      southUp: {type: bool, default: false, description: "south at the top (the upside down map)"}
      meridians: {type: int, default: 3, description: "for view none: the number of meridians on each side of the middle one"}
      parallels: {type: int, default: 2, description: "for view none: the number of parallels on each side of the equator"}
      flat: {type: bool, default: false, description: "a flat shape: plain colors without the shading"}
      look: {type: style, default: [], description: "style of the globe, the sea (fill, stroke, text, ...), overriding the default look"}
      landLook: {type: style, default: [], description: style of the continents}
      places: {type: list, default: [], description: "points at geographic coordinates: {lat, lon, label, name} (degrees, east and north positive; on the far side left out)"}
      focus: {type: any, default: "", description: "a country (germany, ...) or geographic coordinates {lat, lon, label}: the view showing it best is chosen (instead of view), the anchor focus; coordinates get a point"}
      showCountry: {type: bool, default: false, description: "with a country as focus: the country drawn in the style focusLook"}
      focusLook: {type: style, default: [], description: "style of the country and the point of the focus"}
      placeLook: {type: style, default: [], description: "style of the points of the places (fill, stroke, text of the label)"}
      gridLook: {type: style, default: [], description: style of the grid lines}
    styles:
      globeLook:
        fill: "#3a8fd6"
        stroke: {width: 1.5, color: "#1b4f8a"}
        text: {color: white, bold: true}
      globeLand:
        fill: "#5aa64a"
        stroke: none
      globeShade:
        fill: {gradient: {type: radial, center: [0.35, 0.7], stops: ["#ffffff55", "#ffffff00", "#00000038"]}}
        stroke: none
      globeGrid:
        fill: none
        stroke: {width: 0.6, color: "#ffffff77"}
      focusLook:
        fill: crimson
        stroke: {width: 0.8, color: white, join: round}
        text: {size: 10, color: crimson, bold: true}
      placeLook:
        fill: gold
        stroke: {width: 1, color: "#1b4f8a"}
        text: {size: 10, color: "#1b4f8a", bold: true}
    functions:
      r(): size / 2
      r3(v): round(v * 1000) / 1000
      # places: the orthographic projection around the middle of the view
      vl(): "has(globeViews, view) ? globeViews[view][0] : 0"
      vp(): "has(globeViews, view) ? globeViews[view][1] : 0"
      gx(p): cos(p.lat) * sin(p.lon - vl())
      gy(p): cos(vp()) * sin(p.lat) - sin(vp()) * cos(p.lat) * cos(p.lon - vl())
      gz(p): sin(vp()) * sin(p.lat) + cos(vp()) * cos(p.lat) * cos(p.lon - vl())
      # the focus: a country or coordinates, the view showing it best
      hasFocus(): "type(focus) == 'mapping' || focus != ''"
      geoFocus(): type(focus) == 'mapping'
      countryFocus(): "!geoFocus() && focus != ''"
      zv(v, lon, lat): sin(globeViews[v][1]) * sin(lat) + cos(globeViews[v][1]) * cos(lat) * cos(lon - globeViews[v][0])
      bestView(lon, lat): "${gviews.map(([v]) => `zv('${v}', lon, lat) >= max(${gviews.map(([w]) => `zv('${w}', lon, lat)`).join(", ")}) ? '${v}'`).join(" : ")} : 'europe'"
      ev(): "geoFocus() ? bestView(focus.lon, focus.lat) : countryFocus() ? globeFocus[focus][0] : view"
      fx(): "geoFocus() ? u(100 * gx(focus)) : countryFocus() ? u(cx(focus)) : 0"
      fy(): "geoFocus() ? u(100 * gy(focus)) : countryFocus() ? u(cy(focus)) : 0"
      # the plain grid (view none)
      mw(i): r3(r() * sin(90 * i / (meridians + 1)))
      ph(i): r3(r() * sin(90 * i / (parallels + 1)))
      pw(i): r3(r() * cos(90 * i / (parallels + 1)))
      plain(): view == 'none'
      landPath(): "${sel("land")}"
      gridPath(): "${sel("grid")}"
${fns}${afns}    outline: globe
    anchorsOf: globe
    anchors:
      focus: "(\${fx()};\${fy()})"
${anchors}
${countryAnchors}
    elements:
      - {name: globe, class: globe, type: circle, radius: "\${r()}", at: (0;0), style: [globeLook, "\${look}"], text: ""}
      - {if: "\${!plain()}", class: land, type: path, size: ["\${size}", "\${size}"], at: (0;0), anchor: origin, rotate: "\${southUp ? 180 : 0}", path: "\${landPath()}", style: [globeLand, "\${landLook}"]}
      - {if: "\${showCountry && countryFocus()}", class: focus, type: path, size: ["\${size}", "\${size}"], at: (0;0), anchor: origin, rotate: "\${southUp ? 180 : 0}", path: "\${countryFocus() ? globeFocus[focus][1] : ''}", style: [focusLook, "\${focusLook}"]}
      - {if: "\${!plain()}", class: grid, type: path, size: ["\${size}", "\${size}"], at: (0;0), anchor: origin, rotate: "\${southUp ? 180 : 0}", path: "\${gridPath()}", style: [globeGrid, "\${gridLook}"]}
      # the plain grid: the meridians as ellipses, the middle one a line
      - {if: "\${plain()}", class: grid, type: line, from: "(0;\${r()})", to: "(0;\${-r()})", style: [globeGrid, "\${gridLook}"]}
      - repeat: {var: i, from: 1, to: "\${plain() ? meridians : 0}"}
        elements:
          - {class: grid, type: ellipse, size: ["\${2 * mw(i)}", "\${size}"], at: (0;0), style: [globeGrid, "\${gridLook}"]}
      - {if: "\${plain()}", class: grid, type: line, from: "(\${-r()};0)", to: "(\${r()};0)", style: [globeGrid, "\${gridLook}"]}
      - repeat: {var: i, from: 1, to: "\${plain() ? parallels : 0}"}
        elements:
          - {class: grid, type: line, from: "(\${-pw(i)};\${ph(i)})", to: "(\${pw(i)};\${ph(i)})", style: [globeGrid, "\${gridLook}"]}
          - {class: grid, type: line, from: "(\${-pw(i)};\${-ph(i)})", to: "(\${pw(i)};\${-ph(i)})", style: [globeGrid, "\${gridLook}"]}
      # the countries too small for visible land: dots
      - repeat: {var: d, values: "\${!plain() && has(globeSmall, view) ? globeSmall[view] : []}"}
        elements:
          - {class: land, type: circle, radius: "\${r3(max(0.8, size / 110))}", at: "(\${u(d[0])};\${u(d[1])})", style: [globeLand, "\${landLook}"], stroke: none}
      # the shading of the sphere
      - {if: "\${!flat}", class: shade, type: circle, radius: "\${r()}", at: (0;0), style: globeShade}
      # the outline again over all, with the label
      - type: circle
        radius: "\${r()}"
        at: (0;0)
        style: [globeLook, "\${look}"]
        fill: none
        text:
          value: "\${type(label) == 'mapping' ? '' : label}"
          element: "\${type(label) == 'mapping' ? label : null}"
          wrap: true
      # the focus: a point at coordinates
      - {if: "\${geoFocus()}", name: focusPoint, class: focus, type: circle, radius: "\${r3(1.5 + size / 50)}", at: "(\${fx()};\${fy()})", style: [focusLook, "\${focusLook}"],
         text: {value: "\${geoFocus() && has(focus, 'label') ? focus.label : ''}", position: e, anchor: w, gap: 3}}
      # the places on the near side
      - repeat: {var: p, index: i, values: "\${places}"}
        elements:
          - {if: "\${gz(p) >= 0}", name: "\${has(p, 'name') ? p.name : 'place' + str(i + 1)}", class: place, type: circle,
             radius: "\${r3(1.2 + size / 60)}", at: "(\${u(100 * gx(p))};\${u(100 * gy(p))})", style: [placeLook, "\${placeLook}"],
             text: {value: "\${has(p, 'label') ? p.label : ''}", position: e, anchor: w, gap: 3}}
`;
const comp = y.indexOf("components:");
const yy = y.slice(0, comp) + y.slice(comp).split("view == '").join("ev() == '").split(", view)").join(", ev())").split("[view]").join("[ev()]").split("? view :").join("? view :");
fs.writeFileSync(path.join(__dirname, "piclib.yaml"), yy);
console.log(Math.round(yy.length / 1024) + " KB");
