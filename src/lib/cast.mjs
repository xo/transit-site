// The recordings of the site. A page names a recording with a leaf directive
// on a line of its own (src/lib/directives.mjs):
//
//   ::cast[Highlight a file in a terminal]{name="tour"}
//
// The label in brackets is the caption, and name is the file
// public/casts/<name>.cast, which cmd/record writes from the script
// recordings/<name>.yml. An optional poster="0:12" shows the frame at that
// time before the recording plays. castHTML turns the directive into a figure
// that src/scripts/cast.ts fills with the player, and castMarkdown into the
// text of the Markdown twin. Both list the commands that the recording types,
// from its script, so that a reader who does not play it, and an agent, read
// what it shows. A missing recording stops the build. When the script names
// downloads, the figure links to its files in public/downloads/<name>/. See
// docs/RECORDING.md. The player has the class not-content, which keeps out
// the Markdown styles of Starlight.

import { existsSync, readdirSync, readFileSync } from "node:fs";
import { pathToFileURL } from "node:url";
import { parse } from "yaml";

// The root of the repository, where the build and the tests run.
const root = pathToFileURL(process.cwd() + "/");
const nameRE = /^[a-z0-9][a-z0-9-]*$/;
const posterRE = /^\d{1,2}:\d{2}$/;

/** escape returns s with the characters that HTML reads replaced. */
function escape(s) {
  return String(s)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

/** downloads returns the names of the files of the example of a recording, which cmd/record copies to public/downloads/<name>/. */
function downloads(name) {
  const dir = new URL(`public/downloads/${name}/`, root);
  return existsSync(dir) ? readdirSync(dir).sort() : [];
}

/**
 * recording checks a recording, and returns its title and the commands that
 * its script types, in order.
 */
export function recording(name, where = "a page") {
  if (!nameRE.test(name ?? "")) {
    throw new Error(`${where}: ::cast needs name="<recording>", with a-z, 0-9 and -`);
  }
  if (!existsSync(new URL(`public/casts/${name}.cast`, root))) {
    throw new Error(
      `${where}: public/casts/${name}.cast does not exist. Run bash scripts/record.sh ${name}`
    );
  }
  const script = new URL(`recordings/${name}.yml`, root);
  if (!existsSync(script)) {
    throw new Error(`${where}: recordings/${name}.yml does not exist`);
  }
  const s = parse(readFileSync(script, "utf8"));
  const commands = (s.steps ?? [])
    .filter((step) => step.type !== undefined)
    .map((step) => String(step.type));
  return { title: s.title ?? name, commands };
}

/** castHTML returns the figure of a recording. */
export function castHTML(name, caption, attributes, where) {
  const r = recording(name, where);
  const poster = attributes.poster ?? "";
  if (poster !== "" && !posterRE.test(poster)) {
    throw new Error(`${where}: ::cast poster must be M:SS, not ${poster}`);
  }
  const src = `/casts/${name}.cast`;
  const attrs = [`class="transit-cast"`, `data-cast="${src}"`];
  if (poster !== "") attrs.push(`data-poster="npt:${poster}"`);
  const label = caption === "" ? r.title : caption;
  const files = downloads(name)
    .map((f) => `<a href="/downloads/${name}/${escape(f)}" download><code>${escape(f)}</code></a>`)
    .join(", ");
  const commands = r.commands.map((c) => `<li><code>${escape(c)}</code></li>`).join("");
  return (
    `<figure ${attrs.join(" ")}>` +
    `<div class="transit-cast__player not-content"><a href="${src}">${escape(label)}</a></div>` +
    `<figcaption>${escape(label)}</figcaption>` +
    (commands === ""
      ? ""
      : `<details class="transit-cast__commands"><summary>The commands of the recording</summary><ol>${commands}</ol></details>`) +
    (files === ""
      ? ""
      : `<p class="transit-cast__downloads">Download the files of the example: ${files}.</p>`) +
    `</figure>`
  );
}

/** castMarkdown returns the text of a recording for a Markdown twin. */
export function castMarkdown(name, caption, where) {
  const r = recording(name, where);
  const lines = [
    `Recording: ${caption || r.title}. It is a terminal recording in the asciicast v2 format, at /casts/${name}.cast. It types these commands:`,
    "",
  ];
  r.commands.forEach((c, i) => lines.push(`${i + 1}. \`${c}\``));
  const files = downloads(name);
  if (files.length > 0) {
    lines.push(
      "",
      `The files of the example: ${files.map((f) => `/downloads/${name}/${f}`).join(", ")}.`
    );
  }
  return lines.join("\n");
}
