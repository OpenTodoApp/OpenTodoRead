import type { Meta, StoryObj } from '@storybook/react-vite'
import { api, type Rule } from '../api'
import { it as words } from '../i18n/words'
import { items, labels, sources } from '../proposals/api-fixtures'
import { Rules as Page } from './Rules'

// Settings › Rules: the list, where to start without one, and the builder ("Il percorso", chosen on 2026-12-24).
const rules: Rule[] = [
  {
    id: 'r1',
    when: [
      { field: 'title', values: ['SQLite', 'database'] },
      { field: 'source', values: ['s4', 's3'] },
    ],
    then: [{ do: 'label', label: 'Database' }, { do: 'keep' }],
    paused: false,
    hits: 16,
  },
  {
    id: 'r2',
    when: [
      { field: 'kind', values: ['podcast'] },
      { field: 'longer', minutes: 40 },
    ],
    then: [{ do: 'later', until: 'weekend' }],
    paused: false,
    hits: 4,
  },
  {
    id: 'r3',
    when: [
      { field: 'title', values: ['sponsor'] },
      { field: 'title', not: true, values: ['open source'] },
    ],
    then: [{ do: 'read' }],
    paused: true,
    hits: 212,
  },
]

const perDay = [0, 1, 0, 0, 2, 0, 1, 0, 0, 0, 1, 0, 3, 0, 0, 1, 0, 0, 0, 2, 0, 0, 1, 0, 0, 1, 0, 0, 1, 2]

/** The server's answers, for as long as a story is shown, and the address it opens at. */
function answers(list: Rule[], at = '') {
  return () => {
    const was = { ...api }
    api.rules = () => Promise.resolve({ rules: list })
    api.sources = () => Promise.resolve({ sources })
    api.labels = () => Promise.resolve({ labels })
    api.mutes = () => Promise.resolve({ mutes: [] })
    api.suggestions = () =>
      Promise.resolve({
        suggestions: list.length ? [{ key: 'k', sourceId: 's1', source: 'Il Post', word: 'oroscopo', skipped: 9 }] : [],
      })
    api.previewRule = () =>
      Promise.resolve({ matches: 16, total: 640, unread: 3, perDay, days: 30, items: items.slice(1, 2) })
    history.replaceState(null, '', location.pathname + location.search + (at && `#${at}`))
    return () => {
      Object.assign(api, was)
      history.replaceState(null, '', location.pathname + location.search)
    }
  }
}

const nothing = () => {}
const meta: Meta = {
  title: 'Settings/Rules',
  parameters: { layout: 'fullscreen' },
  render: () => (
    <main className="min-h-dvh bg-canvas px-4 py-6 max-lg:bg-ground lg:px-8">
      <div className="max-w-[60rem]">
        <Page words={words} me={{ email: '', name: '' }} demo={false} onNote={nothing} onFail={nothing} />
      </div>
    </main>
  ),
}
export default meta

export const List: StoryObj = { beforeEach: answers(rules) }
export const None: StoryObj = { beforeEach: answers([]) }
export const New: StoryObj = { beforeEach: answers(rules, 'new') }
export const Change: StoryObj = { beforeEach: answers(rules, 'r1') }
