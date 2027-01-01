// Prepares dist/ for a static host. SITE_URL is the public address; GitHub Pages
// passes its own. It fills the absolute links that search and social sites need.
import { cpSync, mkdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs';

process.chdir(new URL('.', import.meta.url).pathname);
const site = (process.env.SITE_URL || 'https://hassan-ach.github.io/bagent').replace(/\/+$/, '');
if (!/^https?:\/\/[\w.:/~-]+$/.test(site)) throw new Error(`SITE_URL is not a plain web address: ${site}`);

rmSync('dist', { recursive: true, force: true });
mkdirSync('dist');
for (const path of ['images', 'video', 'fonts', 'app.js', 'data.js']) cpSync(path, `dist/${path}`, { recursive: true });

// The stylesheet is small: inlined, the page needs no second request to paint.
const css = readFileSync('style.css', 'utf8');
const page = name => {
  const html = readFileSync(name, 'utf8');
  const link = '<link rel="stylesheet" href="style.css">';
  if (!html.includes(link)) throw new Error(`${name} does not load style.css`);
  return html.replace(link, () => `<style>\n${css}</style>`);
};
const title = 'bagent: set up all your coding agents from one catalog';
const text = 'Pick skills, agents, commands and rules once. bagent writes them for OpenCode, Claude Code, Codex, Cursor and Gemini.';
const social = `<link rel="canonical" href="${site}/">
<meta property="og:type" content="website">
<meta property="og:url" content="${site}/">
<meta property="og:title" content="${title}">
<meta property="og:description" content="${text}">
<meta property="og:image" content="${site}/images/social.png">
<meta property="og:image:width" content="1200">
<meta property="og:image:height" content="630">
<meta property="og:image:alt" content="The bagent logo above the words: one catalog for all your coding agents">
<meta name="twitter:card" content="summary_large_image">
</head>`;
writeFileSync('dist/index.html', page('index.html').replace('</head>', () => social));
// A missing page can be at any depth, so its links start from the site's address.
writeFileSync('dist/404.html', page('404.html').replace('<head>', () => `<head>\n<base href="${site}/">`));
console.log(`dist/ is ready for ${site}/`);
