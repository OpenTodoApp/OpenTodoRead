import type { Meta, StoryObj } from '@storybook/react-vite'
import type { ReactNode } from 'react'
import { it as words } from '../i18n/words'
import { SettingsList } from '../settings/SettingsView'
import { Button, Chip, hueOf, Icon, Switch, type Hue, type IconName } from '../ui'

// The rules page and its builder (2026-12-24): pixari found the page confusing (the empty list before the form) and
// asked for a visual builder with more options. First the page, the same for all; then three ways to build a rule.
const meta: Meta = { title: 'Proposals/rule-builder', parameters: { layout: 'fullscreen' } }
export default meta

function Frame({ children }: { children: ReactNode }) {
  return (
    <div className="min-h-dvh bg-canvas max-lg:bg-ground lg:grid lg:grid-cols-[16rem_minmax(0,1fr)]">
      <aside className="border-e border-soft py-5 ps-6 pe-4 max-lg:hidden">
        <SettingsList words={words} demo={false} version="0.6.0" current="rules" compact />
      </aside>
      <main className="min-w-0 px-4 pt-6 pb-16 lg:max-w-[76rem] lg:ps-8 lg:pe-8">{children}</main>
    </div>
  )
}

const card = 'rounded-card border border-soft bg-surface max-lg:rounded-phone-card max-lg:border-0'

function Word({ children, out }: { children: ReactNode; out?: boolean }) {
  return (
    <span
      className={`inline-flex items-center gap-1 rounded-chip px-2 py-0.5 text-meta font-medium ${out ? 'bg-sunken text-default' : 'bg-accent-soft text-on-accent-soft'}`}
    >
      {children}
      <Icon name="x" size="xs" />
    </span>
  )
}

function From({ name, hue }: { name: string; hue: Hue }) {
  return <Chip hue={hue}>{name}</Chip>
}

type Found = { source: string; hue: Hue; title: [string, string, string]; when: string }
const found: Found[] = [
  { source: 'Field Notes', hue: 'teal', title: ['Perché ', 'SQLite', ' basta per la maggior parte delle app'], when: '08:40' },
  { source: 'The Go Blog', hue: 'cyan', title: ['Go 1.26: ', 'database', '/sql impara a riprovare'], when: 'ieri' },
  { source: 'Field Notes', hue: 'teal', title: ['Un ', 'database', ' in un solo file, dieci anni dopo'], when: '17 dic' },
  { source: 'Field Notes', hue: 'teal', title: ['', 'SQLite', ' sul bordo: cosa abbiamo imparato'], when: '12 dic' },
]
const days = [0, 1, 0, 0, 2, 0, 1, 0, 0, 0, 1, 0, 3, 0, 0, 1, 0, 0, 0, 2, 0, 0, 1, 0, 0, 1, 0, 0, 1, 2]

function Bars() {
  return (
    <div aria-hidden="true" className="flex h-10 items-end gap-[3px]">
      {days.map((n, i) => (
        <span
          key={i}
          className={`flex-1 rounded-[2px] ${n ? 'bg-accent' : 'bg-hover'}`}
          style={{ height: n ? `${n * 33}%` : '3px' }}
        />
      ))}
    </div>
  )
}

function Hit({ f }: { f: Found }) {
  return (
    <li className="py-2.5">
      <p className="flex items-center gap-2 text-hint text-muted">
        <From name={f.source} hue={f.hue} />
        {f.when}
      </p>
      <p className="mt-1 text-body text-strong">
        {f.title[0]}
        <mark className="rounded-[3px] bg-highlight px-0.5 text-on-highlight">{f.title[1]}</mark>
        {f.title[2]}
      </p>
    </li>
  )
}

/** What the rule would have taken: the same in A and B. */
function Trial() {
  return (
    <section aria-label="Prova" className={`${card} p-4`}>
      <p className="flex items-baseline gap-2">
        <span className="text-display text-strong">16</span>
        <span className="text-meta text-muted">di 640 articoli negli ultimi 30 giorni</span>
      </p>
      <div className="mt-3">
        <Bars />
      </div>
      <ul className="mt-3 divide-y divide-soft">
        {found.map((f) => (
          <Hit key={f.title.join('')} f={f} />
        ))}
      </ul>
    </section>
  )
}

const ready: { icon: IconName; hue: Hue; title: string; line: string }[] = [
  { icon: 'check', hue: 'slate', title: 'Togli la pubblicità', line: '“sponsor” nel titolo, segna come letto' },
  { icon: 'tag', hue: 'blue', title: 'Raccogli un tema', line: 'le parole che dici tu, in una raccolta' },
  { icon: 'bookmark', hue: 'orange', title: 'Conserva chi ti piace', line: 'tutto quello che scrive un autore' },
  { icon: 'clock', hue: 'violet', title: 'I podcast lunghi, nel weekend', line: 'più di 40 minuti, messi in Più tardi' },
]

function Head({ title, back }: { title: string; back?: boolean }) {
  return (
    <div className="flex min-h-10 items-center gap-2">
      {back && (
        <Button variant="ghost" size="sm" className="ui-btn--icon -ml-2" aria-label="Regole">
          <Icon name="arrow-left" />
        </Button>
      )}
      <h1 className="min-w-0 flex-1 text-h1 text-strong max-lg:text-display">{title}</h1>
      {back ? (
        <Button variant="primary">Crea la regola</Button>
      ) : (
        <Button variant="primary">
          <Icon name="plus" /> Nuova regola
        </Button>
      )}
    </div>
  )
}

function Kept({
  icon,
  hue,
  what,
  children,
  hits,
  off,
}: {
  icon: IconName
  hue: Hue
  what: ReactNode
  children: ReactNode
  hits: string
  off?: boolean
}) {
  return (
    <li className={`${card} flex items-center gap-4 p-4`}>
      <span data-hue={hue} className="grid size-10 shrink-0 place-items-center rounded-control bg-hue-soft text-hue">
        <Icon name={icon} size="md" />
      </span>
      <div className={`min-w-0 flex-1 ${off ? 'opacity-60' : ''}`}>
        <p className="flex flex-wrap items-center gap-1.5 text-body font-medium text-strong">{what}</p>
        <p className="mt-1 text-meta text-muted">{children}</p>
      </div>
      <span className="text-meta text-muted tabular-nums max-sm:hidden">{hits}</span>
      <Switch checked={!off} onChange={() => {}} label="Attiva" hideLabel />
    </li>
  )
}

const strong = (t: string) => <b className="font-medium text-default">{t}</b>

export const PaginaLeRegole: StoryObj = {
  render: () => (
    <Frame>
      <Head title="Regole" />
      <ul className="mt-6 max-w-[52rem] space-y-2">
        <Kept icon="tag" hue="blue" what={<>In <Chip hue="blue">Database</Chip></>} hits="16 presi">
          Titolo con {strong('SQLite')} o {strong('database')}, da {strong('Field Notes')} o {strong('The Go Blog')}
        </Kept>
        <Kept icon="clock" hue="violet" what="Più tardi, nel weekend" hits="4 presi">
          Podcast di più di {strong('40 minuti')}
        </Kept>
        <Kept icon="check" hue="slate" what="Segna come letto" hits="212 presi" off>
          Titolo con {strong('sponsor')}, ma non {strong('open source')}
        </Kept>
        <li className="flex flex-wrap items-center gap-x-4 gap-y-2 rounded-card border border-dashed border-default p-4">
          <span className="grid size-10 shrink-0 place-items-center text-muted">
            <Icon name="sparkles" size="md" />
          </span>
          <p className="min-w-0 flex-1 text-body text-default">
            Hai saltato 9 articoli di Il Post con {strong('oroscopo')} nel titolo
          </p>
          <Button size="sm">Fanne una regola</Button>
          <Button size="sm" variant="ghost">
            Non ora
          </Button>
        </li>
      </ul>
    </Frame>
  ),
}

export const PaginaAncoraNessuna: StoryObj = {
  render: () => (
    <Frame>
      <Head title="Regole" />
      <h2 className="mt-8 text-body font-semibold text-strong">Parti da una di queste</h2>
      <ul className="mt-3 grid max-w-[52rem] gap-2 sm:grid-cols-2">
        {ready.map((r) => (
          <li key={r.title}>
            <button type="button" className={`${card} flex w-full cursor-pointer items-center gap-4 p-4 text-start hover:bg-hover`}>
              <span data-hue={r.hue} className="grid size-10 shrink-0 place-items-center rounded-control bg-hue-soft text-hue">
                <Icon name={r.icon} size="md" />
              </span>
              <span className="min-w-0 flex-1">
                <span className="block text-body font-medium text-strong">{r.title}</span>
                <span className="mt-0.5 block text-meta text-muted">{r.line}</span>
              </span>
              <Icon name="chevron-right" className="text-faint" />
            </button>
          </li>
        ))}
      </ul>
    </Frame>
  ),
}

function Joint({ children }: { children: ReactNode }) {
  return (
    <div className="flex items-center ps-7">
      <span aria-hidden="true" className="h-9 w-px bg-[var(--ot-border-strong)]" />
      <span className="-ms-3 rounded-full border border-soft bg-canvas px-2 text-hint text-muted max-lg:bg-ground">{children}</span>
    </div>
  )
}

function Block({ icon, name, how, children, tint }: { icon: IconName; name: string; how: string; children: ReactNode; tint?: Hue }) {
  return (
    <div className={`${card} flex items-start gap-3 p-3`}>
      <span data-hue={tint ?? 'blue'} className="grid size-8 shrink-0 place-items-center rounded-control bg-hue-soft text-hue">
        <Icon name={icon} />
      </span>
      <div className="min-w-0 flex-1">
        <p className="flex min-h-8 items-center gap-1.5 text-body">
          <b className="font-semibold text-strong">{name}</b>
          <button type="button" className="inline-flex min-h-7 cursor-pointer items-center gap-1 rounded-control px-1.5 text-muted hover:bg-hover">
            {how} <Icon name="chevron-right" size="xs" className="rotate-90" />
          </button>
        </p>
        <div className="mt-1 flex flex-wrap items-center gap-1.5">{children}</div>
      </div>
      <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label="Togli">
        <Icon name="x" />
      </Button>
    </div>
  )
}

const more: [IconName, string][] = [
  ['text-quote', 'Testo'],
  ['user-round', 'Autore'],
  ['folder', 'Cartella'],
  ['headphones', 'Tipo'],
  ['clock', 'Durata'],
]

function Path() {
  return (
    <div>
      <p className="flex items-center gap-2 ps-3 text-body font-medium text-strong">
        <Icon name="rss" className="text-muted" /> Quando arriva un articolo
      </p>
      <Joint>con</Joint>
      <Block icon="a-large-small" name="Titolo" how="contiene">
        <Word>SQLite</Word>
        <span className="text-meta text-muted">o</span>
        <Word>database</Word>
        <span className="px-1 text-meta text-faint">aggiungi…</span>
      </Block>
      <Joint>e</Joint>
      <Block icon="rss" name="Fonte" how="è">
        <From name="Field Notes" hue="teal" />
        <span className="text-meta text-muted">o</span>
        <From name="The Go Blog" hue="cyan" />
        <Icon name="plus" size="xs" className="text-muted" />
      </Block>
      <Joint>e</Joint>
      <div className="flex flex-wrap gap-1.5 rounded-card border border-dashed border-default p-3">
        {more.map(([icon, name]) => (
          <button key={name} type="button" className="inline-flex min-h-8 cursor-pointer items-center gap-1.5 rounded-control px-2.5 text-meta font-medium text-default hover:bg-hover">
            <Icon name={icon} className="text-muted" /> {name}
          </button>
        ))}
      </div>
      <Joint>allora</Joint>
      <div className="grid gap-2 sm:grid-cols-2">
        {(
          [
            ['tag', 'In una raccolta', 'Database', true],
            ['bookmark', 'Conserva', '', true],
            ['clock', 'Più tardi', '', false],
            ['check', 'Segna come letto', '', false],
          ] as [IconName, string, string, boolean][]
        ).map(([icon, name, value, on]) => (
          <button
            key={name}
            type="button"
            aria-pressed={on}
            className={`flex min-h-14 cursor-pointer items-center gap-3 rounded-card border px-3 py-2 text-start text-body ${on ? 'border-focus bg-accent-soft text-on-accent-soft' : 'border-soft bg-surface text-default hover:bg-hover'}`}
          >
            <Icon name={icon} size="md" />
            <span className="min-w-0 flex-1 font-medium">{name}</span>
            {value && <Chip hue={hueOf(value)}>{value}</Chip>}
            {on && <Icon name="check" />}
          </button>
        ))}
      </div>
    </div>
  )
}

export const AIlPercorso: StoryObj = {
  render: () => (
    <Frame>
      <Head title="Nuova regola" back />
      <div className="mt-6 grid gap-6 xl:grid-cols-[minmax(0,1fr)_24rem] lg:grid-cols-[minmax(0,1fr)_20rem]">
        <Path />
        <Trial />
      </div>
    </Frame>
  ),
}

function Slot({ children, on }: { children: ReactNode; on?: boolean }) {
  return (
    <button
      type="button"
      className={`cursor-pointer rounded-control border-b-2 px-1 text-strong ${on ? 'border-focus bg-accent-soft text-on-accent-soft' : 'border-default hover:bg-hover'}`}
    >
      {children}
    </button>
  )
}

export const BLaFrase: StoryObj = {
  render: () => (
    <Frame>
      <Head title="Nuova regola" back />
      <div className="mt-8 max-w-[52rem]">
        <div className={`${card} p-6 sm:p-8`}>
          <p className="font-serif text-[1.375rem] leading-[2.1] text-muted sm:text-[1.75rem]">
            Quando <Slot>il titolo</Slot> ha <Slot on>SQLite o database</Slot> e viene da{' '}
            <Slot>Field Notes o The Go Blog</Slot>, mettilo in <Slot>Database</Slot> e <Slot>conservalo</Slot>.
          </p>
          <div className="mt-2 w-full max-w-[24rem] rounded-card border border-default bg-surface p-3 shadow-2">
            <div className="flex flex-wrap items-center gap-1.5 rounded-control border border-input p-2">
              <Word>SQLite</Word>
              <Word>database</Word>
              <span className="px-1 text-meta text-muted">aggiungi…</span>
            </div>
            <p className="mt-3 text-meta text-default">Ma nessuna di queste</p>
            <div className="mt-1 min-h-10 rounded-control border border-input" />
          </div>
          <div className="mt-6 flex flex-wrap gap-2">
            <Button size="sm">
              <Icon name="plus" /> e solo se…
            </Button>
            <Button size="sm">
              <Icon name="plus" /> e poi…
            </Button>
          </div>
        </div>
        <div className="mt-6">
          <Trial />
        </div>
      </div>
    </Frame>
  ),
}

const stream: { source: string; hue: Hue; title: string[]; hit: boolean }[] = [
  { source: 'Field Notes', hue: 'teal', title: ['Perché', 'SQLite', 'basta', 'per', 'la', 'maggior', 'parte', 'delle', 'app'], hit: true },
  { source: 'Il Post', hue: 'orange', title: ['Un', 'accordo', 'sulle', 'regole', 'per', 'l’intelligenza', 'artificiale'], hit: false },
  { source: 'The Go Blog', hue: 'cyan', title: ['Go', '1.26:', 'database/sql', 'impara', 'a', 'riprovare'], hit: true },
  { source: 'Quanta Magazine', hue: 'violet', title: ['I', 'corvi', 'ricordano', 'i', 'volti', 'per', 'anni'], hit: false },
  { source: 'NASA', hue: 'blue', title: ['La', 'mappa', 'più', 'profonda', 'del', 'fondale', 'oceanico'], hit: false },
  { source: 'Field Notes', hue: 'teal', title: ['Un', 'database', 'in', 'un', 'solo', 'file,', 'dieci', 'anni', 'dopo'], hit: true },
]

export const CDagliArticoli: StoryObj = {
  render: () => (
    <Frame>
      <Head title="Nuova regola" back />
      <p className="mt-2 text-body text-muted">Tocca le parole, le fonti o gli autori che vuoi riconoscere.</p>
      <div className="mt-6 grid gap-6 lg:grid-cols-[minmax(0,1fr)_20rem]">
        <ul className={`${card} divide-y divide-soft px-4 max-lg:order-2`}>
          {stream.map((a) => (
            <li key={a.title.join(' ')} className={`py-3 ${a.hit ? '' : 'opacity-60'}`}>
              <From name={a.source} hue={a.hue} />
              <p className="mt-1 flex flex-wrap gap-x-0.5 text-title font-medium text-strong">
                {a.title.map((w, i) => (
                  <button
                    key={i}
                    type="button"
                    className={`cursor-pointer rounded-chip px-0.5 ${/sqlite|database/i.test(w) ? 'bg-highlight text-on-highlight' : 'hover:bg-accent-soft'}`}
                  >
                    {w}
                  </button>
                ))}
              </p>
            </li>
          ))}
        </ul>
        <div className="space-y-4">
          <section aria-label="Regola" className={`${card} space-y-4 p-4`}>
            <div>
              <p className="mb-2 text-meta text-muted">Parole nel titolo</p>
              <div className="flex flex-wrap gap-1.5">
                <Word>SQLite</Word>
                <Word>database</Word>
              </div>
            </div>
            <div>
              <p className="mb-2 text-meta text-muted">Da</p>
              <span className="text-body text-default">Qualsiasi fonte</span>
            </div>
            <div>
              <p className="mb-2 text-meta text-muted">Allora</p>
              <div className="flex flex-wrap gap-1.5">
                <Chip hue={hueOf('Database')}>Database</Chip>
                <Chip>Conserva</Chip>
              </div>
            </div>
          </section>
          <section aria-label="Quanti" className={`${card} p-4`}>
            <p className="flex items-baseline gap-2">
              <span className="text-display text-strong">16</span>
              <span className="text-meta text-muted">di 640 articoli in 30 giorni</span>
            </p>
            <div className="mt-3">
              <Bars />
            </div>
          </section>
        </div>
      </div>
    </Frame>
  ),
}
