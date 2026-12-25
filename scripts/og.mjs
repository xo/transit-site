// Makes public/og.png, the image that a link to a page of the site shows
// when it is shared (D11). It draws the name and the tagline of transit
// beside the code sample of Go in the style onedark, from the image that
// cmd/gen writes in public/gallery/go.svg. Run it in the repository root
// after go run ./cmd/gen, and commit the image:
//
//   node scripts/og.mjs

import { readFile } from "node:fs/promises";
import sharp from "sharp";

const width = 1200;
const height = 630;
const { languages } = JSON.parse(await readFile("src/data/generated/languages.json", "utf8"));

// The first tile of the image of the gallery is the sample in onedark. Its
// width is about half of the image.
const gallery = await readFile("public/gallery/go.svg", "utf8");
const size = /width="(\d+)" height="(\d+)"/.exec(gallery);
if (!size) throw new Error("public/gallery/go.svg has no size");
const [gw, gh] = [Number(size[1]), Number(size[2])];
// The tile drops the gray background of the image, and its style sheet
// names text in its own element only, so that it does not size the text
// of the tagline.
const tile = gallery
  .replace(/<rect width="100%" height="100%" fill="#[0-9a-f]+"\/>/, "")
  .replace(
    /^<svg[^>]*>/,
    `<svg xmlns="http://www.w3.org/2000/svg" x="560" y="40" width="${(gw / 2) * (550 / (gw / 2))}" height="${gh * (550 / (gw / 2))}" viewBox="0 0 ${gw / 2} ${gh}">`
  );

const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="${width}" height="${height}" viewBox="0 0 ${width} ${height}">
<rect width="100%" height="100%" fill="#1b1d23"/>
<text x="60" y="190" fill="#e6e6e6" style="font-family:DejaVu Sans, sans-serif;font-size:96px;font-weight:bold">transit</text>
<text x="62" y="260" fill="#56b6c2" style="font-family:DejaVu Sans, sans-serif;font-size:36px">tree-sitter in pure Go</text>
<text x="62" y="330" fill="#abb2bf" style="font-family:DejaVu Sans, sans-serif;font-size:26px">No cgo. Incremental parsing,</text>
<text x="62" y="368" fill="#abb2bf" style="font-family:DejaVu Sans, sans-serif;font-size:26px">queries, injections and</text>
<text x="62" y="406" fill="#abb2bf" style="font-family:DejaVu Sans, sans-serif;font-size:26px">highlighting of ${languages.length} languages.</text>
<text x="62" y="560" fill="#7f848e" style="font-family:DejaVu Sans Mono, monospace;font-size:24px">transit.xoxo.sh</text>
${tile}
</svg>`;

await sharp(Buffer.from(svg)).png({ compressionLevel: 9 }).toFile("public/og.png");
console.log("og: wrote public/og.png");
