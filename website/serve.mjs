// Local preview on http://localhost:4321 (PORT to change).
// node serve.mjs dist /bagent/ serves the built site the way GitHub Pages does.
import { createServer } from 'node:http';
import { readFile } from 'node:fs/promises';
import { extname, join, normalize } from 'node:path';
import { fileURLToPath } from 'node:url';

const [folder = '.', base = '/'] = process.argv.slice(2);
const root = join(fileURLToPath(new URL('.', import.meta.url)), folder);
const types = { '.html': 'text/html', '.css': 'text/css', '.js': 'text/javascript', '.svg': 'image/svg+xml', '.png': 'image/png', '.jpg': 'image/jpeg', '.mp4': 'video/mp4', '.woff2': 'font/woff2' };
const port = Number(process.env.PORT) || 4321;

createServer(async (req, res) => {
  try {
    const url = decodeURIComponent(new URL(req.url, 'http://x').pathname);
    if (!url.startsWith(base)) throw new Error('outside the site');
    const path = normalize('/' + url.slice(base.length));
    const type = types[extname(path === '/' ? 'index.html' : path)];
    if (!type) throw new Error('not served');
    const body = await readFile(join(root, path === '/' ? 'index.html' : path));
    // Safari plays a video only if it can ask for parts of it.
    const range = /^bytes=(\d+)-(\d*)$/.exec(req.headers.range || '');
    if (range && Number(range[1]) < body.length) {
      const start = Number(range[1]);
      const end = Math.min(range[2] ? Number(range[2]) : Infinity, body.length - 1);
      res.writeHead(206, { 'content-type': type, 'content-range': `bytes ${start}-${end}/${body.length}` }).end(body.subarray(start, end + 1));
      return;
    }
    res.writeHead(200, { 'content-type': type.startsWith('text') ? `${type}; charset=utf-8` : type }).end(body);
  } catch {
    res.writeHead(404, { 'content-type': 'text/html; charset=utf-8' }).end(await readFile(join(root, '404.html')));
  }
}).listen(port, '127.0.0.1', () => console.log(`http://localhost:${port}${base}`));
