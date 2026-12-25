# D14. The home page starts with the layout of the share image

Status: Decided.

The maintainer asked on 2026-12-25 for the layout of the share image,
`public/og.png`, at the top of the home page.

- `src/components/Hero.astro` replaces the hero of Starlight. The name, the
  tagline, one line about transit and the buttons are at the left. Go code is
  at the right.
- The code is text that transit colors in the build (D9), and not a picture.
  It is `area.go`, the file that the recording of the page highlights.
- The page keeps the sidebar, the search and the light and dark themes. The
  code is dark in both themes, as each code block of the site is.
- When the column of the page is narrow, the code is below the buttons.
- The page stays a Markdown file (D4). Its front matter holds the title, the
  tagline and the buttons.
