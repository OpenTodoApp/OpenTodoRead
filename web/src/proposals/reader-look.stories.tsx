import type { Meta, StoryObj } from '@storybook/react-vite'
import type { ReactNode } from 'react'
import { Button, Chip, Icon, type IconName } from '../ui'
import { body, sources, stories, talked, type Story } from './fixtures'

// Proposals for the reader's look (OpenSpec change reader-look): one story per alternative, drawn with the
// primitives and fixture data, for the maintainer to choose before it is built. Shots: `make proposal-shots`.
const meta: Meta = { title: 'Proposals/reader-look', parameters: { layout: 'fullscreen' } }
export default meta

const open = stories[0]

function NavRow({
  icon,
  label,
  n,
  active,
  hue,
}: {
  icon?: IconName
  label: string
  n?: number
  active?: boolean
  hue?: Story['hue']
}) {
  return (
    <button
      type="button"
      aria-current={active ? 'page' : undefined}
      className={`flex h-8 w-full items-center gap-2.5 rounded-chip px-2 text-left text-body ${active ? 'bg-selected text-strong' : 'text-default hover:bg-hover'}`}
    >
      {hue ? (
        <span data-hue={hue} className="mx-[3px] size-2.5 shrink-0 rounded-full bg-hue-solid" />
      ) : (
        icon && <Icon name={icon} className={active ? 'text-strong' : 'text-muted'} />
      )}
      <span className="min-w-0 flex-1 truncate">{label}</span>
      {n !== undefined && <span className="text-meta text-muted tabular-nums">{n}</span>}
    </button>
  )
}

function Section({ title, children }: { title: string; children: ReactNode }) {
  return (
    <div className="mt-5 flex flex-col gap-px">
      <h2 className="px-2 pb-1 text-hint text-faint">{title}</h2>
      {children}
    </div>
  )
}

function ArticleBody({ size = 'md' }: { size?: 'md' | 'lg' }) {
  return (
    <div
      className={`flex flex-col gap-5 font-serif text-default ${size === 'lg' ? 'text-[1.25rem] leading-[1.7]' : 'text-[1.1875rem] leading-[1.65]'}`}
    >
      {body.map((p) => (
        <p key={p}>{p}</p>
      ))}
    </div>
  )
}

/* A: Precisione. OpenTodo's own language: the sidebar on the canvas, one inset surface with the list and the article,
   hairlines instead of boxes, colour only for a source's dot and the one action. */
const groups: [string, Story[]][] = [
  ['Oggi', stories.filter((s) => s.time !== 'ieri')],
  ['Ieri', stories.filter((s) => s.time === 'ieri')],
]

/** What the list is about, in one sentence, as OpenTodo's briefing. */
function Briefing() {
  return (
    <p className="mt-2 text-body text-default">
      Si parla soprattutto di <span className="font-medium text-accent">Unione Europea</span> (9 articoli) e di{' '}
      <span className="font-medium text-accent">intelligenza artificiale</span> (7). Il Post ne ha 14 da leggere.
    </p>
  )
}

function Precision() {
  return (
    <>
      <PhoneList />
      <PrecisionDesktop />
    </>
  )
}

function PrecisionDesktop() {
  return (
    <div className="hidden h-dvh bg-canvas lg:flex">
      <aside className="flex w-60 shrink-0 flex-col px-3 py-3">
        <div className="flex h-9 items-center gap-2 px-2 text-title text-strong">
          <img src="/icon.svg" alt="" width={20} height={20} /> Read
        </div>
        <div className="mt-3 flex flex-col gap-px">
          <NavRow icon="inbox" label="Da leggere" n={30} active />
          <NavRow icon="star" label="Salvati" n={4} />
          <NavRow icon="sparkles" label="Chiedi" />
        </div>
        <Section title="Se ne parla">
          {talked.map((t) => (
            <NavRow key={t.name} icon="hash" label={t.name} n={t.n} />
          ))}
        </Section>
        <Section title="Fonti">
          {sources.map((s) => (
            <NavRow key={s.name} hue={s.hue} label={s.name} n={s.unread} />
          ))}
        </Section>
        <div className="mt-auto flex flex-col gap-px">
          <NavRow icon="plus" label="Aggiungi una fonte" />
          <NavRow icon="settings" label="Impostazioni" />
        </div>
      </aside>
      <main className="my-2 mr-2 flex min-w-0 flex-1 rounded-surface border border-default bg-surface">
        <section className="flex w-[420px] shrink-0 flex-col border-r border-default">
          <header className="flex flex-col gap-1 border-b border-soft px-5 pt-5 pb-4">
            <div className="flex items-center gap-2">
              <h1 className="text-h1 text-strong">Da leggere</h1>
              <div className="ml-auto flex items-center">
                <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label="Cerca">
                  <Icon name="search" />
                </Button>
                <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label="Segna tutto letto">
                  <Icon name="list-checks" />
                </Button>
              </div>
            </div>
            <p className="text-meta text-muted">Domenica 20 dicembre · 30 articoli · 41 min</p>
            <Briefing />
          </header>
          <div className="flex-1 overflow-y-auto">
            {groups.map(([day, list]) => (
              <section key={day}>
                <h2 className="flex items-center gap-2 bg-raised px-5 py-1.5 text-meta font-medium text-default">
                  {day} <span className="text-muted tabular-nums">{list.length}</span>
                </h2>
                <ul>
                  {list.map((s) => (
                    <li key={s.id}>
                      <button
                        type="button"
                        className={`flex w-full flex-col gap-1 border-b border-soft px-5 py-3 text-left ${s.id === open.id ? 'bg-selected-row' : 'hover:bg-hover'}`}
                      >
                        <span className="flex items-center gap-2 text-meta text-muted">
                          <span data-hue={s.hue} className="size-2 rounded-full bg-hue-solid" />
                          {s.source}
                          <span className="ml-auto tabular-nums">{s.time}</span>
                        </span>
                        <span
                          className={`line-clamp-2 text-body font-medium ${s.unread ? 'text-strong' : 'text-muted'}`}
                        >
                          {s.title}
                        </span>
                        <span className="line-clamp-1 text-meta text-faint">{s.excerpt}</span>
                      </button>
                    </li>
                  ))}
                </ul>
              </section>
            ))}
          </div>
        </section>
        <article className="flex min-w-0 flex-1 flex-col">
          <div className="flex h-12 items-center justify-end gap-1 border-b border-soft px-3">
            <Button variant="ghost" size="sm">
              <Icon name="sparkles" /> Riassunto
            </Button>
            <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label="Salva">
              <Icon name="star" />
            </Button>
            <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label="Segna da leggere">
              <Icon name="circle" />
            </Button>
            <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label="Apri l’originale">
              <Icon name="external-link" />
            </Button>
          </div>
          <div className="overflow-y-auto">
            <div className="mx-auto max-w-[40rem] px-8 py-10">
              <p className="flex items-center gap-2 text-meta text-muted">
                <span data-hue={open.hue} className="size-2 rounded-full bg-hue-solid" />
                {open.source} · oggi alle {open.time} · {open.minutes} min
              </p>
              <h2 className="mt-3 font-serif text-[2rem] leading-[1.15] tracking-[-0.01em] text-strong">
                {open.title}
              </h2>
              <div className="mt-4 flex flex-wrap gap-1.5">
                {open.about.map((a) => (
                  <Chip key={a}>{a}</Chip>
                ))}
              </div>
              <div className="mt-8">
                <ArticleBody />
              </div>
            </div>
          </div>
        </article>
      </main>
    </div>
  )
}

/* The phone, as OpenTodo's: a large title with the date, the briefing, one card per group, and a floating tab bar
   with the main action beside it. */
function PhoneBar({ children }: { children: ReactNode }) {
  return <div className="flex h-12 items-center gap-1 px-2">{children}</div>
}

function TabBar() {
  const tabs: [IconName, string][] = [
    ['inbox', 'Da leggere'],
    ['hash', 'Se ne parla'],
    ['star', 'Salvati'],
    ['rss', 'Fonti'],
  ]
  return (
    <div className="fixed inset-x-3 bottom-4 flex items-center gap-3">
      <nav className="flex h-14 flex-1 items-center justify-around rounded-full border border-default bg-pop shadow-3">
        {tabs.map(([icon, label], i) => (
          <button
            key={label}
            type="button"
            aria-label={label}
            aria-current={i === 0 ? 'page' : undefined}
            className={`flex size-11 items-center justify-center rounded-full ${i === 0 ? 'bg-selected text-accent' : 'text-muted'}`}
          >
            <Icon name={icon} size="md" />
          </button>
        ))}
      </nav>
      <button
        type="button"
        aria-label="Chiedi"
        className="flex size-14 items-center justify-center rounded-full bg-accent text-on-accent shadow-3"
      >
        <Icon name="sparkles" size="md" />
      </button>
    </div>
  )
}

function PhoneList() {
  return (
    <div className="min-h-dvh bg-canvas pb-28 lg:hidden">
      <PhoneBar>
        <Button variant="ghost" className="ui-btn--icon" aria-label="Menu">
          <Icon name="menu" size="md" />
        </Button>
        <Button variant="ghost" className="ui-btn--icon" aria-label="Cerca">
          <Icon name="search" size="md" />
        </Button>
        <Button variant="ghost" className="ui-btn--icon ml-auto" aria-label="Altro">
          <Icon name="ellipsis" size="md" />
        </Button>
      </PhoneBar>
      <div className="px-4">
        <h1 className="text-[2rem] leading-tight font-bold tracking-[-0.02em] text-strong">Da leggere</h1>
        <p className="mt-1 text-prose text-muted">Domenica 20 dic · 30 articoli · 41 min</p>
        <Briefing />
        {groups.map(([day, list]) => (
          <section key={day} className="mt-6">
            <h2 className="mb-2 flex items-center gap-2 px-1 text-body font-medium text-default">
              {day}{' '}
              <span className="rounded-full bg-selected px-1.5 text-meta text-muted tabular-nums">{list.length}</span>
            </h2>
            <ul className="overflow-hidden rounded-[16px] border border-soft bg-surface">
              {list.map((s) => (
                <li key={s.id} className="border-b border-soft last:border-0">
                  <button type="button" className="flex w-full flex-col gap-1 px-4 py-3 text-left">
                    <span className="flex items-center gap-2 text-meta text-muted">
                      <span data-hue={s.hue} className="size-2 rounded-full bg-hue-solid" />
                      {s.source} · {s.time}
                      {s.unread && <span className="ml-auto size-2 rounded-full bg-accent" />}
                    </span>
                    <span
                      className={`text-[0.9375rem] leading-snug font-semibold ${s.unread ? 'text-strong' : 'text-muted'}`}
                    >
                      {s.title}
                    </span>
                  </button>
                </li>
              ))}
            </ul>
          </section>
        ))}
      </div>
      <TabBar />
    </div>
  )
}

/** An article on the phone: back, the actions, and the text. */
function PhoneArticle() {
  return (
    <div className="min-h-dvh bg-surface pb-10">
      <PhoneBar>
        <Button variant="ghost" className="text-accent">
          <Icon name="arrow-left" size="md" /> Da leggere
        </Button>
        <div className="ml-auto flex">
          <Button variant="ghost" className="ui-btn--icon" aria-label="Riassunto">
            <Icon name="sparkles" size="md" />
          </Button>
          <Button variant="ghost" className="ui-btn--icon" aria-label="Salva">
            <Icon name="star" size="md" />
          </Button>
          <Button variant="ghost" className="ui-btn--icon" aria-label="Apri l’originale">
            <Icon name="external-link" size="md" />
          </Button>
        </div>
      </PhoneBar>
      <div className="px-5 pt-3">
        <p className="flex items-center gap-2 text-meta text-muted">
          <span data-hue={open.hue} className="size-2 rounded-full bg-hue-solid" />
          {open.source} · oggi alle {open.time} · {open.minutes} min
        </p>
        <h1 className="mt-3 font-serif text-[1.75rem] leading-[1.15] text-strong">{open.title}</h1>
        <div className="mt-3 flex flex-wrap gap-1.5">
          {open.about.map((a) => (
            <Chip key={a}>{a}</Chip>
          ))}
        </div>
        <div className="mt-6">
          <ArticleBody />
        </div>
      </div>
    </div>
  )
}

/* B: Edizione. A front page that ends: what came in since the last edition, laid out by weight, the lead story large,
   what is talked about in a strip, and a last line that says you are done. The article opens as a page of its own. */
function Edition() {
  const [lead, ...rest] = stories
  return (
    <div className="min-h-dvh bg-surface">
      <header className="sticky top-0 border-b border-default bg-surface">
        <div className="mx-auto flex h-14 max-w-6xl items-center gap-4 px-4 lg:px-8">
          <span className="flex items-center gap-2 text-title text-strong">
            <img src="/icon.svg" alt="" width={20} height={20} /> Read
          </span>
          <nav className="hidden gap-1 lg:flex">
            {['Prima pagina', 'Notizie', 'Tech', 'Scienza', 'Salvati'].map((t, i) => (
              <button
                key={t}
                type="button"
                aria-current={i === 0 ? 'page' : undefined}
                className={`rounded-chip px-2.5 py-1 text-body ${i === 0 ? 'bg-selected text-strong' : 'text-muted hover:bg-hover'}`}
              >
                {t}
              </button>
            ))}
          </nav>
          <div className="ml-auto flex items-center gap-1">
            <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label="Cerca">
              <Icon name="search" />
            </Button>
            <Button size="sm">
              <Icon name="sparkles" /> Chiedi
            </Button>
          </div>
        </div>
      </header>
      <main className="mx-auto max-w-6xl px-4 pb-16 lg:px-8">
        <div className="flex flex-wrap items-baseline justify-between gap-2 border-b-2 border-strong py-5">
          <h1 className="font-serif text-[2rem] leading-none tracking-[-0.02em] text-strong lg:text-[2.75rem]">
            Edizione del mattino
          </h1>
          <p className="text-meta text-muted">Domenica 20 dicembre · 30 articoli · 41 minuti di lettura</p>
        </div>
        <div className="grid gap-8 py-8 lg:grid-cols-[2fr_1fr]">
          <article className="flex flex-col gap-3">
            <p className="text-meta font-medium text-accent">{lead.about[0]} · 9 articoli ne parlano</p>
            <h2 className="font-serif text-[1.75rem] leading-[1.15] tracking-[-0.015em] text-strong lg:text-[2.5rem]">
              {lead.title}
            </h2>
            <p className="font-serif text-[1.125rem] leading-[1.6] text-default">{lead.excerpt}</p>
            <p className="text-meta text-muted">
              {lead.source} · {lead.time} · {lead.minutes} min
            </p>
          </article>
          <div className="flex flex-col lg:border-l lg:border-default lg:pl-8">
            {rest.slice(0, 2).map((s) => (
              <article key={s.id} className="flex flex-col gap-1.5 border-b border-soft py-4 first:pt-0 last:border-0">
                <h3 className="font-serif text-[1.25rem] leading-[1.25] text-strong">{s.title}</h3>
                <p className="text-meta text-muted">
                  {s.source} · {s.minutes} min
                </p>
              </article>
            ))}
          </div>
        </div>
        <div className="flex flex-wrap items-center gap-x-4 gap-y-2 border-y border-default py-3 text-meta">
          <span className="font-medium text-strong">Se ne parla</span>
          {talked.map((t) => (
            <button key={t.name} type="button" className="text-muted hover:text-strong">
              {t.name} <span className="text-faint tabular-nums">{t.n}</span>
            </button>
          ))}
        </div>
        <div className="grid gap-x-8 lg:grid-cols-3">
          {rest.slice(2).map((s) => (
            <article key={s.id} className="flex flex-col gap-1.5 border-b border-soft py-5">
              <p className="text-hint text-faint uppercase">{s.source}</p>
              <h3 className={`font-serif text-[1.1875rem] leading-[1.3] ${s.unread ? 'text-strong' : 'text-muted'}`}>
                {s.title}
              </h3>
              <p className="line-clamp-2 text-meta text-muted">{s.excerpt}</p>
            </article>
          ))}
        </div>
        <p className="py-10 text-center font-serif text-[1.125rem] text-muted">
          Hai finito l’edizione. La prossima esce alle 18.
        </p>
      </main>
    </div>
  )
}

/* C: Quiete. Two columns, as in Notes: the list and its filters on the canvas, the article on a quiet page with large
   type. Sources and settings live behind one menu; what is talked about is a row of pills above the list. */
function Quiet() {
  return (
    <div className="flex h-dvh bg-canvas">
      <section className="flex w-full flex-col lg:w-[400px] lg:shrink-0 lg:border-r lg:border-default">
        <header className="flex flex-col gap-3 px-4 pt-4 pb-3">
          <div className="flex items-center gap-2">
            <Button variant="ghost" size="sm" className="ui-btn--icon -ml-2" aria-label="Fonti e impostazioni">
              <Icon name="menu" />
            </Button>
            <h1 className="text-h1 text-strong">Da leggere</h1>
            <span className="mt-1 text-meta text-muted tabular-nums">30</span>
            <Button variant="ghost" size="sm" className="ui-btn--icon ml-auto" aria-label="Chiedi">
              <Icon name="sparkles" />
            </Button>
          </div>
          <label className="flex h-9 items-center gap-2 rounded-control bg-sunken px-3 text-body text-faint">
            <Icon name="search" />
            <input
              className="min-w-0 flex-1 bg-transparent outline-none placeholder:text-faint"
              placeholder="Cerca o chiedi"
            />
          </label>
          <div className="-mx-4 flex gap-1.5 overflow-x-auto px-4">
            {['Tutto', 'Salvati', ...talked.map((t) => t.name)].map((t, i) => (
              <button
                key={t}
                type="button"
                aria-pressed={i === 0}
                className={`shrink-0 rounded-full px-3 py-1 text-meta ${i === 0 ? 'bg-accent text-on-accent' : 'bg-surface text-default hover:bg-hover'}`}
              >
                {t}
              </button>
            ))}
          </div>
        </header>
        <ul className="flex-1 overflow-y-auto px-2">
          {stories.map((s) => (
            <li key={s.id}>
              <button
                type="button"
                className={`relative flex w-full flex-col gap-1 rounded-card px-4 py-3 text-left ${s.id === open.id ? 'bg-surface shadow-2' : 'hover:bg-hover'}`}
              >
                {s.unread && <span className="absolute top-[1.15rem] left-1.5 size-1.5 rounded-full bg-accent" />}
                <span
                  className={`line-clamp-2 text-[0.9375rem] leading-[1.35] font-semibold ${s.unread ? 'text-strong' : 'text-muted'}`}
                >
                  {s.title}
                </span>
                <span className="line-clamp-2 text-meta text-muted">
                  <span className="text-default">{s.source}</span> · {s.time} — {s.excerpt}
                </span>
              </button>
            </li>
          ))}
        </ul>
      </section>
      <article className="hidden min-w-0 flex-1 flex-col bg-surface lg:flex">
        <div className="flex h-12 items-center justify-end gap-1 px-4">
          <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label="Riassunto">
            <Icon name="sparkles" />
          </Button>
          <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label="Salva">
            <Icon name="star" />
          </Button>
          <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label="Apri l’originale">
            <Icon name="external-link" />
          </Button>
        </div>
        <div className="overflow-y-auto">
          <div className="mx-auto max-w-[38rem] px-8 pt-6 pb-16">
            <p className="text-meta text-muted">
              {open.source} — oggi alle {open.time}
            </p>
            <h2 className="mt-4 font-serif text-[2.375rem] leading-[1.1] tracking-[-0.015em] text-strong">
              {open.title}
            </h2>
            <p className="mt-4 text-meta text-muted">
              Parla di {open.about.join(', ')} · {open.minutes} min
            </p>
            <div className="mt-10">
              <ArticleBody size="lg" />
            </div>
          </div>
        </div>
      </article>
    </div>
  )
}

export const A_Precisione: StoryObj = { name: 'A · Precisione', render: () => <Precision /> }
export const A_Telefono_articolo: StoryObj = {
  name: 'A · Precisione, articolo sul telefono',
  render: () => <PhoneArticle />,
}
export const B_Edizione: StoryObj = { name: 'B · Edizione', render: () => <Edition /> }
export const C_Quiete: StoryObj = { name: 'C · Quiete', render: () => <Quiet /> }
