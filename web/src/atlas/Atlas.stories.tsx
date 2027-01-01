import type { Meta, StoryObj } from '@storybook/react-vite'
import { useState } from 'react'
import type { EntityKind, NameOf } from '../api'
import { it as words } from '../i18n/words'
import { AtlasFront } from './AtlasFront'
import { NamePage } from './NamePage'
import { sampleAtlas, sampleName, sampleNames } from './sample'

// The atlas: the names of the articles on a map, and the page of one.
const meta: Meta = { title: 'Atlas/Atlante', parameters: { layout: 'fullscreen' } }
export default meta

const nothing = () => {}
const decide = () => ({
  selected: false,
  collections: [],
  onLater: nothing,
  onCollect: async () => true,
  onSkip: nothing,
  onRead: nothing,
  onKeep: nothing,
})

function Front({ typed: first = '', bare = false }: { typed?: string; bare?: boolean }) {
  const [typed, setTyped] = useState(first)
  const [kind, setKind] = useState<EntityKind | 'all'>('all')
  return (
    <div className="flex h-dvh bg-surface">
      <AtlasFront
        words={words}
        atlas={bare ? { names: [], ties: [], reading: false } : sampleAtlas}
        kind={kind}
        onKind={setKind}
        typed={typed}
        onTyped={setTyped}
        found={sampleNames.filter((n) => n.name.toLowerCase().includes(typed.toLowerCase()))}
        onOpen={nothing}
        onMenu={nothing}
      />
    </div>
  )
}

const Name = ({ name }: { name?: NameOf | null }) => (
  <div className="flex h-dvh bg-surface">
    <NamePage
      words={words}
      lang="it"
      now={Date.parse('2026-12-31T12:00:00Z')}
      id={4}
      name={name}
      pressed={sampleNames[3]}
      decide={decide}
      onName={nothing}
      onFront={nothing}
      onOpen={nothing}
      onOpenKept={nothing}
      onChanged={nothing}
      onAll={nothing}
      onSource={nothing}
      onWatch={nothing}
      onKnow={nothing}
      onKind={nothing}
      onHide={nothing}
      onSame={nothing}
      onBack={nothing}
      onMenu={nothing}
    />
  </div>
)

export const Mappa: StoryObj = { render: () => <Front /> }
export const Ricerca: StoryObj = { render: () => <Front typed="mi" /> }
export const Vuoto: StoryObj = { render: () => <Front bare /> }
export const UnNome: StoryObj = { name: 'Un nome', render: () => <Name name={sampleName} /> }
export const Tolto: StoryObj = { render: () => <Name name={null} /> }
