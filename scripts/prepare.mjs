// Runs before `astro dev` and `astro build`. It writes
// src/data/generated/highlight.json: the code blocks of the pages, colored by
// the program highlight/ with transit (D9). See src/lib/highlight.mjs.
//
//   node scripts/prepare.mjs

import { write as writeHighlight } from "../src/lib/highlight.mjs";

const colored = writeHighlight();
console.log(`highlight: colored ${colored} code blocks with transit`);
