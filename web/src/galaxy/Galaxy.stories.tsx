import type { Meta, StoryObj } from '@storybook/react-vite'
import { useState } from 'react'
import { it as words } from '../i18n/words'
import { GalaxyView, type Chosen } from './GalaxyView'
import { sampleGalaxy } from './sample'

// The galaxy: the map of the articles by meaning, and what is chosen on it.
const meta: Meta = { title: 'Galaxy/Galassia', parameters: { layout: 'fullscreen' } }
export default meta

const nothing = () => {}
const galaxy = sampleGalaxy()

function View({ first, lit = null, undo }: { first?: Chosen; lit?: number[] | null; undo?: boolean }) {
  const [chosen, setChosen] = useState<Chosen>(first ?? { theme: null, star: null })
  return (
    <div className="flex h-dvh bg-canvas">
      <GalaxyView
        words={words}
        lang="it"
        galaxy={galaxy}
        chosen={chosen}
        onChosen={setChosen}
        query={lit ? 'memoria' : ''}
        onQuery={nothing}
        lit={lit}
        undo={undo ? { count: 12, back: nothing } : undefined}
        onOpen={nothing}
        onKeep={nothing}
        onMarkRead={nothing}
        onMenu={nothing}
      />
    </div>
  )
}

export const Mappa: StoryObj = { render: () => <View /> }
export const UnTema: StoryObj = { name: 'Un tema', render: () => <View first={{ theme: 2, star: null }} undo /> }
export const UnArticolo: StoryObj = { name: 'Un articolo', render: () => <View first={{ theme: null, star: 3 }} /> }
export const Ricerca: StoryObj = {
  render: () => (
    <View
      lit={galaxy.stars
        .filter((s) => s.theme === 6)
        .slice(0, 20)
        .map((s) => s.id)}
    />
  ),
}
