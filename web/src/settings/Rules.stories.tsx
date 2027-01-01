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
function answers(list: Rule[], at = '', ai = false) {
  return () => {
    const was = { ...api }
    api.rules = () => Promise.resolve({ rules: list, ai })
    api.sources = () => Promise.resolve({ sources })
    api.labels = () => Promise.resolve({ labels })
    api.mutes = () => Promise.resolve({ mutes: [] })
    api.suggestions = () =>
      Promise.resolve({
        suggestions: list.length ? [{ key: 'k', sourceId: 's1', source: 'Il Post', word: 'oroscopo', skipped: 9 }] : [],
      })
    api.previewRule = (r) => {
      const about = r.when.some((c) => c.field === 'about')
      const seen = { total: 640, unread: 3, perDay, days: 30 }
      return Promise.resolve(
        r.when.some((c) => c.field === 'paid')
          ? {
              ...seen,
              perDay: perDay.map((_, i) => (i % 6 === 5 ? 1 : 0)),
              matches: 5,
              items: items.slice(1, 3).map((i) => ({ ...i, paid: true })),
              unseen: 34,
            }
          : about
            ? { ...seen, matches: 48, items: [], asks: true }
            : { ...seen, matches: 16, items: items.slice(1, 2) },
      )
    }
    api.askRule = () =>
      Promise.resolve({
        ...{ matches: 2, total: 640, unread: 3, perDay, days: 30, asks: true, asked: 20 },
        items: [
          { ...items[1], title: 'Una mattina con la fisica che ascolta i ghiacciai', summary: '' },
          { ...items[2], title: '«Ho passato dieci anni a contare corvi»: parla l’etologa', summary: '' },
        ],
      })
    api.draftRule = () =>
      Promise.resolve({
        rule: {
          when: [
            { field: 'about', values: ['interviste a scienziati'] },
            { field: 'longer', minutes: 15 },
          ],
          then: [{ do: 'later', until: 'weekend' }],
        },
        left: 'avvisami con un suono',
      })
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

// With an AI: a sentence, and rules on what articles are about.
const about: Rule = {
  id: 'r4',
  when: [
    { field: 'about', values: ['gossip sulle celebrità, non il cinema'] },
    { field: 'folder', values: ['Notizie'] },
  ],
  then: [{ do: 'read' }],
  paused: false,
  hits: 31,
  waiting: 12,
}
export const ListWithAI: StoryObj = { beforeEach: answers([about, ...rules], '', true) }
export const NoneWithAI: StoryObj = { beforeEach: answers([], '', true) }
export const ChangeAbout: StoryObj = { beforeEach: answers([about], 'r4', true) }
// On what a site says is behind a paywall: what Read has not looked at yet is asked for with a press.
const paid: Rule = {
  id: 'r5',
  when: [{ field: 'paid' }, { field: 'folder', values: ['Notizie'] }],
  then: [{ do: 'read' }],
  paused: false,
  hits: 58,
  waiting: 7,
}
export const ListWithPaywall: StoryObj = { beforeEach: answers([paid, ...rules]) }
export const ChangePaywall: StoryObj = { beforeEach: answers([paid], 'r5') }
export const FromASentence: StoryObj = {
  beforeEach: answers(rules, '', true),
  play: async ({ canvas, userEvent }) => {
    await userEvent.type(
      await canvas.findByLabelText(words.ruleSayLabel),
      'Rimanda al weekend le interviste lunghe a scienziati e avvisami con un suono{Enter}',
    )
    await canvas.findByText(words.ruleAsked(20))
  },
}
