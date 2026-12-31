// picture.js renders picture descriptions in the browser: it loads
// picture.wasm (cmd/picture-wasm, the Go renderer compiled to WebAssembly)
// and offers it as the global object Picture (see web/README.md).
//
//   const picture = await Picture.load();             // once
//   const svg = picture.render(description);          // JSON text or object
//   await picture.renderAsync(description);           // also loads includes by URL
//   await picture.renderInto(element, description, {input: "yaml"});
//   Picture.renderPage();                              // all <script type="text/x-picture">
//   Picture.sourceOf(event.target);                    // {line, column} (option sourcePositions)
//
// The WebAssembly module is taken from picture.wasm.js (the module as
// base64, works with file:// URLs) if it is loaded, else fetched from
// dist/picture.wasm next to this script (or options.wasm).
(function (global) {
  "use strict";

  const scriptBase = (() => {
    const s = global.document && global.document.currentScript;
    return s && s.src ? s.src.replace(/[^/]*$/, "") : "";
  })();

  let loading = null;

  function loadScript(src) {
    return new Promise((resolve, reject) => {
      const s = global.document.createElement("script");
      s.src = src;
      s.onload = resolve;
      s.onerror = () => reject(new Error("cannot load " + src));
      global.document.head.appendChild(s);
    });
  }

  function decodeBase64(b64) {
    const bin = global.atob(b64);
    const bytes = new Uint8Array(bin.length);
    for (let i = 0; i < bin.length; i++) bytes[i] = bin.charCodeAt(i);
    return bytes;
  }

  async function instantiate(options, imports) {
    if (options.wasmBytes) return WebAssembly.instantiate(options.wasmBytes, imports);
    if (global.pictureWasmBase64 && !options.wasm) {
      return WebAssembly.instantiate(decodeBase64(global.pictureWasmBase64), imports);
    }
    const url = options.wasm || scriptBase + "dist/picture.wasm";
    if (WebAssembly.instantiateStreaming) {
      try {
        return await WebAssembly.instantiateStreaming(fetch(url), imports);
      } catch (e) {
        // wrong MIME type of the server: instantiate from the bytes
      }
    }
    const resp = await fetch(url);
    if (!resp.ok) throw new Error("cannot load " + url + ": " + resp.status);
    return WebAssembly.instantiate(await resp.arrayBuffer(), imports);
  }

  // load loads the renderer (once) and returns it. options: wasm (URL of
  // picture.wasm), wasmBytes (the module), wasmExec (URL of wasm_exec.js).
  function load(options) {
    options = options || {};
    if (loading) return loading;
    loading = (async () => {
      if (typeof global.Go === "undefined") {
        await loadScript(options.wasmExec || scriptBase + "dist/wasm_exec.js");
      }
      const go = new global.Go();
      const started = new Promise((resolve) => { global.__pictureReady = resolve; });
      const { instance } = await instantiate(options, go.importObject);
      go.run(instance); // runs until the page is closed
      const api = await started;
      delete global.__pictureReady;
      return new Renderer(api);
    })();
    loading.catch(() => { loading = null; });
    return loading;
  }

  function text(description) {
    return typeof description === "string" ? description : JSON.stringify(description);
  }

  const baseURL = () => (global.document && global.document.baseURI) || "";

  class Renderer {
    constructor(api) {
      this.api = api;
      // the loaded included descriptions by URL
      this.includes = {};
      this.absent = []; // URLs not found (404): the next possible file is tried
      // the URLs of the includes used by the last description rendered
      this.loaded = [];
    }

    // render renders a description (a text or a JSON object). options:
    // input (json, yaml, pic; default json), format (svg, pptx; default
    // svg), fontCheck, settings (backend options). It returns the SVG text
    // or the bytes (Uint8Array) and throws an Error for invalid
    // descriptions.
    render(description, options) {
      const o = Object.assign({ base: baseURL() }, options, { includes: this.includes, absent: this.absent });
      const res = this.api.render(text(description), o);
      this.loaded = res.loaded ? Array.from(res.loaded) : [];
      if (res.error) {
        const e = new Error(res.error);
        if (res.missing) e.missing = Array.from(res.missing);
        throw e;
      }
      return res.result;
    }

    // renderAsync renders a description like render, but loads the
    // included descriptions and images given by URLs (include: [lib/std/cloud.yaml] is
    // relative to the page or options.base). It returns a Promise.
    async renderAsync(description, options) {
      for (let i = 0; ; i++) {
        try {
          return this.render(description, options);
        } catch (e) {
          if (!e.missing || i > 20) throw e;
          await Promise.all(e.missing.map(async (url) => {
            const resp = await fetch(url);
            if (resp.status === 404) {
              // the index of a library, a format of its description: the next one is tried
              if (!this.absent.includes(url)) this.absent.push(url);
              return;
            }
            if (!resp.ok) throw new Error("include " + url + ": " + resp.status + " " + resp.statusText);
            const type = ((resp.headers && resp.headers.get("content-type")) || "").split(";")[0];
            const ext = (/\.(png|jpe?g|gif)$/i.exec(url.split("?")[0]) || [])[1];
            if (/^image\/(?!svg)/.test(type) || (!type && ext)) {
              // binary images as data URI
              const b = new Uint8Array(await resp.arrayBuffer());
              let s = "";
              for (let i = 0; i < b.length; i += 0x8000) s += String.fromCharCode.apply(null, b.subarray(i, i + 0x8000));
              const mime = type || "image/" + ext.toLowerCase().replace("jpg", "jpeg");
              this.includes[url] = "data:" + mime + ";base64," + btoa(s);
            } else {
              this.includes[url] = await resp.text();
            }
          }));
        }
      }
    }

    // help returns the help index (see package help): fields, terms,
    // functions, types, examples and the URL of the documentation.
    help() {
      if (!this.helpIndex) this.helpIndex = JSON.parse(this.api.help());
      return this.helpIndex;
    }

    // convert converts a description into another description format
    // (options: input, output; default json and yaml).
    convert(description, options) {
      const res = this.api.convert(text(description), options || {});
      if (res.error) throw new Error(res.error);
      return res.result;
    }

    // renderInto renders a description as SVG into an element (replacing
    // its content) and returns (a Promise of) the SVG element.
    async renderInto(element, description, options) {
      const svg = await this.renderAsync(description, Object.assign({}, options, { format: "svg" }));
      element.innerHTML = svg;
      return element.querySelector("svg");
    }

    // formats returns the description formats (inputs) and the output
    // formats (outputs).
    formats() { return this.api.formats(); }
  }

  // renderPage replaces all <script type="text/x-picture"> elements by the
  // rendered pictures (data-input: the description format, default json;
  // data-class: classes of the container).
  async function renderPage(root, options) {
    const picture = await load(options);
    const doc = global.document;
    for (const s of (root || doc).querySelectorAll('script[type="text/x-picture"]')) {
      const div = doc.createElement("div");
      div.className = s.dataset.class || "picture";
      try {
        await picture.renderInto(div, s.textContent, { input: s.dataset.input || "json" });
      } catch (e) {
        div.className += " picture-error";
        div.textContent = e.message;
      }
      s.replaceWith(div);
    }
    return picture;
  }

  // sourceOf returns the source position {line, column, element} of the
  // innermost element of a picture containing a DOM node (for example the
  // target of a click), rendered with the option sourcePositions, or null.
  function sourceOf(node) {
    const el = node && node.closest ? node.closest("[data-src]") : null;
    if (!el) return null;
    const [line, column] = el.getAttribute("data-src").split(":").map(Number);
    return { line, column, element: el };
  }

  // elementsAt returns the elements of a picture (rendered with the option
  // sourcePositions) given in a line of the description: for a line of a
  // component definition the parts of all its instances.
  function elementsAt(root, line) {
    return Array.from(root.querySelectorAll("[data-src]:not([data-src-in])")).filter((el) => +el.getAttribute("data-src").split(":")[0] === line);
  }

  // stackOf returns the nesting stack of an element of a picture rendered
  // with the option sourcePositions: the frames of the enclosing groups and
  // instances (outermost first) and of the element itself. A frame has src
  // ("line:column"), line, column, depth, id (qualified name), type,
  // component (of instances), anchors (additional anchors), isLine (set for
  // lines) and in (the included description of the
  // position, for parts of components defined there).
  function stackOf(el) {
    const frames = JSON.parse(el.getAttribute("data-stack") || "[]");
    frames.push({ src: el.getAttribute("data-src"), in: el.getAttribute("data-src-in") || undefined, id: el.id || undefined,
      type: el.getAttribute("data-type") || undefined,
      anchors: (el.getAttribute("data-anchors") || "").split(" ").filter(Boolean),
      isLine: el.hasAttribute("data-line"),
      component: el.getAttribute("data-component") || undefined });
    for (const f of frames) if (f.line === true) f.isLine = true;
    frames.forEach((f, i) => {
      const [line, column] = f.src.split(":").map(Number);
      Object.assign(f, { line, column, depth: i });
    });
    return frames;
  }

  const Picture = { load, renderPage, sourceOf, elementsAt, stackOf };
  global.Picture = Picture;
  if (typeof module === "object" && module.exports) module.exports = Picture;
})(typeof globalThis !== "undefined" ? globalThis : this);
