// llms.txt: the index of the site for agents, with a link to the Markdown
// twin of each page. See https://llmstxt.org and src/lib/twins.ts.
import type { APIRoute } from "astro";
import { groups, pages, twinPath } from "../lib/twins";

export const GET: APIRoute = async ({ site }) => {
  const base = site ?? new URL("https://transit.xoxo.sh");
  const all = await pages();
  const lines = [
    "# transit",
    "",
    "> transit is a pure Go port of tree-sitter, with no cgo. It parses code incrementally, runs queries, finds injections and highlights 117 languages, each a Go package. A program that imports it needs only the Go toolchain.",
    "",
    "Each link below is the Markdown of a page. Each tutorial holds a complete program and its expected output. The API reference is at https://pkg.go.dev/github.com/xo/transit. The code is at https://github.com/xo/transit. /llms-full.txt holds every page in one file.",
  ];
  for (const [label, dir] of groups) {
    const inGroup = all.filter((p) => p.id.startsWith(dir + "/"));
    if (inGroup.length === 0) continue;
    lines.push("", `## ${label}`, "");
    for (const p of inGroup) {
      const desc = p.data.description ? `: ${p.data.description}` : "";
      lines.push(`- [${p.data.title}](${new URL(twinPath(p), base)})${desc}`);
    }
  }
  return new Response(lines.join("\n") + "\n", {
    headers: { "Content-Type": "text/plain; charset=utf-8" },
  });
};
