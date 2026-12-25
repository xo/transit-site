// @ts-check
import { readFileSync } from "node:fs";
import { defineConfig } from "astro/config";
import { satteri } from "@astrojs/markdown-satteri";
import starlight from "@astrojs/starlight";
import starlightLinksValidator from "starlight-links-validator";
import { directives } from "./src/lib/directives.mjs";
import { highlight } from "./src/lib/highlight.mjs";

// The languages of transit, which cmd/gen writes.
const { languages } = JSON.parse(readFileSync("src/data/generated/languages.json", "utf8"));

// SITE_URL is the address that the build is published at.
const site = process.env.SITE_URL ?? "https://transit.xoxo.sh";

export default defineConfig({
  site,
  trailingSlash: "ignore",
  output: "static",
  build: { format: "directory" },
  markdown: {
    processor: satteri({ mdastPlugins: [directives(), highlight()] }),
  },
  // The bundle of ghostty-web, which plays the recordings, holds its
  // WebAssembly module and is larger than the 500 kB at which Vite warns. A
  // page loads it only when it has a recording (D8).
  vite: { build: { chunkSizeWarningLimit: 1000 } },
  integrations: [
    starlight({
      title: "transit",
      description: `transit is tree-sitter in pure Go, with no cgo: incremental parsing, queries, injections and syntax highlighting, with ${languages.length} languages as Go packages.`,
      favicon: "/favicon.svg",
      social: [{ icon: "github", label: "GitHub", href: "https://github.com/xo/transit" }],
      customCss: ["./src/styles/site.css"],
      // The image that a link to any page shows when it is shared, which
      // scripts/og.mjs makes (D11). Starlight writes the other tags of Open
      // Graph and the card of X from the title and the description of the
      // page.
      head: [
        { tag: "meta", attrs: { property: "og:image", content: new URL("/og.png", site).href } },
        { tag: "meta", attrs: { property: "og:image:width", content: "1200" } },
        { tag: "meta", attrs: { property: "og:image:height", content: "630" } },
        {
          tag: "meta",
          attrs: {
            property: "og:image:alt",
            content: "Go code highlighted by transit, tree-sitter in pure Go",
          },
        },
      ],
      // The code blocks have the colors of onedark, the default style of the
      // command transit. transit colors the blocks of the languages that it
      // has a grammar for, with src/lib/highlight.mjs (D9). Expressive Code
      // colors the others with the same theme of Shiki, so that every code
      // block looks the same.
      expressiveCode: { themes: ["one-dark-pro"], styleOverrides: { borderRadius: "0.5rem" } },
      components: {
        Head: "./src/components/Head.astro",
        Hero: "./src/components/Hero.astro",
      },
      // A link to a page that does not exist stops the build. A link to a file
      // of public/ passes. The twins and llms.txt are endpoints of
      // src/pages/, so they are named here.
      plugins: [
        starlightLinksValidator({
          exclude: ({ link }) =>
            link === "/llms.txt" || link === "/llms-full.txt" || link.endsWith(".md"),
        }),
      ],
      sidebar: [
        { label: "Get started", items: [{ autogenerate: { directory: "start" } }] },
        { label: "Tutorials", items: [{ autogenerate: { directory: "tutorials" } }] },
        { label: "Guides", items: [{ autogenerate: { directory: "guides" } }] },
        { label: "Project", items: [{ autogenerate: { directory: "project" } }] },
      ],
    }),
  ],
});
