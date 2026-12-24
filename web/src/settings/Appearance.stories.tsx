import type { Meta, StoryObj } from '@storybook/react-vite'
import { useState } from 'react'
import type { Side, Theme } from '../api'
import { it as words } from '../i18n/words'
import catalogue from '../theme/catalogue.json'
import nord from '../theme/builtin/nord.json'
import solarized from '../theme/builtin/solarized-light.json'
import type { ThemeDocument } from '../theme/kit/theme-kit.js'
import accents from '../theme/accents.json'
import { Accents } from '../theme/Accents'
import { AddTheme } from '../theme/AddTheme'
import { ThemeCards } from '../theme/ThemeCards'

// The theme cards and the sheet that shows a theme before it is added.
const meta: Meta = { title: 'Settings/Appearance', parameters: { layout: 'fullscreen' } }
export default meta

const themes = (kind: Side): Theme[] => [
  { id: `builtin:opentodo-${kind}`, name: `OpenTodo ${kind === 'light' ? 'Light' : 'Dark'}`, author: 'OpenTodo', kind },
  ...catalogue
    .filter((t) => t.kind === kind)
    .map((t) => ({ id: `builtin:${t.id}`, name: t.name, author: t.author, kind })),
]

function Side({ kind, first }: { kind: Side; first: string }) {
  const [value, setValue] = useState(first)
  const label = kind === 'light' ? words.modeLight : words.modeDark
  return <ThemeCards words={words} label={label} themes={themes(kind)} value={value} onChange={setValue} />
}

export const Themes: StoryObj = {
  render: () => (
    <main className="mx-auto max-w-[45rem] space-y-8 px-4 py-6">
      <h1 className="text-h1 text-strong">{words.appearance}</h1>
      <Side kind="light" first="builtin:opentodo-light" />
      <Side kind="dark" first="builtin:nord" />
      <Accents words={words} value={accents[6]} onChange={() => {}} />
    </main>
  ),
}

export const Add: StoryObj = {
  render: () => (
    <AddTheme
      words={words}
      docs={[solarized, nord] as ThemeDocument[]}
      full={false}
      onAdd={async () => {}}
      onClose={() => {}}
    />
  ),
}
