import type { Meta, StoryObj } from '@storybook/react-vite'
import type { Fits, Item, Piece } from '../api'
import { it as words } from '../i18n/words'
import type { Now } from '../player/player'
import { still } from '../player/still'
import { PlayerContext } from '../player/usePlayer'
import mare from '../proposals/covers/mare.svg'
import notte from '../proposals/covers/notte.svg'
import piano from '../proposals/covers/piano.svg'
import { keepAsked } from './asked'
import type { Run, Sitting } from './sitting'
import { TimeDoor } from './TimeDoor'
import { TimePage } from './TimePage'
import { SittingContext } from './useSitting'

// What fits in the time one has: choosing, going through it, and its end.
const meta: Meta = { title: 'Reader/Time', parameters: { layout: 'fullscreen' } }
export default meta

const nothing = () => undefined
const item = (id: number, source: string, title: string, over: Partial<Item> = {}): Item => ({
  id,
  sourceId: source,
  source,
  title,
  url: `https://example.com/${id}`,
  summary: '',
  published: '2026-12-31T08:00:00Z',
  read: false,
  labels: [],
  ...over,
})
const sound = (minutes: number, picture: string): Partial<Item> => ({
  enclosureUrl: 'x',
  enclosureType: 'audio/mpeg',
  duration: minutes * 60,
  picture,
})
const pieces: Piece[] = [
  {
    item: item(1, 'Quaderni', 'Perché leggiamo più piano sullo schermo', { minutes: 9, left: 4 }),
    as: 'read',
    minutes: 4,
    why: 'begun',
  },
  { item: item(2, 'La bottega', 'Un pane che aspetta te, e non il contrario'), as: 'read', minutes: 6, why: 'later' },
  {
    item: item(3, 'Voci di mare', 'L’ultimo guardiano del faro', sound(22, mare)),
    as: 'listen',
    minutes: 12,
    long: true,
    why: 'lined',
  },
  {
    item: item(4, 'Fuori orario', 'Le tre di notte al forno di via Mazzini', sound(50, notte)),
    as: 'listen',
    minutes: 8,
    of: 50,
    long: true,
    why: 'new',
  },
]
const others: Piece[] = [
  { item: item(5, 'Ferrovie', 'L’orario che nessuno legge'), as: 'read', minutes: 5, why: 'new' },
  {
    item: item(6, 'Piano terra', 'Un tasto alla volta', sound(11, piano)),
    as: 'listen',
    minutes: 11,
    long: true,
    why: 'new',
  },
]

function page(run: Run | null, fits: Partial<Fits> = {}, now: Now | null = null) {
  keepAsked({ minutes: 30, what: 'both' })
  const sitting: Sitting = {
    shown: () => run,
    watch: () => nothing,
    begin: nothing,
    go: nothing,
    next: nothing,
    read: nothing,
    over: () => false,
    change: nothing,
    end: nothing,
  }
  const load = async () => ({ minutes: 30, takes: 30, pieces, others, ...fits })
  return (
    <PlayerContext value={still(now)}>
      <SittingContext value={sitting}>
        <div className="flex min-h-dvh bg-surface">
          <TimePage
            words={words}
            lang="it"
            load={load}
            onOpen={nothing}
            onToday={nothing}
            onMenu={nothing}
            decide={() => ({
              selected: false,
              collections: [],
              onLater: nothing,
              onCollect: async () => true,
              onSkip: nothing,
              onRead: nothing,
              onKeep: nothing,
            })}
          />
        </div>
      </SittingContext>
    </PlayerContext>
  )
}
const run = (at: number, done: number[]): Run => ({ day: '', pieces, spans: [], at, done })

export const Choosing: StoryObj = { render: () => page(null) }
export const NothingFits: StoryObj = { render: () => page(null, { pieces: [], takes: 0 }) }
export const Reading: StoryObj = { render: () => page(run(1, [1, 0.35, 0, 0])) }
export const Hearing: StoryObj = {
  render: () => page(run(2, [1, 1, 0.5, 0]), {}, { item: pieces[2].item, state: 'playing', at: 960, length: 1320 }),
}
export const Over: StoryObj = { render: () => page(run(4, [1, 1, 1, 1])) }
export const Door: StoryObj = {
  render: () => {
    keepAsked({ minutes: 15, what: 'both' })
    return (
      <div className="bg-surface p-5">
        <TimeDoor words={words} onOpen={nothing} />
      </div>
    )
  },
}
