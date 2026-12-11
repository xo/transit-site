// The editor components of the site, for the Markdown body of a page. Each
// one turns a block of the Markdown into a form and back. Each block is the
// one that a plugin of src/lib/ reads.

// ::cast[caption]{name="tour"}, which src/lib/directives.mjs reads.
const castRE = /^::cast\[([^\]\n]*)\]\{name="([a-z0-9-]+)"(?: poster="(\d{1,2}:\d{2})")?\}$/m;

/** escape returns s with the characters that HTML reads replaced. */
function escape(s) {
  return String(s ?? "")
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

CMS.registerEditorComponent({
  id: "cast",
  label: "Recording",
  fields: [
    {
      name: "name",
      label: "Recording (the file name in public/casts, without .cast)",
      widget: "string",
      pattern: ["^[a-z0-9][a-z0-9-]*$", "Use a-z, 0-9 and -"],
    },
    { name: "caption", label: "Caption", widget: "string", required: false },
    {
      name: "poster",
      label: "Frame to show before it plays (M:SS)",
      widget: "string",
      required: false,
      pattern: ["^(\\d{1,2}:\\d{2})?$", "Use M:SS, such as 0:12"],
    },
  ],
  pattern: castRE,
  fromBlock: (match) => ({ caption: match[1], name: match[2], poster: match[3] ?? "" }),
  toBlock: ({ name, caption, poster }) =>
    `::cast[${(caption ?? "").replaceAll("]", "")}]{name="${name}"` +
    (poster ? ` poster="${poster}"` : "") +
    "}",
  toPreview: ({ name, caption }) =>
    `<p><strong>Recording ${escape(name)}</strong>: ${escape(caption)}</p>`,
});

// ::program{name="query"}, which src/lib/directives.mjs reads.
CMS.registerEditorComponent({
  id: "program",
  label: "Program of a tutorial",
  fields: [
    {
      name: "name",
      label: "Program (the folder in tutorials/, such as query)",
      widget: "string",
      pattern: ["^[a-z0-9][a-z0-9-]*$", "Use a-z, 0-9 and -"],
    },
  ],
  pattern: /^::program\{name="([a-z0-9-]+)"\}$/m,
  fromBlock: (match) => ({ name: match[1] }),
  toBlock: ({ name }) => `::program{name="${name ?? ""}"}`,
  toPreview: ({ name }) =>
    `<p><strong>The program tutorials/${escape(name)}/main.go and its output</strong></p>`,
});

// ::languages, ::gallery and ::styles, which src/lib/directives.mjs reads
// from the files that cmd/gen writes.
for (const [id, label] of [
  ["languages", "Tables of the languages"],
  ["gallery", "Images of the code samples"],
  ["styles", "Grid of the styles"],
]) {
  CMS.registerEditorComponent({
    id,
    label,
    fields: [],
    pattern: new RegExp(`^::${id}$`, "m"),
    fromBlock: () => ({}),
    toBlock: () => `::${id}`,
    toPreview: () => `<p><strong>${escape(label)}</strong></p>`,
  });
}
