// Tests of src/lib/highlight.mjs. They run highlight/, so they need Go. Run
// them with:
//
//   node --test "src/lib/*.test.mjs"

import assert from "node:assert/strict";
import { test } from "node:test";
import { codeHTML, collect, key, write } from "./highlight.mjs";

/** text returns the text of a block of HTML, as the copy button copies it. */
function text(html) {
  const code = /<code>([\s\S]*)<\/code>/.exec(html)?.[1] ?? "";
  return code
    .replace(/<[^>]+>/g, "")
    .replaceAll("&lt;", "<")
    .replaceAll("&gt;", ">")
    .replaceAll("&#34;", '"')
    .replaceAll("&#39;", "'")
    .replaceAll("&amp;", "&");
}

test("the key of a block is the key of highlight/main.go", () => {
  // TestKey of highlight/main_test.go checks the same key.
  assert.equal(
    key("sql", "select 1;"),
    "sql:354b7196c9ba5fb4b21cf615bb6ec4cd5c07503c34229feef033fc081a8c03f4"
  );
  assert.equal(key("sql", "select 1;\n\n"), key("sql", "select 1;"));
  assert.notEqual(key("sh", "select 1;"), key("sql", "select 1;"));
});

test("every block of go and sh is colored, and keeps its text", () => {
  write();
  for (const language of ["go", "sh"]) {
    assert.ok(
      collect().some((b) => b.language === language),
      `the pages have a block of ${language}`
    );
  }
  const blocks = collect().filter((b) => ["go", "sh"].includes(b.language));
  for (const b of blocks) {
    const html = codeHTML(b.language, b.text);
    assert.ok(html, `highlight.json holds the block ${JSON.stringify(b.text)}`);
    assert.equal(text(html), b.text);
  }
});

test("a block of yaml stays with Expressive Code", () => {
  write();
  const blocks = collect().filter((b) => b.language === "yaml");
  assert.ok(blocks.length > 0);
  for (const b of blocks) assert.equal(codeHTML(b.language, b.text), undefined);
});

test("a block that highlight.json does not hold has no HTML", () => {
  assert.equal(codeHTML("sql", "select " + Math.random()), undefined);
});

test("the code of each tutorial is colored, with the name of its file", () => {
  write();
  const blocks = collect().filter((b) => b.text.startsWith("// Command "));
  assert.ok(blocks.length > 0, "collect holds the code of the tutorials");
  for (const b of blocks) {
    const html = codeHTML("go", b.text, "main.go");
    assert.ok(html, "highlight.json holds the code of a tutorial");
    assert.match(html, /<span class="transit-code__title">main\.go<\/span>/);
    assert.equal(text(html), b.text);
  }
});
