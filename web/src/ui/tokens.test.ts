// @vitest-environment node
import { readdirSync, readFileSync, statSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it } from 'vitest'

const src = join(__dirname, '..')

function files(dir: string): string[] {
  return readdirSync(dir).flatMap((f) => {
    const p = join(dir, f)
    return statSync(p).isDirectory() ? files(p) : [p]
  })
}

describe('design tokens', () => {
  it('screens and primitives use tokens, never a raw colour or a palette class', () => {
    const bad: string[] = []
    for (const f of files(src).filter((f) => /\.tsx?$/.test(f) && !f.endsWith('.test.ts') && !f.endsWith('icons.ts'))) {
      readFileSync(f, 'utf8')
        .split('\n')
        .forEach((line, i) => {
          if (
            /#[0-9a-fA-F]{3,8}\b|\b(rgb|hsl|oklch)\(|\b(bg|text|border)-(slate|gray|zinc|neutral|red|green|blue|emerald)-\d{2,3}\b|\b(bg-white|bg-black|text-white|text-black)\b/.test(
              line,
            )
          )
            bad.push(`${f.slice(src.length)}:${i + 1}: ${line.trim()}`)
        })
    }
    expect(bad).toEqual([])
  })

  it('keeps the two dark blocks identical', () => {
    const css = readFileSync(join(src, 'index.css'), 'utf8')
    const block = (start: string) => {
      const at = css.indexOf(start)
      const open = css.indexOf('{', at)
      let depth = 0
      for (let i = open; i < css.length; i++) {
        if (css[i] === '{') depth++
        if (css[i] === '}' && --depth === 0) return css.slice(open + 1, i)
      }
      return ''
    }
    const vars = (s: string) =>
      s
        .split('\n')
        .map((l) => l.trim())
        .filter((l) => l.startsWith('--'))
        .sort()
    const media = vars(block(":root:not([data-theme='light'])"))
    expect(media.length).toBeGreaterThan(40)
    expect(vars(block(":root[data-theme='dark'],"))).toEqual(media)
  })

  it('keeps the workbench out of the app', () => {
    const app = files(src).filter((f) => !/\.(stories|test)\.tsx?$/.test(f) && !f.includes('/proposals/'))
    for (const f of app) expect(readFileSync(f, 'utf8'), f).not.toMatch(/storybook|\/proposals\/|\.stories/)
  })
})
