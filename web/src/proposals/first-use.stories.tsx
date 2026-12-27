import type { Meta, StoryObj } from '@storybook/react-vite'
import type { ReactNode } from 'react'
import { it as words } from '../i18n/words'
import { EmptyList } from '../reader/ListNotes'
import { TabBar } from '../reader/TabBar'
import { Button, Icon, Logo, SidebarItem, type IconName } from '../ui'

// The first use of Read, walked from an empty server (2026-12-22). Two things to choose: what a person who follows
// nothing sees first (A, B), and which places the sidebar has (C, D).
const meta: Meta = { title: 'Proposals/first-use', parameters: { layout: 'fullscreen' } }
export default meta

const nothing = () => {}

type Spot = [IconName, string, number?]
const now: Spot[][] = [
  [
    ['inbox', 'Da leggere', 18],
    ['clock', 'Più tardi'],
    ['star', 'Salvati'],
    ['list', 'Tutto'],
    ['library', 'Memoria'],
    ['layers', 'Raccolte'],
    ['rss', 'Fonti'],
    ['chart-column', 'Statistiche'],
  ],
]
const three: Spot[][] = [
  [
    ['sparkles', 'Oggi', 5],
    ['clock', 'Più tardi'],
    ['newspaper', 'Tutto', 18],
  ],
  [
    ['library', 'Memoria'],
    ['layers', 'Raccolte'],
  ],
  [
    ['rss', 'Fonti'],
    ['chart-column', 'Statistiche'],
  ],
]

function Places({ groups, empty }: { groups: Spot[][]; empty?: boolean }) {
  return (
    <div className="w-60 px-3 pt-3">
      <span className="flex items-center gap-2 px-2 pb-2">
        <Logo size={22} />
        <span className="font-semibold tracking-tight text-strong">{words.name}</span>
      </span>
      {groups.map((g, i) => (
        <nav key={i} aria-label={g[0][1]} className={`space-y-0.5 ${i ? 'mt-4' : ''}`}>
          {g.map(([icon, label, count], j) => (
            <SidebarItem key={label} icon={icon} label={label} count={empty ? 0 : count} active={i + j === 0} />
          ))}
        </nav>
      ))}
    </div>
  )
}

function Screen({ groups, children }: { groups: Spot[][]; children: ReactNode }) {
  return (
    <div className="flex min-h-dvh bg-canvas">
      <aside className="border-r border-default max-lg:hidden">
        <Places groups={groups} empty />
      </aside>
      <main className="flex min-w-0 flex-1 flex-col">
        <div className="flex items-center gap-2 px-4 pt-4 lg:hidden">
          <Logo size={22} />
        </div>
        {children}
      </main>
      <TabBar words={words} current="today" onTab={nothing} onAsk={nothing} />
    </div>
  )
}

export const AUnIndirizzo: StoryObj = {
  render: () => (
    <Screen groups={now}>
      <div className="mx-auto flex w-full max-w-[40rem] flex-col gap-8 px-4 pt-[14vh] lg:px-8">
        <h1 className="font-serif text-[2rem] leading-tight text-strong">Quale sito ti piace leggere?</h1>
        <form className="flex items-center gap-2 border-b border-strong pb-2" onSubmit={(e) => e.preventDefault()}>
          <input
            aria-label={words.address}
            placeholder="Il suo indirizzo"
            className="min-h-11 min-w-0 flex-1 bg-transparent text-h2 font-normal text-strong outline-none placeholder:text-muted"
          />
          <Button variant="primary" type="submit">
            {words.look}
          </Button>
        </form>
        <ul className="-mx-3 flex flex-col">
          {(
            [
              ['list', 'Le fonti di un altro lettore', 'Un file OPML'],
              ['mail', 'Le newsletter della tua casella', 'Via IMAP'],
            ] as [IconName, string, string][]
          ).map(([icon, label, how]) => (
            <li key={label}>
              <button
                type="button"
                className="flex min-h-12 w-full cursor-pointer items-center gap-3 rounded-control px-3 text-left text-body text-default hover:bg-hover"
              >
                <Icon name={icon} className="text-muted" />
                <span className="min-w-0 flex-1">{label}</span>
                <span className="text-meta text-muted">{how}</span>
                <Icon name="chevron-right" className="text-muted" />
              </button>
            </li>
          ))}
        </ul>
      </div>
    </Screen>
  ),
}

export const BComeOra: StoryObj = {
  render: () => (
    <Screen groups={now}>
      <div className="flex flex-1">
        <section className="w-full lg:max-w-[28.75rem] lg:border-r lg:border-default">
          <h1 className="px-6 pt-6 text-h1 text-strong">{words.unread}</h1>
          <EmptyList words={words} place={{ show: 'unread' }} noSources onAdd={nothing} onImport={nothing} />
        </section>
        <div className="flex-1 bg-surface max-lg:hidden" />
      </div>
    </Screen>
  ),
}

export const CIPosti: StoryObj = {
  render: () => (
    <div className="grid min-h-dvh grid-cols-2 bg-canvas lg:grid-cols-[repeat(2,20rem)] lg:justify-center lg:gap-16 lg:pt-16">
      {(
        [
          ['Ora', now],
          ['Proposta', three],
        ] as [string, Spot[][]][]
      ).map(([name, groups]) => (
        <section key={name} aria-label={name} className="overflow-hidden pt-6">
          <h2 className="px-5 pb-2 text-meta text-muted">{name}</h2>
          <Places groups={groups} />
        </section>
      ))}
    </div>
  ),
}
