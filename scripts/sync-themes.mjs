// Copies OpenTodo's themes and theme code into Read, so that both apps read the same documents and give them the same
// colours. Nothing it writes is edited by hand. Needs a checkout of OpenTodo with web/node_modules installed:
//
//   node scripts/sync-themes.mjs ../OpenTodo
import { execFileSync } from 'node:child_process'
import { cpSync, mkdirSync, mkdtempSync, readdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join, resolve } from 'node:path'
import { pathToFileURL } from 'node:url'

const from = process.argv[2] && resolve(process.argv[2])
if (!from) throw new Error('node scripts/sync-themes.mjs PATH_OF_OPENTODO')
const root = resolve(import.meta.dirname, '..')
const app = join(root, 'web/src/theme')
const go = join(root, 'internal/themes')
const theirs = join(from, 'web/src/lib/theme')
const commit = execFileSync('git', ['-C', from, 'rev-parse', '--short=12', 'HEAD'], { encoding: 'utf8' }).trim()
const fresh = (dir) => {
  rmSync(dir, { recursive: true, force: true })
  mkdirSync(dir, { recursive: true })
}

// The code: OpenTodo's theme kit, one module without dependencies.
const out = mkdtempSync(join(tmpdir(), 'theme-kit-'))
const { buildThemeKit } = await import(pathToFileURL(join(from, 'scripts/theme-kit.mjs')).href)
const kit = readFileSync(await buildThemeKit(out, from), 'utf8')
writeFileSync(
  join(app, 'kit/theme-kit.js'),
  `// OpenTodo's theme kit at ${commit}, copied by scripts/sync-themes.mjs. Do not edit.\n${kit}`,
)

// The examples both apps and both servers must read alike.
fresh(join(go, 'testdata'))
cpSync(join(out, 'examples/themes'), join(go, 'testdata'), { recursive: true })
cpSync(join(out, 'examples/links.json'), join(go, 'testdata/links.json'))
rmSync(out, { recursive: true })

// The themes, their catalogue (credits and colours of the cards) and the licences of the palettes.
fresh(join(app, 'builtin'))
for (const f of readdirSync(join(theirs, 'builtin')).filter((f) => f.endsWith('.json')))
  cpSync(join(theirs, 'builtin', f), join(app, 'builtin', f))
const index = readFileSync(join(theirs, 'builtin/index.ts'), 'utf8')
const catalogue = JSON.parse(/CATALOGUE[^=]*= (\[[\s\S]*?\n\])/.exec(index)[1])
writeFileSync(join(app, 'catalogue.json'), JSON.stringify(catalogue, null, 2) + '\n')
// The accents to choose from: the first row of OpenTodo's swatches.
const swatches = readFileSync(join(from, 'web/src/ui/tokens/accentSwatches.ts'), 'utf8').match(/#[0-9a-f]{6}/g)
writeFileSync(join(app, 'accents.json'), JSON.stringify(swatches.slice(0, 9), null, 2) + '\n')
cpSync(join(theirs, 'builtin/CREDITS.md'), join(root, 'web/public/theme-credits.txt'))

// The server's validator, and what it knows of the themes the app has.
cpSync(join(from, 'internal/themes/themes.go'), join(go, 'themes.go'))
const list = ['light', 'dark'].flatMap((kind) => [
  { id: `opentodo-${kind}`, name: `OpenTodo ${kind === 'light' ? 'Light' : 'Dark'}`, author: 'OpenTodo', kind },
  ...catalogue
    .filter((t) => t.kind === kind)
    .map(({ id, name, author, kind }) => ({ id, name, author, kind }))
    .sort((a, b) => a.name.localeCompare(b.name, 'en')),
])
writeFileSync(join(go, 'builtin.json'), JSON.stringify(list, null, 2) + '\n')
console.log(`OpenTodo ${commit}: ${list.length} themes`)
