import type { Meta, StoryObj } from '@storybook/react-vite'
import type { Item } from '../api'
import { it as words } from '../i18n/words'
import { items, NOW } from '../proposals/api-fixtures'
import { Episode } from '../reader/Episode'
import { ItemRow } from '../reader/ItemRow'
import type { Now } from './player'
import { PlayerBar } from './PlayerBar'
import { still } from './still'
import { PlayerContext } from './usePlayer'

// The player of podcasts (Proposals/podcast, A · Sotto la pagina).
const meta: Meta = { title: 'Reader/Player', parameters: { layout: 'fullscreen' } }
export default meta

const nothing = () => {}

const episode: Item = {
  ...items[0],
  id: 900,
  source: 'Voci dal laboratorio',
  title: 'Il teorema dei quattro colori, raccontato da chi l’ha dimostrato',
  enclosureUrl: 'https://voci.example/12.mp3',
  enclosureType: 'audio/mpeg',
  duration: 3250,
  position: 1880,
  read: false,
}
const now = (over: Partial<Now> = {}): Now => ({ item: episode, state: 'playing', at: 1880, length: 3250, ...over })

const bar = (n: Now) => (
  <div className="group/app relative h-40 translate-0">
    <PlayerBar words={words} player={still(n)} now={n} speed={1.2} onOpen={nothing} />
  </div>
)

/** On a computer a line under everything, on a phone a pill. */
export const Bar: StoryObj = { render: () => bar(now()) }
/** Paused, a phone's pill can be closed. */
export const Paused: StoryObj = { render: () => bar(now({ state: 'paused' })) }
export const Failed: StoryObj = { render: () => bar(now({ state: 'failed', at: 0, length: 0 })) }

/** On the episode's own page, and what a list says of it: what is left, or how long it is. */
export const Page: StoryObj = {
  render: () => (
    <PlayerContext value={still(now())}>
      <div className="mx-auto max-w-[38rem] bg-surface px-5 pb-8 lg:px-8">
        <Episode words={words} item={episode} />
        <ul className="-mx-3 mt-6">
          {[episode, { ...episode, id: 901, title: 'Come si misura un terremoto', position: undefined }].map((x) => (
            <ItemRow key={x.id} item={x} words={words} lang="it" now={NOW} onOpen={nothing} />
          ))}
        </ul>
      </div>
    </PlayerContext>
  ),
}
