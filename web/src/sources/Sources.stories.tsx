import type { Meta, StoryObj } from '@storybook/react-vite'
import type { CareSummary, Source } from '../api'
import { it as words } from '../i18n/words'
import { NOW } from '../proposals/api-fixtures'
import { Care } from './Care'

// The sources as "Tutto insieme", the design the maintainer chose (Proposals/sources, D).
const meta: Meta = { title: 'Sources/Tutto insieme', parameters: { layout: 'fullscreen' } }
export default meta

const nothing = () => {}
const ago = (h: number) => new Date(NOW - h * 3_600_000).toISOString()

function source(
  id: string,
  name: string,
  folder: string,
  weeks: number[],
  openedShare: number,
  more: Partial<Source> = {},
): Source {
  const openedWeeks = weeks.map((w) => Math.round(w * openedShare))
  const articles30 = weeks.slice(-4).reduce((a, b) => a + b, 0)
  return {
    id,
    url: `https://${id}.example/feed`,
    name,
    title: name,
    siteUrl: `https://${id}.example`,
    folder,
    unread: 3,
    lastFetch: ago(1),
    every: 0,
    weeks,
    openedWeeks,
    articles30,
    opened30: openedWeeks.slice(-4).reduce((a, b) => a + b, 0),
    last: ago(5),
    weight: 0,
    ...more,
  }
}

const sources: Source[] = [
  source('ilpost', 'Il Post', 'Notizie', [62, 70, 66, 71, 68, 75, 69, 72], 0.2),
  source('internazionale', 'Internazionale', 'Notizie', [24, 28, 26, 30, 27, 25, 29, 28], 0.35),
  source('valigiablu', 'Valigia Blu', 'Notizie', [6, 8, 7, 5, 9, 6, 7, 8], 0.85, { care: 'loved', weight: 1 }),
  source('reuters', 'Reuters World', 'Notizie', [98, 102, 95, 110, 104, 99, 101, 97], 0, { care: 'never' }),
  source('ansa', 'ANSA', 'Notizie', [210, 198, 220, 205, 214, 201, 208, 217], 0.02, { care: 'noisy' }),
  source('goblog', 'The Go Blog', 'Tecnologia', [1, 0, 2, 0, 1, 1, 0, 2], 1, { care: 'loved' }),
  source('cplus', 'Ada Notes', 'Tecnologia', [1, 1, 0, 0, 0, 0, 0, 0], 0, {
    care: 'broken',
    error: 'the server answered 404',
  }),
  source('sqlite', 'SQLite News', 'Tecnologia', [0, 0, 0, 0, 0, 0, 0, 0], 0, {
    care: 'broken',
    error: 'the server answered 404',
  }),
  source('hn', 'Hacker News Best', 'Tecnologia', [84, 80, 88, 79, 85, 90, 82, 86], 0, { care: 'never', weight: -1 }),
  source('quanta', 'Quanta Magazine', 'Scienza', [5, 6, 4, 7, 5, 6, 8, 6], 0.9, { care: 'loved' }),
  source('lescienze', 'Le Scienze', 'Scienza', [12, 14, 13, 11, 15, 12, 13, 14], 0.1),
  source('olddesk', 'Old Desk', '', [3, 2, 1, 0, 0, 0, 0, 0], 0, { care: 'quiet' }),
  source('apod', 'Astronomy Picture of the Day', '', [7, 7, 7, 7, 7, 7, 7, 7], 0.3),
  source('simon', 'Simon Willison', '', [14, 12, 16, 13, 15, 11, 12, 14], 0.4),
  source('esa', 'ESA', '', [4, 5, 3, 6, 4, 5, 4, 5], 0.2),
]

const care: CareSummary = {
  all: 214,
  folders: 12,
  groups: { broken: 3, quiet: 9, never: 27, noisy: 4, loved: 12 },
  week: { articles: 1840, opened: 63, few: 20 },
}
const fetching = { every: 30, choices: [15, 30, 60, 180, 360, 720, 1440] }

const props = {
  words,
  demo: false,
  sources,
  care,
  fetching,
  onChanged: nothing,
  onNote: nothing,
  onFail: nothing,
}

export const List: StoryObj = {
  render: () => (
    <div className="bg-canvas p-4 lg:p-8">
      <Care {...props} />
    </div>
  ),
}
export const Card: StoryObj = {
  render: () => (
    <div className="bg-canvas p-4 lg:p-8">
      <Care {...props} opened="quanta" />
    </div>
  ),
}

/** The fix of a care group, and the folders proposed for the sources without one. */
export const Broken: StoryObj = {
  render: () => (
    <div className="bg-canvas p-4 lg:p-8">
      <Care {...props} shows="broken" />
    </div>
  ),
}
export const NeverRead: StoryObj = {
  render: () => (
    <div className="bg-canvas p-4 lg:p-8">
      <Care {...props} shows="never" />
    </div>
  ),
}
export const LooseSources: StoryObj = {
  render: () => (
    <div className="bg-canvas p-4 lg:p-8">
      <Care
        {...props}
        proposed={[
          {
            folder: 'Scienza',
            sources: [
              { id: 'apod', name: 'Astronomy Picture of the Day' },
              { id: 'esa', name: 'ESA' },
            ],
          },
          { folder: 'Tecnologia', sources: [{ id: 'simon', name: 'Simon Willison' }] },
        ]}
      />
    </div>
  ),
}

/** The whole archive of a source, as it is while it comes in and once it stops. */
const archived = (archive: Source['archive']) => () => (
  <div className="bg-canvas p-4 lg:p-8">
    <Care {...props} sources={sources.map((s) => (s.id === 'quanta' ? { ...s, archive } : s))} opened="quanta" />
  </div>
)
export const ArchiveComing: StoryObj = {
  render: archived({ state: 'reading', articles: 1240, left: 312, oldest: '2014-03-02T10:00:00Z' }),
}
export const ArchiveStopped: StoryObj = {
  render: archived({
    state: 'stopped',
    articles: 730,
    oldest: '2019-10-20T10:00:00Z',
    error: 'the server answered 403',
  }),
}

const closed = (login: Source['login'], more: Partial<Source> = {}) => [
  source('cantiere', 'Diario del cantiere', 'Lavoro', [1, 2, 1, 1, 2, 1, 1, 2], 0.6, { login, ...more }),
  ...sources,
]
/** A source whose site no longer accepts its name and password: they are given where it says so. */
export const PasswordRefused: StoryObj = {
  render: () => (
    <div className="bg-canvas p-4 lg:p-8">
      <Care
        {...props}
        sources={closed('refused', { care: 'broken', error: 'the site does not accept the name and password' })}
        opened="cantiere"
      />
    </div>
  ),
}
/** A source read with a name and a password: they can be changed or forgotten, never seen. */
export const PasswordKept: StoryObj = {
  render: () => (
    <div className="bg-canvas p-4 lg:p-8">
      <Care {...props} sources={closed('kept')} opened="cantiere" />
    </div>
  ),
}

const lamp = source('lampada', 'Lampada da tavolo in ottone', 'Casa', [0, 0, 0, 1, 0, 0, 1, 0], 1, {
  url: 'https://luce.example/lampade/ottone',
  watch: 'price',
  says: '€39',
  notify: true,
})
/** A page followed for what changes in it: the card says what is watched and what it says now. */
export const Watched: StoryObj = {
  render: () => (
    <div className="bg-canvas p-4 lg:p-8">
      <Care {...props} sources={[lamp, ...sources]} opened="lampada" onChoosePart={nothing} />
    </div>
  ),
}
