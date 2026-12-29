import type { Meta, StoryObj } from '@storybook/react-vite'
import type { Engine } from '../api'
import { it as words } from '../i18n/words'
import { FindField, FoundSites } from './FindSites'
import { notSearched, sites } from './fixtures'
import type { Discover, Proposed } from './useDiscover'
import { EngineDialog, WebEngine } from './WebEngine'

export default { title: 'Reader/Find sites' } satisfies Meta

const nothing = () => {}
const about = 'fisica spiegata bene'

const page = (found: Partial<Discover>) => (
  <main className="min-h-dvh bg-surface">
    <div className="mx-auto max-w-[64rem] px-5 pt-6 pb-16 lg:px-10 lg:pt-14">
      <h1 className="page-title">{words.explore}</h1>
      <FindField words={words} about={found.about ?? ''} busy={!!found.busy} onSearch={nothing} onClose={nothing} />
      {found.about && (
        <FoundSites
          words={words}
          found={{ ...notSearched, ...found }}
          onLook={nothing}
          onFollowSubject={nothing}
          onOpen={nothing}
          onEngine={nothing}
        />
      )}
    </div>
  </main>
)

const all: Proposed[] = sites.map((site) => ({ site }))

// What a search found: one followed, one put away for good.
export const Found: StoryObj = {
  render: () =>
    page({ about, sites: [all[0], { ...all[1], did: 'following' }, all[2], { ...all[3], did: 'refused' }] }),
}

// The sites come one at a time, and the places of the next are kept.
export const Searching: StoryObj = { render: () => page({ about, busy: true, sites: all.slice(0, 1) }) }

export const Nothing: StoryObj = { render: () => page({ about: 'zzyzx', sites: [] }) }

// The engine said no: what is there stays, and the key is one press away.
export const Refused: StoryObj = { render: () => page({ about, sites: [], problem: 'engine_key' }) }

const off: Engine = { engine: '', hasKey: false, ready: false }

// Searching without an engine asks for one, and then goes on by itself.
export const AskEngine: StoryObj = {
  render: () => <EngineDialog words={words} engine={off} searching onClose={nothing} onReady={nothing} />,
}

// In the settings: an engine in use, and one of the person's own.
export const Engines: StoryObj = {
  render: () => (
    <div className="grid max-w-3xl gap-10 bg-surface p-6">
      <WebEngine words={words} engine={{ engine: 'brave', hasKey: true, ready: true }} onChange={nothing} />
      <WebEngine
        words={words}
        engine={{ engine: 'searxng', url: 'http://localhost:8888', hasKey: false, ready: true }}
        onChange={nothing}
      />
    </div>
  ),
}
