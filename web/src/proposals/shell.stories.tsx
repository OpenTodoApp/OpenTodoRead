import type { Meta, StoryObj } from '@storybook/react-vite'
import { useState } from 'react'
import { it as words } from '../i18n/words'
import { EditionView } from '../reader/EditionView'
import { ItemRow } from '../reader/ItemRow'
import { BrandLine, Button, Icon, SidebarGroup, SidebarItem, type IconName } from '../ui'
import { hueOf } from '../ui'
import { edition, items, labels, NOW, sources, talked } from './api-fixtures'

// Proposals for the app's frame (OpenSpec change app-shell): Read as a system to fetch, analyse and organise, and to
// read, laid out as OpenTodo's shell (its Sidebar, SidebarFooter and SidebarBrandLine), with the logo always in sight.
// One story per alternative; shots: `make proposal-shots NAME=shell`.
const meta: Meta = { title: 'Proposals/shell', parameters: { layout: 'fullscreen' } }
export default meta

const nothing = () => {}
const folders = [...new Set(sources.map((s) => s.folder))]

function Header({ rail }: { rail?: boolean }) {
  return (
    <div className={`flex items-center gap-1 pt-3 ${rail ? 'flex-col' : ''}`}>
      <span className={`flex min-w-0 items-center gap-2 ${rail ? '' : 'flex-1 px-2'}`}>
        <img src="/icon.svg" alt="" width={22} height={22} />
        {!rail && <span className="truncate font-semibold tracking-tight text-strong">{words.name}</span>}
      </span>
      <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label={words.search}>
        <Icon name="search" />
      </Button>
    </div>
  )
}

const destinations: [IconName, string, number | undefined][] = [
  ['newspaper', words.edition, undefined],
  ['inbox', words.unread, 30],
  ['star', words.saved, 2],
  ['list', words.everything, undefined],
]

/** The sidebar as OpenTodo's: header, destinations, groups, the account and the brand line at the foot. */
function Sidebar() {
  const [open, setOpen] = useState<Record<string, boolean>>({ Notizie: true })
  return (
    <div className="flex h-full flex-col">
      <div className="px-3">
        <Header />
      </div>
      <div className="min-h-0 flex-1 overflow-y-auto px-3 pt-2 pb-2">
        <nav aria-label={words.show} className="space-y-0.5">
          {destinations.map(([icon, label, count], i) => (
            <SidebarItem key={label} icon={icon} label={label} count={count} active={i === 1} onClick={nothing} />
          ))}
        </nav>
        <SidebarGroup title={words.talkedAbout}>
          {talked.slice(0, 4).map((t) => (
            <SidebarItem
              key={t.id}
              icon={t.kind === 'place' ? 'map-pin' : 'hash'}
              label={t.name}
              count={t.count}
              onClick={nothing}
            />
          ))}
        </SidebarGroup>
        <SidebarGroup
          title={words.sources}
          actions={
            <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label={words.addSource}>
              <Icon name="plus" size="xs" />
            </Button>
          }
        >
          {folders.map((f) => (
            <div key={f}>
              <SidebarItem
                icon="folder"
                label={f}
                count={sources.filter((s) => s.folder === f).reduce((n, s) => n + s.unread, 0)}
                onClick={() => setOpen((o) => ({ ...o, [f]: !o[f] }))}
              />
              {open[f] && (
                <div className="ms-4 space-y-0.5">
                  {sources
                    .filter((s) => s.folder === f)
                    .map((s) => (
                      <SidebarItem
                        key={s.id}
                        leading={<span data-hue={hueOf(s.name)} className="size-2 rounded-full bg-hue-solid" />}
                        label={s.name}
                        count={s.unread}
                        onClick={nothing}
                      />
                    ))}
                </div>
              )}
            </div>
          ))}
        </SidebarGroup>
        <SidebarGroup title={words.labels}>
          {labels.map((l) => (
            <SidebarItem key={l.label} icon="tag" label={l.label} count={l.unread} onClick={nothing} />
          ))}
        </SidebarGroup>
      </div>
      <div className="shrink-0 px-3 pt-2 pb-3">
        <div className="flex items-center gap-0.5">
          <button
            type="button"
            className="flex min-h-8 min-w-0 flex-1 items-center gap-2 rounded-control px-1.5 text-body text-muted hover:bg-hover"
          >
            <span className="flex size-6 items-center justify-center rounded-full bg-accent-soft text-meta font-semibold text-on-accent-soft">
              A
            </span>
            <span className="truncate">Ada</span>
          </button>
          <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label={words.settings}>
            <Icon name="settings" />
          </Button>
        </div>
        <BrandLine name={words.name} version="0.4.0" />
      </div>
    </div>
  )
}

function List({ phone }: { phone?: boolean }) {
  return (
    <section className="flex min-h-0 w-full flex-col lg:w-[380px] lg:shrink-0 lg:border-r lg:border-default">
      <header className="flex items-center gap-2 px-4 pt-4 pb-3">
        {phone && (
          <Button variant="ghost" size="sm" className="ui-btn--icon -ml-2" aria-label={words.menu}>
            <img src="/icon.svg" alt="" width={22} height={22} />
          </Button>
        )}
        <h1 className="text-h1 text-strong">{words.unread}</h1>
        <span className="mt-1 text-meta text-muted tabular-nums">30</span>
        <Button variant="ghost" size="sm" className="ui-btn--icon ml-auto" aria-label={words.markAllRead}>
          <Icon name="list-checks" />
        </Button>
      </header>
      <ul className="flex-1 overflow-y-auto px-2 pb-4">
        {items.map((it, i) => (
          <ItemRow
            key={it.id}
            item={it}
            words={words}
            lang="it"
            active={i === 0 && !phone}
            now={NOW}
            onOpen={nothing}
          />
        ))}
      </ul>
    </section>
  )
}

/* A: Come OpenTodo. The sidebar is always there on a computer, with the logo and name at its top, the destinations
   (edition, unread, saved, everything), what is talked about, sources in their folders, labels, and the account with
   the brand line at its foot. Then the list and the page (edition or article). On a phone the logo opens the same
   sidebar as a drawer. */
function AsOpenTodo() {
  return (
    <div className="flex h-dvh bg-canvas">
      <aside className="hidden w-60 shrink-0 border-r border-default lg:block">
        <Sidebar />
      </aside>
      <div className="flex min-w-0 flex-1">
        <div className="flex w-full lg:hidden">
          <List phone />
        </div>
        <div className="hidden min-w-0 flex-1 lg:flex">
          <List />
          <main className="min-w-0 flex-1 overflow-y-auto bg-surface">
            <EditionView
              words={words}
              lang="it"
              edition={edition}
              now={NOW}
              onOpen={nothing}
              onBack={nothing}
              onFinish={nothing}
            />
          </main>
        </div>
      </div>
    </div>
  )
}

const railItems: [IconName, string][] = [
  ['newspaper', words.edition],
  ['inbox', words.unread],
  ['star', words.saved],
  ['hash', words.talkedAbout],
  ['rss', words.sources],
  ['tag', words.labels],
]

/* B: Barra a icone. OpenTodo's rail, its sidebar folded: the logo at the top, one icon per destination, the settings
   and the account at the foot; the list keeps the quiet reader's pills for sources and topics. More room for reading,
   less in sight at once. */
function Rail() {
  return (
    <div className="flex h-dvh bg-canvas">
      <aside className="hidden w-14 shrink-0 flex-col items-center border-r border-default py-3 lg:flex">
        <img src="/icon.svg" alt="" width={24} height={24} />
        <nav aria-label={words.show} className="mt-4 flex flex-col gap-1">
          {railItems.map(([icon, label], i) => (
            <button
              key={label}
              type="button"
              aria-label={label}
              aria-current={i === 1 ? 'page' : undefined}
              className={`flex size-9 items-center justify-center rounded-control ${i === 1 ? 'bg-selected text-strong' : 'text-muted hover:bg-hover'}`}
            >
              <Icon name={icon} />
            </button>
          ))}
        </nav>
        <div className="mt-auto flex flex-col items-center gap-1">
          <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label={words.settings}>
            <Icon name="settings" />
          </Button>
          <span className="flex size-7 items-center justify-center rounded-full bg-accent-soft text-meta font-semibold text-on-accent-soft">
            A
          </span>
        </div>
      </aside>
      <div className="flex w-full lg:hidden">
        <List phone />
      </div>
      <div className="hidden min-w-0 flex-1 lg:flex">
        <List />
        <main className="min-w-0 flex-1 overflow-y-auto bg-surface">
          <EditionView
            words={words}
            lang="it"
            edition={edition}
            now={NOW}
            onOpen={nothing}
            onBack={nothing}
            onFinish={nothing}
          />
        </main>
      </div>
    </div>
  )
}

/** A, on a phone with the drawer open. */
function Drawer() {
  return (
    <div className="relative h-dvh bg-canvas">
      <List phone />
      <div className="absolute inset-0 bg-scrim" />
      <aside className="absolute inset-y-0 left-0 w-[85%] max-w-80 bg-canvas shadow-3">
        <Sidebar />
      </aside>
    </div>
  )
}

export const A_Come_OpenTodo: StoryObj = { name: 'A · Come OpenTodo', render: () => <AsOpenTodo /> }
export const A_Telefono_menu: StoryObj = { name: 'A · Telefono, menu aperto', render: () => <Drawer /> }
export const B_Barra_a_icone: StoryObj = { name: 'B · Barra a icone', render: () => <Rail /> }
