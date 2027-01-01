# bagent website

The presentation site, themed like the terminal dashboard. It is a package of its
own: plain HTML, CSS and JavaScript, no dependencies, and nothing in the Go code
uses it. The folder can move to another repository as it is.

```bash
cd website
npm run dev      # http://localhost:4321
npm run check    # links, files and data
npm run preview  # the built site, under /bagent/ as on GitHub Pages
```

| File | Content |
|---|---|
| `index.html` | the page |
| `style.css` | the dashboard palette and layout |
| `app.js` | the interactive demo and copy buttons |
| `data.js` | languages, strategies and baseline, copied from `catalog/` |
| `404.html` | the page for missing addresses |
| `build.mjs` | prepares `dist/`: inlines the CSS, adds the absolute links for search and social sites |
| `images/` | logo, dashboard captures and the social preview |
| `video/` | the intro and its poster; the video is a copy of `assets/bagent-intro.mp4` |
| `fonts/` | JetBrains Mono, latin subset, under the SIL Open Font License |

`data.js`, the harness rules at the top of `app.js` and the captures are copies.
Refresh them when `catalog/facets.yaml`, `catalog/baseline.yaml` or the adapters change.

## Publish on GitHub Pages

1. In the repository, open **Settings > Pages** and set **Source** to **GitHub Actions**.
2. Run the **Website** workflow from the Actions tab.

After that, every change to `website/` on `main` is published. Until Pages is on, the
workflow only checks the site. The address comes from GitHub, so forks and custom domains
work without changes.

For another host, run `SITE_URL=https://example.com npm run build` and upload `dist/`.
