import type { Meta, StoryObj } from '@storybook/react-vite'
import { api, type Front, type FrontTrial } from '../api'
import { it as words } from '../i18n/words'
import { labels, NOW, sources, talked, today, watchers } from '../proposals/api-fixtures'
import type { Decide } from '../reader/ItemRow'
import { Sidebar } from '../reader/Sidebar'
import { noDraws, type Drafted } from './draws'
import { FrontDialog } from './FrontDialog'
import { FrontPageView } from './FrontPage'

// Front pages (change front-pages): pages like Today that a person makes, each for a theme.
const meta: Meta = { title: 'Fronts/Front pages', parameters: { layout: 'fullscreen' } }
export default meta

const nothing = () => {}
const decide: Decide = {
  selected: false,
  collections: [],
  onCollect: async () => true,
  onRead: nothing,
  onLater: nothing,
  onKeep: nothing,
  onSkip: nothing,
}
const schools: Front = { ...noDraws, id: 'f1', name: 'La scuola e l’AI', about: 'scuole, insegnanti e AI' }
const fronts: Front[] = [schools, { ...noDraws, id: 'f2', name: 'Barche', words: ['regata'] }]

const view = (picks = today.picks, more = true, note?: string) => (
  <FrontPageView
    front={schools}
    got={{
      page: { ...schools, picks, by: 'rules', pickedAt: new Date(NOW).toISOString(), more, note },
      problem: '',
      busy: false,
      more: async () => {},
    }}
    words={words}
    lang="it"
    now={NOW}
    decide={() => decide}
    onOpen={nothing}
    onListen={() => undefined}
    onCorrect={nothing}
    onEdit={nothing}
    onRemove={nothing}
    onFind={nothing}
    onMenu={nothing}
  />
)

export const Page: StoryObj = { render: () => view() }
export const PageOver: StoryObj = { render: () => view(today.picks.map((p) => ({ ...p, read: true }))) }
export const PageEmpty: StoryObj = { render: () => view([], false) }

const trying =
  (trial: Partial<FrontTrial> = {}) =>
  () => {
    const was = api.previewFront
    api.previewFront = () => Promise.resolve({ picks: today.picks, fits: 9, ai: false, ...trial })
    return () => {
      api.previewFront = was
    }
  }
const dialog = (draft: Drafted) => (
  <div className="h-dvh bg-canvas">
    <FrontDialog
      words={words}
      draft={draft}
      sources={sources}
      collections={labels.map((l) => l.label)}
      talked={talked}
      onClose={nothing}
      onSaved={nothing}
    />
  </div>
)

export const New: StoryObj = { beforeEach: trying(), render: () => dialog({ ...noDraws, name: '' }) }
export const Edit: StoryObj = {
  beforeEach: trying(),
  render: () =>
    dialog({ ...schools, words: ['maestra', '"banco di prova"'], folders: [sources[0].folder], except: ['quiz'] }),
}
export const NothingFits: StoryObj = {
  beforeEach: trying({ picks: [], fits: 0 }),
  render: () => dialog({ ...noDraws, name: '', about: 'giardini' }),
}

const sidebar = (list: Front[], front?: string) => (
  <div className="h-dvh w-60 bg-sidebar">
    <Sidebar
      words={words}
      me={{ email: 'ada@example.com', name: 'Ada' }}
      place={{ show: 'all' }}
      pins={[{ kind: 'watcher', ref: watchers[0].id, name: watchers[0].name }]}
      sources={sources}
      watchers={watchers}
      fronts={list}
      front={front}
      onTime={nothing}
      onArrange={nothing}
      onFront={nothing}
      onNewFront={nothing}
      onPlace={nothing}
      onHome={nothing}
      onSearch={nothing}
      onSettings={nothing}
    />
  </div>
)
export const InTheSidebar: StoryObj = { render: () => sidebar(fronts, 'f1') }
export const NoneInTheSidebar: StoryObj = { render: () => sidebar([]) }
