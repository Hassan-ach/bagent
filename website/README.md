# bagent website

The presentation site, themed like the terminal dashboard. It is a package of its
own: plain HTML, CSS and JavaScript, no build step, no dependencies, and nothing in
the Go code uses it. The folder can move to another repository as it is.

```bash
cd website
npm run dev      # http://localhost:4321
npm run check    # links, files and data
```

| File | Content |
|---|---|
| `index.html` | the page |
| `style.css` | the dashboard palette and layout |
| `app.js` | the interactive demo and copy buttons |
| `data.js` | languages, strategies and baseline, copied from `catalog/` |
| `images/` | logo and dashboard captures |

`data.js`, the harness rules at the top of `app.js` and the captures are copies.
Refresh them when `catalog/facets.yaml`, `catalog/baseline.yaml` or the adapters change.

## Publish

Any static host works: upload this folder. Its links are relative, so a sub-path such as
`/bagent/` is fine.
