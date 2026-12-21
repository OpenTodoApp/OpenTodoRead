import type { Meta, StoryObj } from '@storybook/react-vite'
import { useState, type ReactNode } from 'react'
import { Button, Icon, Select, SegmentedControl, SettingRow, SettingsSection, Switch, type IconName } from '../ui'

// Proposals for connecting Read to OpenTodo: what you decide to read lands among your tasks, and done there is read
// here. The maintainer asked that the person chooses what happens: which articles go (Più tardi, your five, only with a
// button, what you keep), in which shape (a task per article or a digest with a checklist), where the link points (the
// article in Read or the original), where it lands (project, labels, due) and what comes back. Each proposal is the
// page Settings › OpenTodo, with a preview of the tasks as OpenTodo will show them. "Collega" is the first visit, shared
// by all; "Nell'articolo" is what the reader shows once an article is in OpenTodo. Shots: `make proposal-shots
// NAME=opentodo`.
const meta: Meta = { title: 'Proposals/opentodo', parameters: { layout: 'fullscreen' } }
export default meta

type Task = { title: string; source: string; due?: string; done?: boolean }

const tasks: Task[] = [
  { title: 'Una nuova dimostrazione del teorema dei quattro colori', source: 'Quanta Magazine', due: 'Stasera' },
  {
    title: 'Cosa cambia con la nuova legge europea sull’intelligenza artificiale',
    source: 'Valigia Blu',
    due: 'Sabato',
  },
  { title: 'SQLite 3.52 porta le colonne generate negli indici', source: 'SQLite News', done: true },
]

type What = 'later' | 'five' | 'button' | 'kept'
type Shape = 'each' | 'day' | 'week'
type Link = 'read' | 'original'

const whatWords: Record<What, string> = {
  later: 'metto un articolo in Più tardi',
  five: 'Read sceglie i miei 5 di oggi',
  button: 'premo «In OpenTodo» su un articolo',
  kept: 'conservo un articolo',
}
const shapeWords: Record<Shape, string> = {
  each: 'un task per articolo',
  day: 'un digest al giorno',
  week: 'un digest alla settimana',
}

function Page({ children, wide }: { children: ReactNode; wide?: boolean }) {
  return (
    <div className="min-h-dvh bg-canvas">
      <div
        className={`mx-auto flex flex-col gap-6 px-4 pt-4 pb-16 lg:px-8 lg:pt-10 ${wide ? 'max-w-[72rem]' : 'max-w-[44rem]'}`}
      >
        <header className="flex flex-col gap-2">
          <p className="flex items-center gap-2 text-meta text-muted">
            <Button variant="ghost" size="sm" className="ui-btn--icon -ml-2" aria-label="Impostazioni">
              <Icon name="arrow-left" size="sm" />
            </Button>
            Impostazioni
          </p>
          <h1 className="text-h2 text-strong">OpenTodo</h1>
          <p className="max-w-[40rem] text-body text-muted">
            Quello che decidi di leggere finisce tra le tue cose da fare. Quando lo fai lì, Read lo sa, e viceversa.
          </p>
        </header>
        {children}
      </div>
    </div>
  )
}

/** The connection, as one line: where, as whom, when it last looked, and its two actions. */
function Connected() {
  return (
    <div className="flex flex-wrap items-center gap-3 rounded-card border border-soft bg-surface px-4 py-3">
      <span className="grid size-8 place-items-center rounded-full bg-success-soft text-on-success-soft">
        <Icon name="check" size="sm" />
      </span>
      <span className="flex min-w-0 flex-1 flex-col">
        <span className="text-body text-strong">Collegato a todo.example.com</span>
        <span className="text-meta text-muted">Come Anna · ho controllato 2 minuti fa · 12 articoli in OpenTodo</span>
      </span>
      <span className="flex w-full justify-end gap-1 sm:w-auto">
        <Button variant="ghost" size="sm">
          Prova
        </Button>
        <Button variant="ghost" size="sm">
          Scollega
        </Button>
      </span>
    </div>
  )
}

/** A task as OpenTodo shows it: the round check, the title, and a line with the project, the link and the due. */
function OtdTask({ t, link }: { t: Task; link: Link }) {
  return (
    <li className="flex gap-3 py-2.5">
      <span
        aria-hidden="true"
        className={`mt-0.5 grid size-[1.125rem] shrink-0 place-items-center rounded-full border ${t.done ? 'border-accent bg-accent text-on-accent' : 'border-strong'}`}
      >
        {t.done && <Icon name="check" size="xs" />}
      </span>
      <span className="flex min-w-0 flex-col gap-0.5">
        <span className={`text-body ${t.done ? 'text-faint line-through' : 'text-strong'}`}>{t.title}</span>
        <span className="flex flex-wrap items-center gap-x-2 text-meta text-muted">
          <span className="inline-flex items-center gap-1">
            <Icon name="external-link" size="xs" />
            {link === 'read' ? 'read.example.com' : t.source}
          </span>
          <span className="inline-flex items-center gap-1">
            <Icon name="hash" size="xs" />
            Da leggere
          </span>
          {t.due && !t.done && <span className="text-accent">{t.due}</span>}
        </span>
      </span>
    </li>
  )
}

/** A digest: one task for the day or the week, its note a checklist of links; ticking an item marks it read. */
function OtdDigest({ shape, link }: { shape: Shape; link: Link }) {
  return (
    <li className="flex gap-3 py-2.5">
      <span aria-hidden="true" className="mt-0.5 size-[1.125rem] shrink-0 rounded-full border border-strong" />
      <span className="flex min-w-0 flex-1 flex-col gap-2">
        <span className="text-body text-strong">
          {shape === 'week' ? 'Da leggere questa settimana · 3 articoli' : 'Da leggere oggi · 3 articoli'}
        </span>
        <ul className="flex flex-col gap-1.5 rounded-control bg-sunken px-3 py-2">
          {tasks.map((t) => (
            <li key={t.title} className="flex items-start gap-2 text-meta">
              <span
                aria-hidden="true"
                className={`mt-0.5 grid size-3.5 shrink-0 place-items-center rounded-[3px] border ${t.done ? 'border-accent bg-accent text-on-accent' : 'border-strong'}`}
              >
                {t.done && <Icon name="check" size="xs" />}
              </span>
              <span className={t.done ? 'text-faint line-through' : 'text-accent underline'}>{t.title}</span>
            </li>
          ))}
        </ul>
        <span className="text-meta text-muted">
          #Da leggere · {shape === 'week' ? 'ogni lunedì' : 'ogni mattina alle 8'} · link{' '}
          {link === 'read' ? 'a Read' : 'agli originali'}
        </span>
      </span>
    </li>
  )
}

function Preview({ shape, link }: { shape: Shape; link: Link }) {
  return (
    <section aria-labelledby="preview" className="flex flex-col gap-3">
      <h2 id="preview" className="flex items-center gap-2 text-meta font-medium tracking-wide text-muted uppercase">
        <Icon name="eye" size="xs" />
        Così in OpenTodo
      </h2>
      <div className="rounded-card border border-default bg-surface px-4 py-1 shadow-1">
        <ul className="divide-y divide-soft">
          {shape === 'each' ? (
            tasks.map((t) => <OtdTask key={t.title} t={t} link={link} />)
          ) : (
            <OtdDigest shape={shape} link={link} />
          )}
        </ul>
      </div>
    </section>
  )
}

/** What went and what came back lately, so the link between the two is never a mystery. */
function Passages() {
  const rows: [IconName, string, string][] = [
    ['upload', 'Mandato «Una nuova dimostrazione del teorema dei quattro colori»', '10 min fa'],
    ['check', 'Fatto in OpenTodo: «SQLite 3.52…» ora è letto qui', '1 ora fa'],
    ['download', 'Letto qui: chiuso il task «Leggere meno, ricordare di più»', 'ieri'],
  ]
  return (
    <section aria-labelledby="passages" className="flex flex-col gap-3">
      <h2 id="passages" className="text-meta font-medium tracking-wide text-muted uppercase">
        Ultimi passaggi
      </h2>
      <ul className="flex flex-col gap-2">
        {rows.map(([icon, text, when]) => (
          <li key={text} className="flex items-start gap-2 text-meta text-default">
            <Icon name={icon} size="xs" />
            <span className="min-w-0 flex-1">{text}</span>
            <span className="shrink-0 text-faint">{when}</span>
          </li>
        ))}
      </ul>
    </section>
  )
}

/** An inline choice inside the sentence: a native select drawn as an underlined word. */
function Blank<T extends string>({
  label,
  value,
  onChange,
  options,
}: {
  label: string
  value: T
  onChange: (v: T) => void
  options: Record<T, string>
}) {
  return (
    <select
      aria-label={label}
      value={value}
      onChange={(e) => onChange(e.target.value as T)}
      className="mx-0.5 cursor-pointer appearance-none [field-sizing:content] rounded-chip border-b-2 border-accent bg-accent-soft px-1.5 font-semibold text-accent"
    >
      {Object.entries(options).map(([k, v]) => (
        <option key={k} value={k}>
          {v as string}
        </option>
      ))}
    </select>
  )
}

/* A: Una frase (recommended). The whole connection reads as two sentences you complete, in large type: "Quando metto
   un articolo in Più tardi, crea un task per articolo in Da leggere, con il link all'articolo in Read. Quando lo spunto
   in OpenTodo è letto qui; quando lo leggo qui il task si chiude." Each underlined word is a choice. Beside it (under
   it on a phone) the tasks as OpenTodo will show them change as you choose, and below the last passages in both
   directions. Bold and explained at once: the sentence is the explanation. */
function Sentence() {
  const [what, setWhat] = useState<What>('later')
  const [shape, setShape] = useState<Shape>('each')
  const [link, setLink] = useState<Link>('read')
  const [back, setBack] = useState<'read' | 'nothing'>('read')
  const [forth, setForth] = useState<'close' | 'nothing'>('close')
  return (
    <Page wide>
      <Connected />
      <div className="grid gap-8 lg:grid-cols-[minmax(0,1fr)_24rem]">
        <div className="flex flex-col gap-6">
          <p className="font-serif text-[1.5rem] leading-[1.6] text-strong lg:text-[1.75rem]">
            Quando <Blank label="Cosa parte" value={what} onChange={setWhat} options={whatWords} />, crea{' '}
            <Blank label="In che forma" value={shape} onChange={setShape} options={shapeWords} /> nel progetto{' '}
            <Blank label="Progetto" value="read" onChange={() => {}} options={{ read: 'Da leggere' }} />, con il link{' '}
            <Blank
              label="Il link"
              value={link}
              onChange={setLink}
              options={{ read: 'all’articolo in Read', original: 'all’originale' }}
            />
            .
          </p>
          <p className="font-serif text-[1.5rem] leading-[1.6] text-strong lg:text-[1.75rem]">
            Quando lo spunto in OpenTodo,{' '}
            <Blank
              label="Dopo OpenTodo"
              value={back}
              onChange={setBack}
              options={{ read: 'qui è letto', nothing: 'qui non cambia nulla' }}
            />
            . Quando lo leggo qui,{' '}
            <Blank
              label="Dopo Read"
              value={forth}
              onChange={setForth}
              options={{ close: 'il task si chiude', nothing: 'il task resta' }}
            />
            .
          </p>
          <p className="flex items-start gap-2 text-meta text-muted">
            <Icon name="clock" size="xs" />
            La scadenza viene dal «quando» di Più tardi: stasera, sabato, quando hai tempo (senza data). Nel digest ogni
            voce spuntata conta come letta.
          </p>
          <Passages />
        </div>
        <Preview shape={shape} link={link} />
      </div>
    </Page>
  )
}

/* B: Ricette. Three cards to start from, each with a small picture of what OpenTodo will show: "Un task per articolo"
   (everything you put in Più tardi), "Un digest al giorno" (one task at 8 with the day's list; ticking an item marks it
   read), "Solo quando lo chiedo" (the button on the article). One is chosen; below it the details as rows: project,
   link, due, and the two directions. The recipe explains the whole; the rows change one thing. */
function Recipes() {
  const [pick, setPick] = useState(0)
  const [link, setLink] = useState<Link>('read')
  const cards: [string, string, IconName][] = [
    [
      'Un task per articolo',
      'Ogni articolo che metti in Più tardi diventa un task, con la scadenza del tuo «quando».',
      'list-checks',
    ],
    [
      'Un digest al giorno',
      'Un solo task ogni mattina con la lista di cosa leggere. Spunti una voce: è letta.',
      'newspaper',
    ],
    ['Solo quando lo chiedo', 'Nulla parte da solo: sull’articolo premi «In OpenTodo».', 'bookmark'],
  ]
  return (
    <Page>
      <Connected />
      <div role="radiogroup" aria-label="Cosa succede" className="grid gap-3 sm:grid-cols-3">
        {cards.map(([title, line, icon], i) => (
          <button
            key={title}
            type="button"
            role="radio"
            aria-checked={pick === i}
            onClick={() => setPick(i)}
            className={`flex flex-col gap-2 rounded-card border p-4 text-left ${pick === i ? 'border-accent bg-accent-soft' : 'border-default bg-surface'}`}
          >
            <span className="flex items-center justify-between">
              <span className="grid size-8 place-items-center rounded-full bg-surface text-accent shadow-1">
                <Icon name={icon} size="sm" />
              </span>
              {pick === i && <Icon name="check" size="sm" className="text-accent" />}
            </span>
            <span className="text-body font-semibold text-strong">{title}</span>
            <span className="text-meta text-muted">{line}</span>
          </button>
        ))}
      </div>
      <Preview shape={pick === 1 ? 'day' : 'each'} link={link} />
      <SettingsSection title="I dettagli" description="Cambiano una cosa sola; la ricetta resta.">
        <SettingRow
          label="Progetto"
          htmlFor="b-project"
          control={
            <Select id="b-project" defaultValue="read">
              <option value="read">Da leggere</option>
              <option value="inbox">Inbox</option>
            </Select>
          }
        />
        <SettingRow
          label="Il link porta"
          control={
            <SegmentedControl
              label="Il link porta"
              value={link}
              onChange={setLink}
              options={[
                { id: 'read', label: 'A Read' },
                { id: 'original', label: 'All’originale' },
              ]}
            />
          }
        />
        <SettingRow
          label="Fatto in OpenTodo è letto qui"
          inline
          control={<Switch checked onChange={() => {}} label="Fatto in OpenTodo è letto qui" hideLabel />}
        />
        <SettingRow
          label="Letto qui chiude il task"
          inline
          control={<Switch checked onChange={() => {}} label="Letto qui chiude il task" hideLabel />}
        />
      </SettingsSection>
    </Page>
  )
}

/* C: Come le altre impostazioni. Sections and rows exactly like the rest of Settings: what goes (a checkbox per
   moment, more than one allowed), the shape as a segmented control, the link, where it lands, what comes back, each
   with its one line. The preview sits at the end. The calmest, the least new. */
function Rows() {
  const [shape, setShape] = useState<Shape>('each')
  const [link, setLink] = useState<Link>('read')
  const moments: [What, string, boolean][] = [
    ['later', 'Più tardi', true],
    ['five', 'I tuoi 5 di oggi', false],
    ['kept', 'Quello che conservi', false],
    ['button', 'Con il bottone sull’articolo', true],
  ]
  return (
    <Page>
      <Connected />
      <SettingsSection title="Cosa parte" description="Uno o più momenti in cui un articolo va in OpenTodo.">
        {moments.map(([id, label, on]) => (
          <label key={id} className="flex items-center gap-3 py-3 text-body text-strong">
            <input type="checkbox" defaultChecked={on} className="size-4 accent-accent" />
            {label}
          </label>
        ))}
      </SettingsSection>
      <SettingsSection title="In che forma" description="Un task per articolo, o un digest con una lista di link.">
        <SettingRow
          label="Forma"
          control={
            <SegmentedControl
              label="Forma"
              value={shape}
              onChange={setShape}
              options={[
                { id: 'each', label: 'Per articolo' },
                { id: 'day', label: 'Al giorno' },
                { id: 'week', label: 'Alla settimana' },
              ]}
            />
          }
        />
        <SettingRow
          label="Il link porta"
          control={
            <SegmentedControl
              label="Il link porta"
              value={link}
              onChange={setLink}
              options={[
                { id: 'read', label: 'A Read' },
                { id: 'original', label: 'All’originale' },
              ]}
            />
          }
        />
        <SettingRow
          label="Progetto"
          htmlFor="c-project"
          control={
            <Select id="c-project" defaultValue="read">
              <option value="read">Da leggere</option>
              <option value="inbox">Inbox</option>
            </Select>
          }
        />
      </SettingsSection>
      <SettingsSection title="Ritorno" description="Quello che fai da una parte vale anche dall’altra.">
        <SettingRow
          label="Fatto in OpenTodo è letto qui"
          inline
          control={<Switch checked onChange={() => {}} label="Fatto in OpenTodo è letto qui" hideLabel />}
        />
        <SettingRow
          label="Letto qui chiude il task"
          inline
          control={<Switch checked onChange={() => {}} label="Letto qui chiude il task" hideLabel />}
        />
      </SettingsSection>
      <Preview shape={shape} link={link} />
    </Page>
  )
}

/* Collega: the first visit, the same for every proposal. What will happen in three steps, then the address and a token
   made in OpenTodo (Impostazioni › Integrazioni › Token API), tried before it is saved. */
function Connect() {
  const steps: [IconName, string][] = [
    ['bookmark', 'Scegli cosa parte: Più tardi, i tuoi 5, un bottone, quello che conservi.'],
    ['list-checks', 'Arriva in OpenTodo come task o come digest, con il link all’articolo.'],
    ['rotate-ccw', 'Lo spunti lì: qui è letto. Lo leggi qui: lì si chiude.'],
  ]
  return (
    <Page>
      <ol className="grid gap-3 sm:grid-cols-3">
        {steps.map(([icon, text], i) => (
          <li key={text} className="flex flex-col gap-2 rounded-card border border-soft bg-surface p-4">
            <span className="flex items-center gap-2 text-meta text-muted">
              <span className="grid size-7 place-items-center rounded-full bg-accent-soft text-accent">
                <Icon name={icon} size="xs" />
              </span>
              {i + 1}
            </span>
            <span className="text-body text-default">{text}</span>
          </li>
        ))}
      </ol>
      <SettingsSection
        title="Collega il tuo OpenTodo"
        description="L’indirizzo del tuo OpenTodo e un token che crei lì in Impostazioni › Integrazioni › Token API."
      >
        <SettingRow
          label="Indirizzo"
          htmlFor="otd-url"
          control={<input id="otd-url" className="ui-input" defaultValue="https://todo.example.com" />}
        />
        <SettingRow
          label="Token"
          htmlFor="otd-token"
          control={<input id="otd-token" className="ui-input" type="password" placeholder="ot_…" />}
        />
        <div className="flex justify-end py-3">
          <Button variant="primary" size="sm">
            Prova e collega
          </Button>
        </div>
      </SettingsSection>
    </Page>
  )
}

/* Nell'articolo: once an article is in OpenTodo, its header says so (the project and whether it is done there) with a
   link to the task; the icon bar gains «In OpenTodo», which sends it by hand or shows where it went. */
function InArticle() {
  return (
    <div className="min-h-dvh bg-canvas">
      <article className="mx-auto flex max-w-[40rem] flex-col gap-4 px-4 pt-6 lg:pt-12">
        <div className="flex items-center gap-1 text-muted">
          {(['bookmark', 'clock', 'library', 'list-checks'] as IconName[]).map((i) => (
            <span
              key={i}
              className={`grid size-9 place-items-center rounded-control ${i === 'list-checks' ? 'bg-accent-soft text-accent' : ''}`}
            >
              <Icon name={i} size="sm" />
            </span>
          ))}
        </div>
        <p className="text-meta text-muted">Quanta Magazine · 11 min</p>
        <h1 className="font-serif text-[2rem] leading-[1.15] text-strong">
          Una nuova dimostrazione del teorema dei quattro colori
        </h1>
        <a
          href="#"
          className="flex items-center gap-2 self-start rounded-full bg-accent-soft px-3 py-1 text-meta text-accent"
        >
          <Icon name="list-checks" size="xs" />
          In OpenTodo · Da leggere · stasera
          <Icon name="external-link" size="xs" />
        </a>
        <p className="font-serif text-[1.1875rem] leading-[1.7] text-default">
          Più corta di quella del 1976, e controllata da un computer in poche ore. I matematici l’aspettavano da
          decenni: la prima dimostrazione richiedeva di controllare a mano quasi duemila configurazioni.
        </p>
      </article>
    </div>
  )
}

export const A_Una_frase: StoryObj = { name: 'A · Una frase', render: () => <Sentence /> }
export const B_Ricette: StoryObj = { name: 'B · Ricette', render: () => <Recipes /> }
export const C_Come_le_altre: StoryObj = { name: 'C · Come le altre impostazioni', render: () => <Rows /> }
export const Collega: StoryObj = { name: 'Collega', render: () => <Connect /> }
export const Nell_articolo: StoryObj = { name: 'Nell’articolo', render: () => <InArticle /> }
