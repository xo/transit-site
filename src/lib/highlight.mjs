// The code blocks of the pages, colored by the grammars of transit and its
// style onedark (D9). scripts/prepare.mjs calls write before each build: it
// collects every code block of the pages and the code of each tutorial, runs
// the program highlight/, and writes src/data/generated/highlight.json.
// highlight/ colors the languages that it has a grammar for and leaves out
// the others. The Satteri plugin of this file, and ::program of
// src/lib/directives.mjs, then show each block that the file holds with its
// colored lines. A
// block that the file does not hold, such as a block of yaml or a page that
// the dev server reloads, keeps the colors of Expressive Code. See
// docs/CONTENT.md.

import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import { existsSync, readdirSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";
import { markdownToMdast } from "satteri";

// The root of the repository, where the build and the tests run.
const root = pathToFileURL(process.cwd() + "/");
const outFile = "src/data/generated/highlight.json";

/** The code at the top of the home page, which src/components/Hero.astro shows. */
export const heroCode = "public/downloads/tour/area.go";

/** normalize returns a text without its last newlines, as a code block holds it. */
export function normalize(text) {
  return text.replace(/\n+$/, "");
}

/**
 * key returns the key of a block in highlight.json: the language of its
 * fence, a colon, and the SHA-256 of its text. highlight/main.go computes the
 * same key.
 */
export function key(language, text) {
  return `${language}:${createHash("sha256").update(normalize(text)).digest("hex")}`;
}

/** escape returns s with the characters that HTML reads replaced. */
function escape(s) {
  return String(s)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

/** files returns the paths of the files under dir, relative to the root, with the extension. */
function files(dir, ext) {
  const path = fileURLToPath(new URL(dir, root));
  if (!existsSync(path)) return [];
  return readdirSync(path, { recursive: true })
    .map(String)
    .filter((f) => f.endsWith(ext))
    .map((f) => join(dir, f));
}

/** codeNodes appends the code nodes of an mdast tree that have a language to out. */
function codeNodes(node, out) {
  if (node.type === "code" && node.lang) out.push(node);
  for (const child of node.children ?? []) codeNodes(child, out);
  return out;
}

/**
 * collect returns every code block of the pages that has a language, the
 * code of each tutorial and the code of the hero, once. It parses the Markdown with the parser of the
 * build, so a block has the text that the plugins see.
 */
export function collect() {
  const blocks = new Map();
  const add = (md, features) => {
    for (const node of codeNodes(markdownToMdast(md, { position: false, features }), [])) {
      blocks.set(key(node.lang, node.value), { language: node.lang, text: normalize(node.value) });
    }
  };
  for (const f of files("src/content/docs/", ".md")) {
    add(readFileSync(fileURLToPath(new URL(f, root)), "utf8"), {
      directive: true,
      frontmatter: true,
    });
  }
  // The code of the tutorials, which ::program shows, and of the hero.
  for (const f of [...files("tutorials/", "main.go"), heroCode]) {
    const text = readFileSync(fileURLToPath(new URL(f, root)), "utf8");
    blocks.set(key("go", text), { language: "go", text: normalize(text) });
  }
  return [...blocks.values()];
}

/**
 * write runs highlight/ with every code block of the pages, and writes
 * highlight.json. It returns the number of blocks that highlight/ colored.
 */
export function write() {
  const out = execFileSync("go", ["run", "./highlight"], {
    cwd: fileURLToPath(root),
    input: JSON.stringify(collect()),
    env: { ...process.env, GOWORK: "off" },
    maxBuffer: 64 << 20,
  });
  writeFileSync(fileURLToPath(new URL(outFile, root)), out);
  cache = undefined;
  return Object.keys(JSON.parse(String(out)).blocks).length;
}

let cache;

/** data returns highlight.json, or undefined when no build has written it. */
function data() {
  if (cache === undefined) {
    const file = new URL(outFile, root);
    cache = existsSync(file) ? JSON.parse(readFileSync(file, "utf8")) : null;
  }
  return cache ?? undefined;
}

/** lines returns the colored lines of a code block as HTML, or undefined. */
export function lines(language, text) {
  return data()?.blocks[key(language, text)];
}

// The languages of a shell. Expressive Code draws a block of one of them in
// the frame of a terminal, with a bar at the top, and so does codeHTML.
const terminals = new Set(["sh", "bash"]);

/**
 * codeHTML returns a code block with the colors of transit, or undefined
 * when highlight.json does not hold it. title is the name of a file, or "".
 * The block has the frame and the copy button of Expressive Code, and
 * src/scripts/code.ts copies the text.
 */
export function codeHTML(language, text, title = "") {
  const colored = lines(language, text);
  if (!colored) return undefined;
  const terminal = terminals.has(language) && title === "";
  const bar = terminal
    ? `<figcaption class="transit-code__bar"><span class="sr-only">Terminal window</span></figcaption>`
    : title !== ""
      ? `<figcaption class="transit-code__bar transit-code__bar--titled"><span class="transit-code__title">${escape(title)}</span></figcaption>`
      : "";
  return (
    `<figure class="transit-code${terminal || title !== "" ? " transit-code--framed" : ""} not-content">` +
    bar +
    `<pre class="transit-code__pre" data-language="${escape(language)}" tabindex="0"><code>${colored.join("\n")}</code></pre>` +
    `<div class="transit-code__copy"><span class="transit-code__feedback" aria-live="polite"></span>` +
    `<button type="button" title="Copy to clipboard" aria-label="Copy to clipboard"></button></div>` +
    `</figure>`
  );
}

/**
 * The Satteri plugin that shows a code block with the colors of transit
 * (D9). A block that highlight.json does not hold stays with Expressive Code.
 * A block may name a file after its language, as title="main.go".
 *
 * @returns {NonNullable<import("@astrojs/markdown-satteri").SatteriProcessorOptions["mdastPlugins"]>[number]}
 */
export function highlight() {
  return {
    name: "transit-highlight",
    code(node) {
      if (!node.lang) return;
      const title = /^title="([^"]*)"$/.exec(node.meta ?? "")?.[1];
      if (node.meta && title === undefined) return;
      const html = codeHTML(node.lang, node.value, title ?? "");
      if (html) return { type: "html", value: html };
    },
  };
}
