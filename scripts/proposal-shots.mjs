// Shots of every story of Proposals/<name>, at 1280 and 390 px, light and dark, into shots/proposals/<name>/.
// Usage: make proposal-shots NAME=reader-look (builds the workbench first). Needs Playwright, as installed for CI.
import { createServer } from 'node:http'
import { mkdirSync, readFileSync, existsSync } from 'node:fs'
import { extname, join } from 'node:path'
import { createRequire } from 'node:module'

const name = process.argv[2]
// FULL=1 shoots the whole page, for a proposal that scrolls.
const fullPage = process.env.FULL === '1'
if (!name) throw new Error('give the proposal name, such as reader-look')
const root = 'web/storybook-static'
const types = { '.html': 'text/html', '.js': 'text/javascript', '.css': 'text/css', '.json': 'application/json', '.svg': 'image/svg+xml', '.png': 'image/png', '.woff2': 'font/woff2' }
const server = createServer((req, res) => {
  const path = join(root, decodeURIComponent(new URL(req.url, 'http://x').pathname))
  const file = existsSync(path) && !path.endsWith('/') ? path : join(path, 'index.html')
  if (!existsSync(file)) return res.writeHead(404).end()
  res.writeHead(200, { 'content-type': types[extname(file)] ?? 'application/octet-stream' }).end(readFileSync(file))
}).listen(0, '127.0.0.1')
await new Promise((r) => server.once('listening', r))
const base = `http://127.0.0.1:${server.address().port}`
const ids = Object.keys(JSON.parse(readFileSync(join(root, 'index.json'), 'utf8')).entries).filter((id) =>
  id.startsWith(`proposals-${name}--`),
)
const { chromium } = createRequire(import.meta.url)('playwright')
const browser = await chromium.launch()
const out = join('shots/proposals', name)
mkdirSync(out, { recursive: true })
for (const id of ids)
  for (const width of [1280, 390])
    for (const theme of ['light', 'dark']) {
      const page = await browser.newPage({ viewport: { width, height: width > 1000 ? 800 : 844 }, deviceScaleFactor: 2 })
      await page.goto(`${base}/iframe.html?id=${id}&viewMode=story&globals=theme:${theme}`)
      await page.waitForLoadState('networkidle')
      await page.screenshot({ path: join(out, `${id.split('--')[1]}-${width}-${theme}.png`), fullPage })
      await page.close()
    }
await browser.close()
server.close()
console.log(`${ids.length * 4} shots in ${out}`)
