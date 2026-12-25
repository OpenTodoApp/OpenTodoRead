import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { execFileSync } from 'node:child_process'
import { readdirSync, readFileSync } from 'node:fs'
import type { Plugin } from 'vite'
import { defineConfig } from 'vitest/config'

/** "0.1.0 (658c1d0)": the version, and which commit when that is known. An image is built without the repository. */
function version() {
  const { version } = JSON.parse(readFileSync('package.json', 'utf8')) as { version: string }
  let commit = process.env.SOURCE_COMMIT ?? ''
  try {
    commit ||= execFileSync('git', ['rev-parse', 'HEAD'], { encoding: 'utf8', stdio: ['ignore', 'pipe', 'ignore'] })
  } catch {
    /* not a repository */
  }
  return /^[0-9a-f]{7}/.test(commit) ? `${version} (${commit.slice(0, 7)})` : version
}

const pdfjs = 'node_modules/pdfjs-dist'
/** Its version is in the address, as what is under assets/ is kept for good. */
const pdfjsFiles = `assets/pdfjs-${(JSON.parse(readFileSync(`${pdfjs}/package.json`, 'utf8')) as { version: string }).version}`

/** What PDF.js asks for by name while it draws a page: character maps, the fonts a PDF may leave out, and the decoders of
 * two kinds of image, in JavaScript as the security policy runs no WebAssembly. Their licences come along. */
function pdfFiles(): Plugin {
  const wanted = { cmaps: /./, standard_fonts: /./, wasm: /_nowasm_fallback\.js$|^LICENSE_.*(JBIG2|OPENJPEG)$/ }
  const files = Object.entries(wanted).flatMap(([dir, names]) =>
    readdirSync(`${pdfjs}/${dir}`)
      .filter((name) => names.test(name))
      .map((name) => `${dir}/${name}`),
  )
  return {
    name: 'pdf-files',
    generateBundle() {
      for (const file of files)
        this.emitFile({ type: 'asset', fileName: `${pdfjsFiles}/${file}`, source: readFileSync(`${pdfjs}/${file}`) })
    },
    configureServer(server) {
      server.middlewares.use(`/${pdfjsFiles}`, (req, res, next) => {
        const file = files.find((f) => `/${f}` === req.url)
        if (!file) return next()
        if (file.endsWith('.js')) res.setHeader('Content-Type', 'text/javascript')
        res.end(readFileSync(`${pdfjs}/${file}`))
      })
    },
  }
}

export default defineConfig({
  define: { __APP_VERSION__: JSON.stringify(version()), __PDFJS_FILES__: JSON.stringify(pdfjsFiles) },
  plugins: [react(), tailwindcss(), pdfFiles()],
  // `npm run dev` talks to a server on its usual port.
  server: {
    fs: { allow: ['..'] }, // the guide is in docs/guide
    proxy: { '/api': { target: 'http://127.0.0.1:8080', changeOrigin: false } },
  },
  test: { environment: 'jsdom', include: ['src/**/*.test.{ts,tsx}'] },
})
