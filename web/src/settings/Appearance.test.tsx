import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import type { Appearance, Theme } from '../api'
import { emptyReader } from '../reader/emptyReader'
import { App } from '../App'
import { en } from '../i18n/words'
import accents from '../theme/accents.json'
import { forgetAppearance } from '../theme/appearance'
import { catchThemeLink } from '../theme/link'

const builtin = JSON.parse(
  readFileSync(join(import.meta.dirname, '../../../internal/themes/builtin.json'), 'utf8'),
) as Theme[]
const links = JSON.parse(
  readFileSync(join(import.meta.dirname, '../../../internal/themes/testdata/links.json'), 'utf8'),
) as { accepted: { name: string; payload: string }[] }

let kept: Appearance
const calls: string[] = []
let refuse = false

function server(start: Partial<Appearance> = {}) {
  kept = {
    mode: 'system',
    light: 'builtin:opentodo-light',
    dark: 'builtin:opentodo-dark',
    accent: '',
    themes: builtin.map((t) => ({ ...t, id: `builtin:${t.id}` })),
    ...start,
  }
  vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
    const method = init.method ?? 'GET'
    const read = emptyReader(url, method)
    if (read) return read
    const body = init.body ? JSON.parse(String(init.body)) : undefined
    if (method !== 'GET') calls.push(`${method} ${url}${body?.theme ? ` ${body.theme.name} ${body.use}` : ''}`)
    if (refuse && method !== 'GET')
      return new Response(JSON.stringify({ error: { code: 'theme', message: 'No.' } }), { status: 400 })
    if (method === 'PATCH') kept = { ...kept, ...body }
    if (method === 'POST') {
      const id = `user:${body.theme.id}`
      kept = {
        ...kept,
        ...(body.use ? { [body.theme.kind]: id } : {}),
        themes: [...kept.themes, { ...body.theme, id, theme: body.theme }],
      }
    }
    if (method === 'DELETE') {
      const id = `user:${url.split('/').pop()}`
      kept = { ...kept, dark: 'builtin:opentodo-dark', themes: kept.themes.filter((t) => t.id !== id) }
    }
    return new Response(JSON.stringify(kept), { status: 200 })
  })
}

const app = (me = true) =>
  render(
    <App
      words={en}
      load={async () => ({
        version: '1',
        demo: false,
        setup: false,
        ...(me ? { me: { email: 'a@b.c', name: 'Ada' } } : {}),
      })}
    />,
  )
const stored = () => JSON.parse(localStorage.getItem('otr.appearance') ?? 'null')

afterEach(() => {
  cleanup()
  forgetAppearance()
  vi.unstubAllGlobals()
  history.replaceState(null, '', '/')
  localStorage.clear()
  sessionStorage.clear()
  calls.length = 0
  refuse = false
})

describe('Appearance', () => {
  it("puts the person's accent in the theme's place, in OpenTodo's look too, and gives it back", async () => {
    history.replaceState(null, '', '/settings/appearance')
    server()
    app()
    fireEvent.click(await screen.findByRole('radio', { name: 'Blue' }))
    await waitFor(() => expect(stored()?.light?.key).toContain(accents[6]))
    expect(kept.accent).toBe(accents[6])
    expect(stored().dark.props['--ot-accent']).toMatch(/^oklch\([\d.]+ [\d.]+ 26\d/)
    fireEvent.click(screen.getByRole('radio', { name: 'From the theme' }))
    await waitFor(() => expect(stored()?.light).toBeUndefined())
  })

  it('chooses a theme for the night, keeps its colours for the next start and offers its pair', async () => {
    server()
    history.replaceState(null, '', '/settings/appearance')
    app()
    const side = await screen.findByRole('radiogroup', { name: en.themeFor })
    fireEvent.click(within(side).getByRole('radio', { name: en.byNight }))
    fireEvent.click(screen.getByRole('radio', { name: /Solarized Dark/ }))
    await waitFor(() => expect(stored()?.dark?.key).toMatch(/^builtin:solarized-dark@/))
    expect(stored().dark.props['--ot-canvas']).toBeTruthy()
    expect(stored().light).toBeUndefined()
    expect(kept.dark).toBe('builtin:solarized-dark')
    expect(kept.light).toBe('builtin:opentodo-light')

    fireEvent.click(screen.getByRole('button', { name: en.themeAlso('Solarized Light', false) }))
    await waitFor(() => expect(kept.light).toBe('builtin:solarized-light'))
    expect(screen.queryByRole('button', { name: en.themeAlso('Solarized Light', false) })).toBeNull()
  })

  it('puts the folders in the sidebar only for who asks', async () => {
    server()
    history.replaceState(null, '', '/settings/appearance')
    app()
    const folders = await screen.findByRole('switch', { name: en.sidebarFolders })
    expect(folders.getAttribute('aria-checked')).toBe('false')
    fireEvent.click(folders)
    await waitFor(() => expect(kept.sidebarFolders).toBe(true))
  })

  it('stops the pauses and the suggestions for who asks', async () => {
    server()
    history.replaceState(null, '', '/settings/appearance')
    app()
    for (const [name, key] of [
      [en.fiveAtATime, 'fiveAtATime'],
      [en.newsOnce, 'newsOnce'],
      [en.welcomeBackSetting, 'welcomeBack'],
      [en.suggestions, 'suggestions'],
      [en.advance, 'advance'],
    ] as const) {
      const it = await screen.findByRole('switch', { name })
      expect(it.getAttribute('aria-checked')).toBe('true')
      fireEvent.click(it)
      await waitFor(() => expect(kept[key]).toBe(false))
    }
  })

  it('marks an article read on going to the next only for who asks', async () => {
    server()
    history.replaceState(null, '', '/settings/appearance')
    app()
    const it = await screen.findByRole('switch', { name: en.readOnNext })
    expect(it.getAttribute('aria-checked')).toBe('false')
    fireEvent.click(it)
    await waitFor(() => expect(kept.readOnNext).toBe(true))
  })

  it('goes back to what the server has when it refuses', async () => {
    server()
    refuse = true
    history.replaceState(null, '', '/settings/appearance')
    app()
    const mode = await screen.findByRole('radiogroup', { name: en.mode })
    fireEvent.click(within(mode).getByRole('radio', { name: en.modeDark }))
    expect((await screen.findByRole('alert')).textContent).toBe('No.')
    await waitFor(() =>
      expect(within(mode).getByRole('radio', { name: en.modeSystem }).getAttribute('aria-checked')).toBe('true'),
    )
  })

  it('shows the theme of a link before adding it, then removes it and puts it back', async () => {
    server()
    history.replaceState(null, '', `/theme#t=${links.accepted[0].payload}`)
    catchThemeLink()
    expect(location.pathname + location.hash).toBe('/settings/appearance')
    app()
    expect(await screen.findByText('Example Dark')).toBeTruthy()
    expect(calls).toEqual([])
    fireEvent.click(screen.getByRole('button', { name: en.addAndUse }))
    await waitFor(() => expect(kept.dark).toBe('user:example-dark'))
    expect(calls).toEqual(['POST /api/v1/appearance/themes Example Dark true'])

    fireEvent.click(await screen.findByRole('button', { name: en.remove }))
    fireEvent.click(await screen.findByRole('button', { name: en.undo }))
    await waitFor(() => expect(kept.dark).toBe('user:example-dark'))
  })

  it('says why a pasted text is not a theme, and leaves other pastes alone', async () => {
    server()
    history.replaceState(null, '', '/settings/appearance')
    app()
    await screen.findByText(en.moreThemes)
    const paste = (text: string) =>
      fireEvent.paste(document.body, { clipboardData: { getData: () => text, files: [] } as unknown as DataTransfer })
    paste('{"opentodoTheme": 1,')
    expect((await screen.findByRole('alert')).textContent).toBe(en.themeProblem('json', ''))
    expect(screen.queryByRole('dialog')).toBeNull() // a theme is not a text to read later
    paste('hello')
    expect(screen.getByRole('alert').textContent).toBe(en.themeProblem('json', ''))
    expect(await screen.findByDisplayValue('hello')).toBeTruthy()
  })

  it('leaves nothing of the look on the sign-in screen', async () => {
    server()
    localStorage.setItem('otr.appearance', JSON.stringify({ mode: 'dark' }))
    app(false)
    await screen.findByRole('heading', { name: en.signInTitle })
    await waitFor(() => expect(stored()).toBeNull())
  })
})
