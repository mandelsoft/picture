// Checks picture.wasm with Node: every example (gen/web/dist/examples.js,
// the resolved examples) must render the SVG file of its YAML version, and
// the conversions, PPTX, errors, includes by URL and the help. Run by make
// web-test (after make web):
//
//   node web/test/render.test.js
"use strict";
const fs = require("fs");
const path = require("path");

const root = path.join(__dirname, "..", "..");
const web = path.join(root, "gen", "web");
const dist = path.join(web, "dist");
require(path.join(dist, "wasm_exec.js"));
require(path.join(dist, "examples.js"));
const Picture = require(path.join(web, "picture.js"));

(async () => {
  const picture = await Picture.load({ wasmBytes: fs.readFileSync(path.join(dist, "picture.wasm")) });
  const dirs = { examples: "examples", elements: "examples/elements", library: "examples/lib" };
  let failed = 0;
  // the pages of gen/web at https://example.org/pics/: the examples load
  // the images of the library relative to the page (lib/std/flags/svg/*.svg)
  globalThis.fetch = async (url) => ({ ok: true, text: async () => fs.readFileSync(path.join(web, url.replace("https://example.org/pics/", "")), "utf8") });
  for (const ex of globalThis.pictureExamples) {
    const expected = fs.readFileSync(path.join(root, dirs[ex.group], ex.name + ".svg"), "utf8");
    try {
      const svg = await picture.renderAsync(ex.description, { base: "https://example.org/pics/editor.html" });
      if (svg !== expected) {
        failed++;
        console.log("DIFFERENT " + ex.group + "/" + ex.name);
      }
    } catch (e) {
      failed++;
      console.log("ERROR " + ex.group + "/" + ex.name + ": " + e.message);
    }
  }
  // the other formats and conversions
  const yaml = "elements:\n  - {type: rect, text: A}\n";
  const svg = picture.render(yaml, { input: "yaml" });
  const pic = picture.convert(yaml, { input: "yaml", output: "pic" });
  if (picture.render(pic, { input: "pic" }) !== svg) { failed++; console.log("DIFFERENT pic conversion"); }
  const pptx = picture.render(yaml, { input: "yaml", format: "pptx" });
  if (!(pptx instanceof Uint8Array) || pptx[0] !== 0x50 || pptx[1] !== 0x4b) { failed++; console.log("NO PPTX"); }
  try {
    picture.render("{\"elements\": [{\"type\": \"nothing\"}]}");
    failed++;
    console.log("NO ERROR for an invalid description");
  } catch (e) {
    if (!/nothing/.test(e.message)) { failed++; console.log("UNEXPECTED ERROR " + e.message); }
  }
  // includes by URL (relative to the base), loaded by renderAsync
  const base = "https://example.org/pics/page.html";
  const body = "elements:\n  - {type: cloud:cloud, params: {label: URL}}\n";
  const byURL = "include: [cloud: ./lib/std/cloud/piclib.yaml]\n" + body;
  const byName = "include: [std/cloud]\n" + body;
  // also the library: picture.wasm embeds none, it is loaded from lib/
  // relative to the base, its index first
  for (const [d, url] of [[byURL, "lib/std/cloud/piclib.yaml"], [byName, "lib/std/cloud/piclib.versions.yaml"]]) {
    try {
      picture.render(d, { input: "yaml", base });
      failed++; console.log("NO MISSING INCLUDE");
    } catch (e) {
      if (!e.missing || e.missing[0] !== "https://example.org/pics/" + url) { failed++; console.log("WRONG MISSING " + e.message); }
    }
  }
  // the pages of gen/web at https://example.org/pics/ (404 for missing files)
  globalThis.fetch = async (url) => {
    const f = path.join(web, url.replace("https://example.org/pics/", ""));
    if (!fs.existsSync(f)) return { ok: false, status: 404, statusText: "Not Found" };
    return { ok: true, status: 200, text: async () => fs.readFileSync(f, "utf8") };
  };
  if (await picture.renderAsync(byURL, { input: "yaml", base }) !== await picture.renderAsync(byName, { input: "yaml", base })) { failed++; console.log("DIFFERENT include by URL"); }
  // the documentation page with the anchors of the help
  const doc = fs.readFileSync(path.join(web, "doc.html"), "utf8");
  for (const ts of Object.values(picture.help().terms)) for (const t of ts) {
    if (!doc.includes(`id="${t.anchor}"`)) { failed++; console.log("NO ANCHOR " + t.anchor); }
  }
  // the components for the completion (also of named includes) and the
  // sections of the library the help links to
  const listed = await picture.renderAsync("include: [std/flags]\nelements: [{type: box}]\n", { input: "yaml", sourcePositions: true, base });
  if (!/<metadata id="picture-components">[^<]*flags:germany/.test(listed)) { failed++; console.log("NO COMPONENT LIST"); }
  // the detailed flags (icon: the SVG files beside the description, drawn
  // as paths) waving
  const icons = await picture.renderAsync("include: [fi: std/flags]\nelements: [{type: fi:flag, params: {cloth: {type: fi:icon, params: {code: MX}}}}]\n", { input: "yaml", base });
  if (!/<svg/.test(icons) || /<image/.test(icons)) { failed++; console.log("NO waving icon"); }
  // the used includes (the editor offers the documentation of their
  // library entries): flags includes flag, the image of icon
  const used = picture.loaded.map((u) => u.replace("https://example.org/pics/", "")).sort().join(",");
  if (used !== "lib/std/flag/piclib.yaml,lib/std/flags/piclib.yaml,lib/std/flags/svg/mx.svg") { failed++; console.log("WRONG LOADED " + used); }
  for (const l of fs.readdirSync(path.join(web, "lib", "std"))) {
    // the documentation pages of the entries (links in the view)
    const page = path.join(web, "lib", "std", l, "README.html");
    if (!fs.existsSync(page)) { failed++; console.log("NO DOCUMENTATION PAGE " + l); }
    else if (l === "flags" && !fs.readFileSync(page, "utf8").includes('href="../flag/README.html"')) { failed++; console.log("NO LINK IN THE VIEW " + l); }
    if (!doc.includes(`id="library-${l}"`)) { failed++; console.log("NO LIBRARY SECTION " + l); }
  }
  // the help
  const h = picture.help();
  if (!h.terms.rect || !h.examples.rect || !h.functions.between || !h.fields.corners) { failed++; console.log("INCOMPLETE help"); }
  const n = globalThis.pictureExamples.length;
  console.log(failed ? `${failed} of ${n} examples failed` : `ok: ${n} examples, conversion, pptx, errors, includes by URL and help`);
  process.exit(failed ? 1 : 0);
})().catch((e) => { console.error(e); process.exit(1); });
