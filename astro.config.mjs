// @ts-check
import { defineConfig } from "astro/config";
import { satteri } from "@astrojs/markdown-satteri";
import starlight from "@astrojs/starlight";
import starlightLinksValidator from "starlight-links-validator";
import { directives } from "./src/lib/directives.mjs";
import { highlight } from "./src/lib/highlight.mjs";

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
      description:
        "transit is tree-sitter in pure Go, with no cgo: incremental parsing, queries, injections and syntax highlighting, with 35 languages as Go packages.",
      favicon: "/favicon.svg",
      social: [{ icon: "github", label: "GitHub", href: "https://github.com/xo/transit" }],
      editLink: { baseUrl: "https://github.com/xo/transit-site/edit/main/" },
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
      expressiveCode: { themes: ["one-dark-pro"] },
      components: { Head: "./src/components/Head.astro" },
      // A link to a page that does not exist stops the build. A link to a file
      // of public/ passes. The editor at /admin/ is a directory of public/
      // that scripts/prepare.mjs makes, and the twins and llms.txt are
      // endpoints of src/pages/, so they are named here.
      plugins: [
        starlightLinksValidator({
          exclude: ({ link }) =>
            link === "/admin" ||
            link === "/admin/" ||
            link === "/llms.txt" ||
            link === "/llms-full.txt" ||
            link.endsWith(".md"),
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
