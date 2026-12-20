import { Fragment } from 'react'
import type { Meta, StoryObj } from '@storybook/react-vite'
import { it as words } from '../i18n/words'
import { ItemRow } from '../reader/ItemRow'
import { BrandLine, Button, Icon, Logo, SidebarGroup, SidebarItem, type IconName } from '../ui'
import { items, NOW, watchers } from './api-fixtures'

// Proposals for watchers (OpenSpec change watchers): standing questions over what arrives, "tell me when someone
// writes about sqlite-vec 1.0". Where they live, how one is made, and how its new articles show. One story per
// alternative; shots: `make proposal-shots NAME=watchers`.
const meta: Meta = { title: 'Proposals/watchers', parameters: { layout: 'fullscreen' } }
export default meta

const nothing = () => {}
const sqlite = items.filter((i) => /SQLite|Postgres|database/i.test(i.title + i.summary))
const found = sqlite.length >= 3 ? sqlite : items.slice(0, 5)

/** The sidebar of the app (the frame the maintainer chose), with the watchers where each proposal puts them. */
function Bar({ group, page }: { group?: boolean; page?: boolean }) {
  const dest: [IconName, string, number?][] = [
    ['newspaper', words.edition],
    ['inbox', words.unread, 30],
    ['star', words.saved],
    ['list', words.everything],
  ]
  return (
    <aside className="flex h-full w-60 shrink-0 flex-col border-r border-default">
      <div className="flex items-center gap-2 px-5 pt-4">
        <Logo size={22} />
        <span className="font-semibold tracking-tight text-strong">{words.name}</span>
      </div>
      <div className="min-h-0 flex-1 overflow-y-auto px-3 pt-3">
        <nav aria-label={words.show} className="space-y-0.5">
          {dest.map(([icon, label, count]) => (
            <SidebarItem key={label} icon={icon} label={label} count={count} onClick={nothing} />
          ))}
          {page && <SidebarItem icon="eye" label="Osservatori" count={4} active onClick={nothing} />}
        </nav>
        {group && (
          <SidebarGroup
            title="Osservatori"
            actions={
              <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label="Nuovo osservatore">
                <Icon name="plus" size="xs" />
              </Button>
            }
          >
            {watchers.map((w, i) => (
              <SidebarItem
                key={w.id}
                icon={w.entityId ? 'map-pin' : 'eye'}
                label={w.name}
                count={w.new}
                active={i === 0}
                onClick={nothing}
              />
            ))}
          </SidebarGroup>
        )}
        <SidebarGroup title={words.sources}>
          {['Il Post', 'Internazionale', 'Database Weekly'].map((s) => (
            <SidebarItem key={s} icon="rss" label={s} onClick={nothing} />
          ))}
        </SidebarGroup>
      </div>
      <div className="px-3 pb-3">
        <BrandLine name={words.name} version="0.4.0" />
      </div>
    </aside>
  )
}

/** A watcher's articles: the new ones first, then the rest under a quiet line. */
function WatcherList({ phone }: { phone?: boolean }) {
  return (
    <section className="flex min-h-0 w-full flex-col lg:w-[400px] lg:shrink-0 lg:border-r lg:border-default">
      <header className="flex flex-col gap-1 px-4 pt-4 pb-3">
        <div className="flex items-center gap-2">
          {phone && (
            <Button variant="ghost" size="sm" className="ui-btn--icon -ml-2 lg:hidden" aria-label={words.menu}>
              <Logo size={22} />
            </Button>
          )}
          <h1 className="min-w-0 truncate text-h1 text-strong">SQLite</h1>
          <Button variant="ghost" size="sm" className="ui-btn--icon ml-auto" aria-label="Modifica l’osservatore">
            <Icon name="settings" />
          </Button>
        </div>
        <p className="text-meta text-muted">«sqlite» · 3 nuovi · avvisa ntfy.sh</p>
      </header>
      <ul className="flex-1 overflow-y-auto px-2 pb-4">
        {found.map((it, i) => (
          <Fragment key={it.id}>
            {i === 3 && (
              <li className="px-4 pt-4 pb-1 text-hint font-semibold tracking-wide text-faint uppercase">Già visti</li>
            )}
            <ItemRow item={{ ...it, read: i >= 3 }} words={words} lang="it" active={false} now={NOW} onOpen={nothing} />
          </Fragment>
        ))}
      </ul>
    </section>
  )
}

/** The search, where a watcher is born: what you are searching for, kept. */
function SearchToWatch() {
  return (
    <div className="flex items-center gap-2 px-4 pb-3">
      <label className="flex h-9 min-w-0 flex-1 items-center gap-2 rounded-control bg-sunken px-3 text-faint">
        <Icon name="search" />
        <span className="text-body text-default">sqlite-vec</span>
      </label>
      <Button size="sm">
        <Icon name="eye" /> Osserva
      </Button>
    </div>
  )
}

/* A: Nella barra. Watchers are a group of the sidebar, like OpenTodo's saved views, each with its new count. Opening
   one lists what it found, the new first; the gear edits it (name, words, the address to tell). A watcher is born from
   a search: "Osserva" keeps what you searched for. */
function InTheBar() {
  return (
    <div className="flex h-dvh bg-canvas">
      <div className="hidden lg:flex">
        <Bar group />
      </div>
      <div className="flex min-w-0 flex-1 flex-col lg:flex-row">
        <div className="flex min-h-0 flex-1 flex-col lg:max-w-[400px]">
          <WatcherList phone />
        </div>
        <main className="hidden min-w-0 flex-1 flex-col bg-surface lg:flex">
          <div className="pt-6">
            <SearchToWatch />
          </div>
          <p className="px-6 text-meta text-faint">Come nasce un osservatore: dalla ricerca.</p>
        </main>
      </div>
    </div>
  )
}

/* B: Una pagina. "Osservatori" is a destination, like Edition; its page lists every watcher as a card with its newest
   matches, and makes new ones. Everything in one place, one more click to reach. */
function OnePage() {
  return (
    <div className="flex h-dvh bg-canvas">
      <div className="hidden lg:flex">
        <Bar page />
      </div>
      <main className="min-w-0 flex-1 overflow-y-auto">
        <div className="mx-auto flex max-w-[49rem] flex-col gap-4 px-4 py-6 lg:px-8">
          <div className="flex items-center gap-2">
            <h1 className="text-h1 text-strong">Osservatori</h1>
            <Button variant="primary" size="sm" className="ml-auto">
              <Icon name="plus" /> Nuovo
            </Button>
          </div>
          {watchers.map((w, wi) => (
            <section key={w.id} className="rounded-card border border-soft bg-surface px-4 py-3">
              <div className="flex items-center gap-2">
                <Icon name={w.entityId ? 'map-pin' : 'eye'} className="text-muted" />
                <h2 className="font-semibold text-strong">{w.name}</h2>
                {w.new > 0 && <span className="text-meta text-accent tabular-nums">{w.new} nuovi</span>}
                <span className="ml-auto text-meta text-faint">{w.hook ? 'avvisa ntfy.sh' : ''}</span>
              </div>
              <ul className="mt-2 divide-y divide-soft">
                {found.slice(wi, wi + 3).map((it) => (
                  <li key={it.id} className="flex gap-2 py-2 text-body">
                    <span className="min-w-0 flex-1 truncate text-default">{it.title}</span>
                    <span className="shrink-0 text-meta text-faint">{it.source}</span>
                  </li>
                ))}
              </ul>
            </section>
          ))}
        </div>
      </main>
    </div>
  )
}

/* C: Nell'edizione. What watchers found leads the edition, in a block of its own above the news; in the sidebar they
   are a group as in A. The morning shows what you asked to be told first. */
function InTheEdition() {
  return (
    <div className="flex h-dvh bg-canvas">
      <div className="hidden lg:flex">
        <Bar group />
      </div>
      <main className="min-w-0 flex-1 overflow-y-auto bg-surface">
        <div className="mx-auto max-w-[40rem] px-6 py-8">
          <p className="text-meta text-muted">Domenica 20 dicembre</p>
          <h1 className="font-serif text-[2.5rem] leading-tight text-strong">L’edizione</h1>
          <section className="mt-6 rounded-card bg-accent-soft px-4 py-3">
            <h2 className="flex items-center gap-2 text-meta font-semibold text-on-accent-soft">
              <Icon name="eye" /> Dai tuoi osservatori
            </h2>
            <ul className="mt-2 space-y-2">
              {found.slice(0, 3).map((it) => (
                <li key={it.id} className="text-body text-default">
                  <span className="text-meta text-muted">SQLite · </span>
                  {it.title}
                </li>
              ))}
            </ul>
          </section>
          <ol className="mt-6 space-y-5">
            {items.slice(0, 4).map((it, i) => (
              <li key={it.id} className="flex gap-4 border-t border-soft pt-4">
                <span className="text-meta text-faint tabular-nums">{i + 1}</span>
                <span className="font-serif text-xl text-strong">{it.title}</span>
              </li>
            ))}
          </ol>
        </div>
      </main>
    </div>
  )
}

export const A_Nella_barra: StoryObj = { name: 'A · Nella barra', render: () => <InTheBar /> }
export const B_Una_pagina: StoryObj = { name: 'B · Una pagina', render: () => <OnePage /> }
export const C_Nell_edizione: StoryObj = { name: 'C · Nell’edizione', render: () => <InTheEdition /> }
