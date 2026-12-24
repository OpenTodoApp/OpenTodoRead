import type { Meta, StoryObj } from '@storybook/react-vite'
import { useState } from 'react'
import type { OTDChoices, OTDView } from '../api'
import { it as words } from '../i18n/words'
import { Connect, OpenTodoPage } from './OpenTodo'

// Settings › OpenTodo as the maintainer chose it (Proposals/opentodo, A · Una frase): two sentences to complete, the
// tasks as OpenTodo shows them, and the latest passages; before the link, the three steps and the form.
const meta: Meta = { title: 'Settings/OpenTodo', parameters: { layout: 'fullscreen' } }
export default meta

const nothing = () => {}

const view: OTDView = {
  linked: true,
  url: 'https://todo.example.com',
  account: 'Anna',
  checkedAt: '2026-12-18T09:40:00Z',
  sent: 12,
  open: 4,
  choices: {
    moments: ['later'],
    shape: 'each',
    link: 'read',
    project: 'p1',
    projectName: 'Da leggere',
    labels: [],
    back: true,
    forth: true,
    lang: 'it',
  },
  passages: [
    {
      item: 1,
      title: 'Una nuova dimostrazione del teorema dei quattro colori',
      source: 'Quanta Magazine',
      kind: 'sent',
      at: '2026-12-18T09:30:00Z',
    },
    {
      item: 2,
      title: 'SQLite 3.52 porta le colonne generate negli indici',
      source: 'SQLite News',
      kind: 'opentodo',
      at: '2026-12-18T08:10:00Z',
    },
    {
      item: 3,
      title: 'Leggere meno, ricordare di più',
      source: 'Field Notes',
      kind: 'read',
      at: '2026-12-17T20:00:00Z',
    },
    {
      item: 2,
      title: 'SQLite 3.52 porta le colonne generate negli indici',
      source: 'SQLite News',
      kind: 'sent',
      at: '2026-12-17T18:00:00Z',
    },
  ],
}

function Page({ shape = 'each', fresh }: { shape?: OTDChoices['shape']; fresh?: boolean }) {
  const [v, setV] = useState<OTDView>({
    ...view,
    ...(fresh ? { sent: 0, open: 0, passages: [] } : {}),
    choices: { ...view.choices, shape },
  })
  return (
    <div className="min-h-dvh bg-canvas px-4 py-6 lg:px-8">
      <div className="mx-auto max-w-[72rem]">
        <OpenTodoPage
          words={words}
          view={v}
          projects={[{ id: 'p1', name: 'Da leggere' }]}
          lang="it"
          busy={false}
          onChoose={(choices) => setV({ ...v, choices })}
          onSync={nothing}
          onUnlink={nothing}
        />
      </div>
    </div>
  )
}

export const Linked: StoryObj = { render: () => <Page /> }
export const JustLinked: StoryObj = { render: () => <Page fresh /> }
export const Digest: StoryObj = { render: () => <Page shape="day" /> }
export const Link: StoryObj = {
  render: () => (
    <div className="min-h-dvh bg-canvas px-4 py-6 lg:px-8">
      <div className="mx-auto max-w-[49rem]">
        <Connect words={words} onLinked={nothing} />
      </div>
    </div>
  ),
}
