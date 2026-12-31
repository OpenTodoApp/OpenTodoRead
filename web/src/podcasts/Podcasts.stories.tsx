import type { Meta, StoryObj } from '@storybook/react-vite'
import type { ComponentProps } from 'react'
import { api, type Item, type Source } from '../api'
import { it as words } from '../i18n/words'
import { createQueue } from '../player/queue'
import { still } from '../player/still'
import { PlayerContext } from '../player/usePlayer'
import { QueueContext } from '../player/useQueue'
import { NOW } from '../proposals/api-fixtures'
import binario from '../proposals/covers/binario.svg'
import mare from '../proposals/covers/mare.svg'
import notte from '../proposals/covers/notte.svg'
import piano from '../proposals/covers/piano.svg'
import primi from '../proposals/covers/primi.svg'
import radici from '../proposals/covers/radici.svg'
import stanza from '../proposals/covers/stanza.svg'
import { ArticleView } from '../reader/ArticleView'
import { PodcastsPage } from './PodcastsPage'
import { QueuePage } from './QueuePage'
import { ShowPage } from './ShowPage'
import type { Area, Podcasts } from './usePodcasts'

// The podcasts in a place of their own (Proposals/podcasts, A · In copertina): their first page, the page of one, and an
// episode open. Each is on the colours of a cover.
const meta: Meta = { title: 'Reader/Podcasts', parameters: { layout: 'fullscreen' } }
export default meta

const nothing = () => undefined
const show = (id: string, name: string, picture?: string, about?: string): Source => ({
  id,
  name,
  picture,
  about,
  title: name,
  url: `https://${id}.example/feed`,
  siteUrl: '',
  folder: '',
  unread: 2,
  episodes: 2,
  podcast: true,
  every: 0,
})
const sea = show(
  'mare',
  'Voci di mare',
  mare,
  'Chi vive sulla costa racconta: fari, porti, tempeste, e le persone che restano quando la stagione finisce.',
)
const late = show('notte', 'Fuori orario', notte)
const room = show('stanza', 'La stanza accanto', stanza)
const floor = show('piano', 'Quarto piano', piano)
const primes = show('primi', 'Numeri primi', primi)
// One without a cover has its initial.
const track = show('binario', 'Binario 9')
const shows = [sea, late, floor, room, primes, track, show('radici', 'Radici', radici), show('b', 'Altrove', binario)]

const episode = (id: number, of: Source, title: string, minutes: number, daysAgo: number, over = {}): Item => ({
  id,
  sourceId: of.id,
  source: of.name,
  picture: of.picture,
  title,
  url: `https://${of.id}.example/${id}`,
  summary: '',
  published: new Date(NOW - daysAgo * 86_400_000).toISOString(),
  read: false,
  labels: [],
  enclosureUrl: `https://${of.id}.example/${id}.mp3`,
  enclosureType: 'audio/mpeg',
  duration: minutes * 60,
  ...over,
})
const lighthouse = episode(1, sea, 'Il guardiano del faro che scriveva il tempo', 47, 0, { position: 1750 })
const area: Area = {
  half: [lighthouse, episode(9, room, 'Una lettera mai spedita', 41, 9, { position: 700 })],
  fresh: {
    items: [
      episode(2, late, 'Chi tiene accesa la città alle quattro', 28, 0),
      episode(3, floor, 'La signora del terzo che conosce tutti', 19, 0),
      episode(4, primes, 'Perché le cicale contano fino a diciassette', 12, 1),
      episode(5, room, 'Quello che non ci siamo detti a tavola', 54, 1, { read: true }),
      episode(6, track, 'L’ultimo treno per la montagna', 33, 1),
    ],
    next: 'more',
  },
  later: [episode(7, sea, 'Chi conta le rondini', 38, 20, { later: 'someday' })],
}
const podcasts = (over: Partial<Podcasts>): Podcasts => ({
  items: [],
  area: undefined,
  moreFresh: nothing,
  show: undefined,
  moreOfShow: undefined,
  typed: undefined,
  setTyped: nothing,
  found: undefined,
  moreFound: undefined,
  problem: '',
  reload: async () => {},
  change: nothing,
  ...over,
})
const acts = {
  onOpen: nothing,
  onListen: () => nothing,
  decide: () => ({
    selected: false,
    collections: ['Da citare'],
    onLater: nothing,
    onCollect: async () => true,
    onSkip: nothing,
    onRead: nothing,
    onKeep: nothing,
  }),
}

const first = (over: Partial<ComponentProps<typeof PodcastsPage>>, playing?: Item) => (
  <PlayerContext value={still(playing ? { item: playing, state: 'playing', at: 1800, length: 2820 } : null)}>
    <div className="min-h-dvh bg-surface">
      <PodcastsPage
        podcasts={podcasts({ area })}
        shows={shows}
        words={words}
        lang="it"
        now={NOW}
        onShow={nothing}
        onAdd={nothing}
        onMenu={nothing}
        {...acts}
        {...over}
      />
    </div>
  </PlayerContext>
)

/** The episode to go on with, the podcasts, and what is new by the day. */
export const FirstPage: StoryObj = { render: () => first({}, lighthouse) }
export const Searching: StoryObj = {
  render: () =>
    first({
      podcasts: podcasts({ area, typed: 'chi', found: { q: 'chi', items: [area.fresh.items[0], area.later[0]] } }),
    }),
}
/** Nobody is followed yet. */
export const Nothing: StoryObj = {
  render: () =>
    first({
      podcasts: podcasts({ area: { half: [], fresh: { items: [] }, later: [] }, moreFresh: undefined }),
      shows: [],
    }),
}

/** What is lined up to hear, episodes and an article, while the first plays. */
export const UpNext: StoryObj = {
  render: () => {
    const player = still({ item: lighthouse, state: 'playing', at: 1800, length: 2820 })
    const items = [
      lighthouse,
      area.fresh.items[1],
      { ...episode(30, late, 'Perché leggiamo più piano sullo schermo', 0, 2), enclosureUrl: undefined, minutes: 8 },
      area.fresh.items[2],
    ]
    const shown = { items, known: true, stops: false, failed: 0 }
    const queue = { ...createQueue(player, api), shown: () => shown, load: async () => {} }
    return (
      <PlayerContext value={player}>
        <QueueContext value={{ queue, open: nothing }}>
          <div className="min-h-dvh bg-surface">
            <QueuePage words={words} lang="it" onBack={nothing} {...acts} />
          </div>
        </QueueContext>
      </PlayerContext>
    )
  },
}

export const OnePodcast: StoryObj = {
  render: () => (
    <PlayerContext value={still(null)}>
      <div className="min-h-dvh bg-surface">
        <ShowPage
          source={sea}
          podcasts={podcasts({
            show: {
              of: 'mare',
              order: 'newest',
              items: [
                lighthouse,
                episode(21, sea, 'Chi conta le rondini', 38, 7),
                episode(22, sea, 'Una boa con un nome di donna', 35, 14, { read: true }),
                episode(23, sea, 'La rete che pesca bottiglie', 44, 21, { read: true }),
              ],
            },
          })}
          words={words}
          lang="it"
          now={NOW}
          pin={{ on: false, run: nothing }}
          onMenu={nothing}
          onBack={nothing}
          onTurn={nothing}
          onMarkAll={nothing}
          {...acts}
        />
      </div>
    </PlayerContext>
  ),
}

/** An episode open: its cover and the player stay beside what is said. */
export const Hearing: StoryObj = {
  render: () => (
    <PlayerContext value={still({ item: lighthouse, state: 'playing', at: 1871, length: 2820 })}>
      <article className="bg-surface">
        <ArticleView
          decide={acts.decide}
          whole
          words={words}
          item={{
            ...lighthouse,
            transcript: true,
            page: 'said',
            content: `<p>Con Anna Serra, che ha riaperto i quaderni di suo padre.</p><hr>
<p data-at="1840" data-clock="30:40"><strong>Luca:</strong> Il primo quaderno comincia il tre marzo del 1961. Vento da nord-ovest, mare lungo, una nave svedese che non risponde.</p>
<p data-at="1856" data-clock="30:56"><strong>Anna:</strong> Lo avevo aperto convinta di trovarci delle bollette. Invece c’era il tempo: tre volte al giorno, per trentun anni, con la stessa penna.</p>
<p data-at="1870" data-clock="31:10"><strong>Anna:</strong> E ogni tanto, in mezzo al vento, una riga che col vento non c’entrava niente. «Oggi Anna ha imparato a fischiare.»</p>
<p data-at="1888" data-clock="31:28"><strong>Luca:</strong> E lui non te lo aveva mai detto.</p>`,
          }}
          lang="it"
          labels={[]}
          ai
          similar={[]}
          onSummarise={nothing}
          onAbout={nothing}
          onOpen={nothing}
          onBack={nothing}
          onPatch={nothing}
          onLabel={nothing}
          onRemoveAILabels={nothing}
          onKeep={nothing}
          onMark={nothing}
          onMarkNote={nothing}
          onUnmark={nothing}
          onSource={nothing}
        />
      </article>
    </PlayerContext>
  ),
}
