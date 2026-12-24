// @vitest-environment node
import { readdirSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it } from 'vitest'
import accents from './accents.json'
import { withAccent } from './appearance'
import catalogue from './catalogue.json'
import { derive } from './derive'
import { findThemes, themeFileName } from './files'
import { checkTheme, deriveTheme, parseTheme } from './kit/theme-kit.js'

const examples = join(__dirname, '../../../internal/themes/testdata')
const text = (f: string) => readFileSync(join(examples, f), 'utf8')
const builtin = readdirSync(join(__dirname, 'builtin'))

describe('themes', () => {
  it('reads the shared examples as OpenTodo and the server do', () => {
    const expected = JSON.parse(text('expected.json')) as Record<string, string>
    for (const [file, want] of Object.entries(expected)) {
      const r = parseTheme(text(file))
      expect(r.ok ? 'ok' : r.error, file).toBe(want)
    }
  })

  it('reads the shared theme links', async () => {
    const links = JSON.parse(text('links.json')) as {
      accepted: { name: string; payload: string; docs: { name: string }[] }[]
      refused: { name: string; payload: string; code: string; error?: string }[]
    }
    for (const l of links.accepted) {
      const names = l.docs.map((d) => d.name)
      for (const from of [{ payload: l.payload }, { text: ` https://example.org/theme#t=${l.payload}\n` }]) {
        const r = await findThemes(from)
        expect('docs' in r && r.docs.map((d) => d.name), l.name).toEqual(names)
      }
    }
    for (const l of links.refused) {
      const r = await findThemes({ payload: l.payload })
      expect('problem' in r && r.problem.code, l.name).toBe(l.error ?? l.code)
    }
  })

  it('says which key of a file is wrong, and reads a template with comments', async () => {
    const wrong = await findThemes({ text: text('invalid/css-url.json') })
    expect('problem' in wrong && wrong.problem.code).toBe('colour')
    expect('problem' in wrong && wrong.problem.key).not.toBe('')
    expect('docs' in (await findThemes({ text: text('template/opentodo-dark.jsonc') }))).toBe(true)
    expect(await findThemes({ text: 'a shopping list' })).toEqual({ problem: { code: 'json', key: '' } })
  })

  it('names exports as OpenTodo does', () => {
    expect(themeFileName('Rosé Pine')).toBe('rose-pine.opentodo-theme.json')
    expect(themeFileName('夜')).toBe('theme.opentodo-theme.json')
  })

  it.each(builtin)('%s sets only colours the stylesheet has, with enough contrast', (file) => {
    const css = readFileSync(join(__dirname, '../index.css'), 'utf8')
    const { props, low } = derive(JSON.parse(readFileSync(join(__dirname, 'builtin', file), 'utf8')))
    expect(low).toBe(0)
    // Priorities and the notes' own colours are OpenTodo's alone.
    const known = Object.keys(props).filter((p) => css.includes(`${p}:`))
    expect(known.length).toBeGreaterThan(70)
    for (const must of ['canvas', 'surface', 'text', 'accent', 'accent-text', 'border', 'focus', 'hue-blue-soft'])
      expect(props[`--ot-${must}`], must).toMatch(/^oklch\([\d. /]+\)$/)
  })

  // The quieter texts on the accent's soft tint, which the theme worked out for its own, may lose a little.
  it.each(builtin)('%s stays readable with each accent', (file) => {
    const doc = JSON.parse(readFileSync(join(__dirname, 'builtin', file), 'utf8'))
    for (const accent of accents)
      for (const low of checkTheme(deriveTheme(withAccent(doc, accent))) as {
        fg: string
        bg: string
        ratio: number
      }[]) {
        expect(['muted', 'faint'], accent).toContain(low.fg)
        expect(low.bg, accent).toBe('accent-soft')
        expect(low.ratio, accent).toBeGreaterThan(4)
      }
  })

  it('credits every theme of the catalogue', () => {
    const credits = readFileSync(join(__dirname, '../../public/theme-credits.txt'), 'utf8')
    for (const t of catalogue) expect(credits, t.name).toContain(t.copyright)
    expect(builtin.length).toBe(catalogue.length + 2)
  })

  it('takes the corners, the typeface and the list size of a theme', () => {
    const { props } = derive(JSON.parse(text('valid/full.json')))
    expect(props['--ot-radius-card']).toMatch(/^\d+px$/)
    expect(props['--ot-font']).toBeTruthy()
  })
})
