import type { Meta, StoryObj } from '@storybook/react-vite'
import { useState, type ReactNode } from 'react'
import { api, type ServiceView } from '../api'
import { it as words } from '../i18n/words'
import { Connect, Service, Services } from './Services'

// Settings › Other services: Notion, a folder of files and an address of one's own, each a card.
const meta: Meta = {
  title: 'Settings/Services',
  parameters: { layout: 'fullscreen' },
  beforeEach: () => {
    const was = api.hookKey
    api.hookKey = () => Promise.resolve({ key: 'whsec_an-example-key' })
    return () => {
      api.hookKey = was
    }
  },
}
export default meta

const nothing = () => {}
const off = (name: ServiceView['name']): ServiceView => ({ name, connected: false, sent: 0, waiting: 0, refused: [] })
const notion: ServiceView = {
  name: 'notion',
  connected: true,
  account: 'Gli appunti di Ada',
  address: 'https://www.notion.so/d1',
  choices: { what: 'marked', text: true },
  sent: 128,
  waiting: 0,
  refused: [{ id: 4, title: 'Una pagina molto strana', why: 'body failed validation' }],
}

const frame = (children: ReactNode) => (
  <div className="min-h-dvh bg-canvas px-4 py-6">
    <main className="mx-auto max-w-[45rem] space-y-6">
      <h1 className="text-h1 text-strong">{words.services}</h1>
      <div className="space-y-4">{children}</div>
    </main>
  </div>
)

function Card({ service }: { service: ServiceView }) {
  const [s, setS] = useState(service)
  return <Service words={words} service={s} onChange={setS} onNote={nothing} opened />
}

export const Closed: StoryObj = {
  beforeEach: () => {
    const was = api.services
    const list: ServiceView[] = [
      { ...notion, refused: [] },
      { ...off('folder'), connected: true, account: 'ada', sent: 41, waiting: 3, why: 'unreachable' },
      off('hook'),
    ]
    api.services = () => Promise.resolve({ services: list })
    return () => {
      api.services = was
    }
  },
  render: () =>
    frame(
      <Services
        words={words}
        me={{ email: 'ada@example.com', name: 'Ada' }}
        demo={false}
        onNote={nothing}
        onFail={nothing}
      />,
    ),
}
export const Connected: StoryObj = { render: () => frame(<Card service={notion} />) }
export const TokenExpired: StoryObj = {
  render: () => frame(<Card service={{ ...notion, refused: [], waiting: 5, why: 'token' }} />),
}
export const ConnectNotion: StoryObj = {
  render: () =>
    frame(
      <div className="rounded-card border border-soft bg-surface px-4">
        <Connect
          words={words}
          name="notion"
          onConnected={nothing}
          start={{ ok: true, account: 'Gli appunti di Ada', pages: [{ id: 'workspace', title: '' }] }}
        />
      </div>,
    ),
}
export const ConnectFolder: StoryObj = { render: () => frame(<Card service={off('folder')} />) }
export const ConnectAddress: StoryObj = { render: () => frame(<Card service={off('hook')} />) }
