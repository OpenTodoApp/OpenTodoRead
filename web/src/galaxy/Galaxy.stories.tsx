import type { Meta, StoryObj } from '@storybook/react-vite'
import { useState } from 'react'
import { it as words } from '../i18n/words'
import { GalaxyView, nothingChosen, type Chosen } from './GalaxyView'
import { sampleFollowed, sampleGalaxy, sampleWorlds } from './sample'

// The galaxy: the map of the articles by meaning, and what is chosen on it.
const meta: Meta = { title: 'Galaxy/Galassia', parameters: { layout: 'fullscreen' } }
export default meta

const nothing = () => {}
const galaxy = sampleGalaxy()
const memory = galaxy.stars.filter((s) => s.theme === 6)
const universe = sampleWorlds()
const ids = memory.slice(0, 20).map((s) => s.id)

function View({
  first,
  found = null,
  undo,
  picked = null,
  close = [],
  selected,
}: {
  first?: Partial<Chosen>
  found?: number[] | null
  undo?: boolean
  picked?: ReadonlySet<number> | null
  close?: typeof galaxy.stars
  /** The names of the sources selected, by a touch in the sky. */
  selected?: string[]
}) {
  const [chosen, setChosen] = useState<Chosen>({ ...nothingChosen, ...first })
  const [picking, setPicking] = useState(picked)
  return (
    <div className="flex h-dvh bg-canvas">
      <GalaxyView
        words={words}
        lang="it"
        galaxy={chosen.by === 'source' ? universe.galaxy : galaxy}
        worlds={universe.worlds}
        sources={sampleFollowed(universe.worlds)}
        selecting={selected}
        chosen={chosen}
        onChosen={setChosen}
        query={found ? 'memoria' : ''}
        onQuery={nothing}
        found={found}
        known={new Map()}
        close={close}
        collections={['Case', 'Cucina', 'Spazio', 'Tecnologia/Cervello', 'Tecnologia/Database']}
        undo={undo ? { text: words.many.read(12), back: nothing } : undefined}
        problem=""
        picking={picking}
        onPicking={setPicking}
        onLook={nothing}
        onOpen={nothing}
        onList={nothing}
        onChange={async () => true}
        onCopy={nothing}
        onProblem={nothing}
        onSources={async () => true}
        onSubject={nothing}
        onStart={nothing}
        onMenu={nothing}
      />
    </div>
  )
}

export const Mappa: StoryObj = { render: () => <View /> }
export const UnTema: StoryObj = { name: 'Un tema', render: () => <View first={{ group: '2' }} undo /> }
export const Raccolte: StoryObj = { render: () => <View first={{ by: 'collection' }} /> }
export const UnaRaccolta: StoryObj = {
  name: 'Una raccolta',
  render: () => (
    <View
      first={{ by: 'collection', group: 'Tecnologia/Cervello' }}
      close={memory.filter((s) => !s.collections).slice(0, 7)}
    />
  ),
}
export const UnArticolo: StoryObj = { name: 'Un articolo', render: () => <View first={{ trail: [3] }} /> }
export const Ricerca: StoryObj = { render: () => <View found={ids} /> }
export const Scelti: StoryObj = { render: () => <View picked={new Set(ids)} /> }
export const Fonti: StoryObj = { render: () => <View first={{ by: 'source' }} /> }
export const UnaFonte: StoryObj = {
  name: 'Una fonte',
  render: () => <View first={{ by: 'source', group: 's7' }} />,
}
export const FontiScelte: StoryObj = {
  name: 'Fonti scelte',
  render: () => <View first={{ by: 'source' }} selected={['s4', 's5']} />,
}
