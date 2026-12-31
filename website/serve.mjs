// Local preview on http://localhost:4321 (PORT to change).
// node serve.mjs dist /bagent/ serves the built site the way GitHub Pages does.
import { createServer } from 'node:http';
import { readFile } from 'node:fs/promises';
import { extname, join, normalize } from 'node:path';
import { fileURLToPath } from 'node:url';

const [folder = '.', base = '/'] = process.argv.slice(2);
const root = join(fileURLToPath(new URL('.', import.meta.url)), folder);
const types = { '.html': 'text/html', '.css': 'text/css', '.js': 'text/javascript', '.svg': 'image/svg+xml', '.png': 'image/png', '.woff2': 'font/woff2' };
const port = Number(process.env.PORT) || 4321;

createServer(async (req, res) => {
  try {
    const url = decodeURIComponent(new URL(req.url, 'http://x').pathname);
    if (!url.startsWith(base)) throw new Error('outside the site');
    const path = normalize('/' + url.slice(base.length));
    const type = types[extname(path === '/' ? 'index.html' : path)];
    if (!type) throw new Error('not served');
    const body = await readFile(join(root, path === '/' ? 'index.html' : path));
    res.writeHead(200, { 'content-type': type.startsWith('text') ? `${type}; charset=utf-8` : type }).end(body);
  } catch {
    res.writeHead(404, { 'content-type': 'text/html; charset=utf-8' }).end(await readFile(join(root, '404.html')));
  }
}).listen(port, '127.0.0.1', () => console.log(`http://localhost:${port}${base}`));
