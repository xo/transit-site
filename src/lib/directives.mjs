// The directives of the pages, and their text for the Markdown twins of the
// pages. A page is Markdown with these leaf directives, each on a line of its
// own (D4):
//
//   ::cast[Caption]{name="tour"}
//   ::program{name="parse"}
//   ::languages
//   ::gallery
//   ::styles
//
// ::cast shows the recording public/casts/<name>.cast, which cmd/record
// writes (src/lib/cast.mjs). ::program shows the code of the tutorial
// tutorials/<name>/ and its expected output. ::languages shows the table of
// the languages, ::gallery shows the code sample of each language as the
// command transit draws it, and ::styles shows the styles. cmd/gen writes
// their data. A wrong directive stops the build. The functions of this file
// give the HTML of the site and the Markdown of the twins
// (src/pages/[...slug].md.ts), so both show the same facts. See
// docs/CONTENT.md.

import { existsSync, readFileSync } from "node:fs";
import { pathToFileURL } from "node:url";
import { castHTML, castMarkdown } from "./cast.mjs";

// The root of the repository. The build and the tests run there. Vite bundles
// this file for the endpoints of src/pages/, so a path relative to the file
// does not work.
const root = pathToFileURL(process.cwd() + "/");
const nameRE = /^[a-z0-9][a-z0-9-]*$/;

/** The address of the repository on GitHub, for the links to the files. */
export const repoURL = "https://github.com/xo/transit-site";

/** escape returns s with the characters that HTML reads replaced. */
export function escape(s) {
  return String(s)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

/** checkName throws when name is not the name of a recording or a tutorial. */
function checkName(directive, name, where) {
  if (!nameRE.test(name ?? "")) {
    throw new Error(`${where}: ::${directive} needs name="<name>", with a-z, 0-9 and -`);
  }
}

/** readGenerated reads a file of src/data/generated/, which cmd/gen writes. */
function readGenerated(file, where) {
  const url = new URL(`src/data/generated/${file}`, root);
  if (!existsSync(url)) {
    throw new Error(`${where}: src/data/generated/${file} does not exist. Run go run ./cmd/gen`);
  }
  return JSON.parse(readFileSync(url, "utf8"));
}

/** languages reads src/data/generated/languages.json. */
export function languages(where = "a page") {
  return readGenerated("languages.json", where);
}

/** styles reads src/data/generated/styles.json. */
export function styles(where = "a page") {
  return readGenerated("styles.json", where);
}

// stripEscapes removes the escape sequences of a terminal from a text, such
// as the colors that a program writes.
const escapeRE = /\x1b\[[0-9;?]*[A-Za-z]/g;

/** fence returns a code block of Markdown, with a fence longer than any run of backticks in text. */
function fence(lang, title, text) {
  const ticks = "`".repeat(Math.max(3, ...[...text.matchAll(/`+/g)].map((m) => m[0].length + 1)));
  const meta = title === "" ? "" : ` title="${title}"`;
  return `${ticks}${lang}${meta}\n${text.replace(/\n+$/, "")}\n${ticks}`;
}

/**
 * program reads the tutorial tutorials/<name>/: its main.go, and its
 * expected.txt without the escape sequences of a terminal.
 */
function program(name, where) {
  checkName("program", name, where);
  const dir = new URL(`tutorials/${name}/`, root);
  for (const f of ["main.go", "expected.txt"]) {
    if (!existsSync(new URL(f, dir))) {
      throw new Error(`${where}: tutorials/${name}/${f} does not exist`);
    }
  }
  const expected = readFileSync(new URL("expected.txt", dir), "utf8");
  return {
    code: readFileSync(new URL("main.go", dir), "utf8"),
    output: expected.replace(escapeRE, ""),
    colored: expected !== expected.replace(escapeRE, ""),
  };
}

/** The sentence before the output of a tutorial. */
function outputLead(colored) {
  const run = `In a module that requires \`github.com/xo/transit\`, \`go run .\` prints:`;
  return colored
    ? `${run} The output holds the escape sequences of the colors, which a terminal shows as colors, and this text leaves out.`
    : run;
}

/**
 * programMarkdown returns the code of a tutorial and its output as Markdown.
 * The code is read from the files, so a page never holds a copy.
 */
export function programMarkdown(name, where = "a page") {
  const p = program(name, where);
  return [
    fence("go", "main.go", p.code),
    `The program is [tutorials/${name}/main.go](${repoURL}/blob/main/tutorials/${name}/main.go). ` +
      outputLead(p.colored),
    fence("text", "Output", p.output),
  ].join("\n\n");
}

/**
 * programSite returns the code of a tutorial for a page of the site: the Go
 * code with the colors of transit, and the rest as Markdown.
 */
export function programSite(name, where = "a page") {
  const p = program(name, where);
  // The fence goes through the plugin of src/lib/highlight.mjs, which colors
  // it with transit and shows main.go in its bar.
  return [
    fence("go", "main.go", p.code),
    `The program is [tutorials/${name}/main.go](${repoURL}/blob/main/tutorials/${name}/main.go). ` +
      outputLead(p.colored),
    fence("text", "Output", p.output),
  ].join("\n\n");
}

/** list returns the items of a list as code, separated by commas, or "". */
function list(items) {
  return items.map((s) => `\`${s}\``).join(", ");
}

/** sourceLink returns the source of a grammar as a Markdown link. */
function sourceLink(url) {
  if (url === "https://github.com/xo/transit") return "written by xo";
  return `[${url.replace("https://github.com/", "")}](${url})`;
}

/** languagesMarkdown returns the table of the languages, by group. */
export function languagesMarkdown(where) {
  const data = languages(where);
  const out = [
    `The command \`transit\` ${data.version} highlights ${data.languages.length} languages. ` +
      "Each language is a Go package, and a program imports only the packages that it parses.",
  ];
  for (const group of groups(data.languages)) {
    out.push("", `## ${group.name}`, "");
    out.push("| Language | Go package | Grammar | Aliases and extensions |");
    out.push("| --- | --- | --- | --- |");
    for (const l of group.languages) {
      const names = list([...l.aliases, ...l.extensions]);
      out.push(
        `| [${l.name}](/guides/languages/#${l.name}) | \`${l.package}\` | ${sourceLink(l.source).replace("written by ", "")} | ${names} |`
      );
    }
  }
  return out.join("\n");
}

/** groups returns the languages by group, in the order of the first language of each group. */
function groups(all) {
  const order = [
    "Programming languages",
    "SQL",
    "Other query languages",
    "Markup and templates",
    "Data and configuration",
  ];
  return order
    .map((name) => ({ name, languages: all.filter((l) => l.group === name) }))
    .filter((g) => g.languages.length > 0);
}

/**
 * galleryParts returns a section for each language: its heading, and a line
 * with its package. The twin shows the text of the code sample after it, and
 * the site shows the image of the sample, with the text in the alternative
 * of the image.
 */
function galleryParts(where) {
  const data = languages(where);
  return data.languages.map((l) => ({
    l,
    head:
      `### ${l.name}\n\n` +
      `Package \`${l.package}\`. Grammar: ${sourceLink(l.source)}.` +
      (l.extensions.length ? ` Files: ${list(l.extensions)}.` : "") +
      ` Highlight a file with \`transit -l ${l.name} FILE\`.`,
  }));
}

/** galleryMarkdown returns the gallery as Markdown, with the text of each sample. */
export function galleryMarkdown(where) {
  return galleryParts(where)
    .map(({ l, head }) => `${head}\n\n${fence(l.name, "", l.sample)}`)
    .join("\n\n");
}

/** gallerySite returns the gallery for the site, with the image of each sample. */
export function gallerySite(where) {
  return galleryParts(where)
    .map(({ l, head }) => {
      const img =
        `<figure class="transit-gallery not-content"><img src="/gallery/${l.name}.svg" loading="lazy" ` +
        // The build parses this HTML again as Markdown, where a blank line
        // ends a block of HTML, so the newlines of the text are entities.
        `alt="${escape(`The code sample of ${l.name}, highlighted by transit in the styles onedark and github:\n${l.sample}`).replaceAll("\n", "&#10;")}" />` +
        `<figcaption>The sample of ${escape(l.name)} in the styles onedark and github. ` +
        `<a href="/gallery/${l.name}.svg">Open the SVG image</a>.</figcaption></figure>`;
      return `${head}\n\n${img}`;
    })
    .join("\n\n");
}

/** stylesMarkdown returns the list of the styles. */
export function stylesMarkdown(where) {
  const data = styles(where);
  return (
    `The package \`github.com/xo/transit/styles\` ${data.version} holds ${data.styles.length} styles. ` +
    "Each name below links to an image of the code sample of Go in that style.\n\n" +
    data.styles.map((s) => `- [${s}](/styles/${s}.svg)`).join("\n")
  );
}

/** stylesSite returns the styles for the site: a grid of the image of each style. */
export function stylesSite(where) {
  const data = styles(where);
  const items = data.styles
    .map(
      (s) =>
        `<li id="style-${escape(s)}"><a href="/styles/${escape(s)}.svg"><img src="/styles/${escape(s)}.svg" loading="lazy" ` +
        `alt="The code sample of Go in the style ${escape(s)}" /></a><code>${escape(s)}</code></li>`
    )
    .join("");
  return (
    `<p>The package <code>github.com/xo/transit/styles</code> ${escape(data.version)} holds ${data.styles.length} styles. ` +
    `Each image is the code sample of Go in one style, as <code>transit preview -f svg --styles NAME go</code> draws it.</p>` +
    `<ul class="transit-styles not-content">${items}</ul>`
  );
}

// The directives that expand replaces, and the regular expression of a line
// that holds one.
const directiveRE =
  /^::(cast|program|languages|gallery|styles)(?:\[([^\]]*)\])?(?:\{([^}]*)\})?[ \t]*$/gm;

/**
 * expand returns the Markdown of a page with each directive replaced by its
 * Markdown, for the twins of the pages and for llms-full.txt.
 */
export function expand(markdown, where) {
  return markdown.replace(directiveRE, (_, directive, caption = "", attrs = "") => {
    const name = /name="([^"]*)"/.exec(attrs)?.[1] ?? "";
    switch (directive) {
      case "cast":
        return castMarkdown(name, caption, where);
      case "program":
        return programMarkdown(name, where);
      case "languages":
        return languagesMarkdown(where);
      case "gallery":
        return galleryMarkdown(where);
      default:
        return stylesMarkdown(where);
    }
  });
}

/**
 * The Satteri plugin of the directives.
 *
 * @returns {NonNullable<import("@astrojs/markdown-satteri").SatteriProcessorOptions["mdastPlugins"]>[number]}
 */
export function directives() {
  return {
    name: "transit-directives",
    leafDirective(node, ctx) {
      const where = ctx.fileURL ? decodeURIComponent(new URL(ctx.fileURL).pathname) : "a page";
      const name = node.attributes?.name ?? "";
      switch (node.name) {
        case "cast":
          return {
            type: "html",
            value: castHTML(name, ctx.textContent(node).trim(), node.attributes ?? {}, where),
          };
        case "program":
          return { raw: programSite(name, where), mdxExpressions: false };
        case "languages":
          return { raw: languagesMarkdown(where), mdxExpressions: false };
        case "gallery":
          return { raw: gallerySite(where), mdxExpressions: false };
        case "styles":
          return { type: "html", value: stylesSite(where) };
      }
    },
  };
}
