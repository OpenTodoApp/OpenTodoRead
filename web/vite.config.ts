import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { execFileSync } from 'node:child_process'
import { readFileSync } from 'node:fs'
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

export default defineConfig({
  define: { __APP_VERSION__: JSON.stringify(version()) },
  plugins: [react(), tailwindcss()],
  // `npm run dev` talks to a server on its usual port.
  server: {
    fs: { allow: ['..'] }, // the guide is in docs/guide
    proxy: { '/api': { target: 'http://127.0.0.1:8080', changeOrigin: false } },
  },
  test: { environment: 'jsdom', include: ['src/**/*.test.{ts,tsx}'] },
})
