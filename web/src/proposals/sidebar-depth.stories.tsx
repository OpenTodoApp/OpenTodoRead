import type { Meta, StoryObj } from '@storybook/react-vite'
import type { ReactNode } from 'react'
import { it as words } from '../i18n/words'
import { ItemRow } from '../reader/ItemRow'
import { Sidebar } from '../reader/Sidebar'
import { Icon, Logo, SidebarGroup, SidebarItem, type IconName } from '../ui'
import { items, labels, NOW, sources, talked, watchers } from './api-fixtures'

// Proposals for the sidebar's depth and colour (OpenSpec change sidebar-depth): pixari found it flat, its text all of
// one colour. Every colour comes from the theme, so each works in all of them.
const meta: Meta = { title: 'Proposals/sidebar-depth', parameters: { layout: 'fullscreen' } }
export default meta

const nothing = () => {}

const real = (
  <Sidebar
    words={words}
    me={{ email: 'ada@example.com', name: 'Ada' }}
    version="0.6.0"
    place={{ show: 'unread' }}
    five={5}
    sources={sources}
    labels={labels}
    talked={talked.slice(0, 3)}
    watchers={watchers}
    onPlace={nothing}
    onNewWatcher={nothing}
    onMemory={nothing}
    onStatsPage={nothing}
    onSourcesPage={nothing}
    onRoutesPage={nothing}
    onGalaxyPage={nothing}
    onSearch={nothing}
    onAdd={nothing}
    onSettings={nothing}
  />
)

/** The list and a well for the article, to judge the sidebar beside them. */
function Content() {
  return (
    <>
      <main className="min-w-0 flex-1 border-r border-default px-1 pt-4">
        <h1 className="px-3 pb-3 text-title font-semibold text-strong">{words.yourPicks(5)}</h1>
        <ul>
          {items.slice(0, 7).map((it, i) => (
            <ItemRow key={it.id} item={it} words={words} lang="it" now={NOW} active={i === 1} onOpen={nothing} />
          ))}
        </ul>
      </main>
      <div className="flex-1 bg-surface px-8 pt-10">
        <h2 className="font-serif text-h1 text-strong">{items[1].title}</h2>
        <p className="mt-4 font-serif text-prose text-default">{items[1].summary}</p>
      </div>
    </>
  )
}

const flat = (sidebar: ReactNode) => (
  <div className="flex h-dvh bg-sidebar">
    <div className="w-full shrink-0 border-r border-default lg:w-60">{sidebar}</div>
    <div className="flex min-w-0 flex-1 bg-canvas max-lg:hidden">
      <Content />
    </div>
  </div>
)

const sheet = (sidebar: ReactNode) => (
  <div className="flex h-dvh bg-sidebar">
    <div className="w-full shrink-0 lg:w-60">{sidebar}</div>
    <div className="my-2 mr-2 flex min-w-0 flex-1 overflow-hidden rounded-surface border border-default bg-canvas shadow-2 max-lg:hidden">
      <Content />
    </div>
  </div>
)

// A step behind the content, three tones of text, and the theme's accent on the current place.
export const AUnGradinoSotto: StoryObj = { render: () => flat(real) }

// The same, and the content is one sheet laid on the column, as in OpenTodo.
export const BIlFoglio: StoryObj = { render: () => sheet(real) }

const places: [IconName, string, string, number?][] = [
  ['sparkles', words.tabToday, 'orange', 5],
  ['clock', words.later, 'violet'],
  ['newspaper', words.everything, 'blue', 30],
  ['library', words.memory, 'green'],
  ['route', words.routes, 'pink'],
  ['rss', words.sources, 'teal'],
  ['chart-column', words.stats.title, 'indigo'],
]

// The sheet, and each place with a hue of its own.
export const COgniLuogoUnColore: StoryObj = {
  render: () =>
    sheet(
      <div className="px-3 pt-3">
        <span className="flex h-8 items-center gap-2 px-2">
          <Logo size={22} />
          <span className="font-semibold tracking-tight text-strong">{words.name}</span>
        </span>
        <nav aria-label={words.show} className="mt-2 space-y-1">
          {places.map(([icon, label, hue, count], i) => (
            <SidebarItem
              key={label}
              label={label}
              count={count}
              active={i === 0}
              leading={
                <span
                  data-hue={hue}
                  className="flex size-5 items-center justify-center rounded-chip bg-hue-soft text-hue"
                >
                  <Icon name={icon} size="xs" />
                </span>
              }
            />
          ))}
        </nav>
        <SidebarGroup title={words.watchers}>
          {watchers.map((w) => (
            <SidebarItem key={w.id} icon="eye" label={w.name} count={w.new} tone={w.new ? 'own' : 'quiet'} />
          ))}
        </SidebarGroup>
        <SidebarGroup title={words.labels}>
          {labels.map((l) => (
            <SidebarItem key={l.label} icon="tag" label={l.label} count={l.unread} tone={l.unread ? 'own' : 'quiet'} />
          ))}
        </SidebarGroup>
      </div>,
    ),
}
