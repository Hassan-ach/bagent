// Fails when the page points at a missing file or anchor, or the data is broken.
import { existsSync, readFileSync } from 'node:fs';

process.chdir(new URL('.', import.meta.url).pathname);
const problems = [];
for (const name of ['index.html', '404.html']) {
  const html = readFileSync(name, 'utf8');
  for (const [, url] of html.matchAll(/(?:src|href|poster)="([^"]+)"/g)) {
    if (url.startsWith('#')) {
      if (!html.includes(`id="${url.slice(1)}"`)) problems.push(`no element for ${url}`);
    } else if (!url.startsWith('https://') && !existsSync(url)) problems.push(`missing file ${url}`);
  }
}
if (!existsSync('images/social.png')) problems.push('missing file images/social.png');
const catalog = new Function(readFileSync('data.js', 'utf8') + ';return CATALOG')();
const facets = [...Object.values(catalog.languages), ...Object.values(catalog.strategies), catalog.baseline];
for (const id of facets.flat()) if (!catalog.types[id]) problems.push(`no type for ${id}`);
if (problems.length) {
  console.error(problems.join('\n'));
  process.exit(1);
}
console.log('website: links, files and data are fine');
