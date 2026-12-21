import type { Meta, StoryObj } from '@storybook/react-vite'
import type { ReactNode } from 'react'
import { Button, Chip, Icon, SegmentedControl, SidebarGroup, SidebarItem, type Hue } from '../ui'

// Proposals for conceptual threads («fili») in the memory. A category says where a kept article is; the dossier
// gathers what is known of a subject when asked, and is gone. A thread stays and grows: it says why one article leads
// to the next, in the person's words, across categories, and an article may be in several. Links, order and answers
// are the person's; the built-in search model suggests what could continue a thread, so no AI key is needed. One story
// per idea of what a thread is, plus the gesture in the article, the same for all. Shots: `make proposal-shots
// NAME=threads`.
const meta: Meta = { title: 'Proposals/threads', parameters: { layout: 'fullscreen' } }
export default meta

type Bond = 'conferma' | 'approfondisce' | 'contraddice'
const bondHue: Record<Bond, Hue> = {
  conferma: 'green',
  approfondisce: 'blue',
  contraddice: 'orange',
}

type Step = {
  title: string
  source: string
  hue: Hue
  place: string
  when: string
  quote: string
  bond?: Bond
  why?: string
  /** What the person came to think at this step. */
  answer?: string
}

const question = 'Le cose semplici durano di più?'
const steps: Step[] = [
  {
    title: 'Perché SQLite basta per la maggior parte delle app',
    source: 'Field Notes',
    hue: 'teal',
    place: 'Tecnologia',
    when: 'mar 2025',
    quote: 'La complessità che togli è quella che non devi più sorvegliare.',
    answer: 'Sì: meno parti, meno guasti.',
  },
  {
    title: 'I ponti romani che portano ancora i camion',
    source: 'Pietre',
    hue: 'violet',
    place: 'Storia',
    when: 'nov 2025',
    quote: 'Nessuno li progettò per durare duemila anni. Non avevano pezzi che si potessero rompere.',
    bond: 'conferma',
    why: 'Stessa idea, senza computer: dura chi non ha giunti.',
  },
  {
    title: 'Quando il monolite non basta più',
    source: 'Changelog',
    hue: 'orange',
    place: 'Tecnologia',
    when: 'giu 2026',
    quote: 'Per quattro anni la semplicità ci ha fatto correre. Il quinto è stata il muro.',
    bond: 'contraddice',
    why: 'Semplice da avviare non vuol dire semplice da far crescere.',
    answer: 'Sì, ma solo finché la cosa non cresce.',
  },
  {
    title: 'Le foreste miste resistono meglio al caldo',
    source: 'Radici',
    hue: 'green',
    place: 'Scienza',
    when: 'ott 2026',
    quote: 'Dove una specie cede, un’altra tiene. Quello che sembrava disordine era la riserva.',
    bond: 'contraddice',
    why: 'Qui dura proprio ciò che ha più parti, perché si ripara da solo.',
    answer: 'Dura ciò che è facile da riparare, non ciò che ha meno parti.',
  },
]

const next = [
  {
    title: 'Il motore del 1962 che i meccanici non vogliono cambiare',
    source: 'Officina',
    hue: 'blue' as Hue,
  },
  { title: 'Perché le città medievali si riparano meglio', source: 'Pietre', hue: 'violet' as Hue },
]

const threads: { name: string; hue: Hue; n: number }[] = [
  { name: question, hue: 'teal', n: 4 },
  { name: 'Chi decide cosa leggo?', hue: 'violet', n: 5 },
  { name: 'Si può lavorare meno e meglio?', hue: 'orange', n: 4 },
]

function Dot({ hue }: { hue: Hue }) {
  return <span aria-hidden="true" data-hue={hue} className="size-2 shrink-0 rounded-full bg-hue-solid" />
}

function Quote({ children, className = '' }: { children: ReactNode; className?: string }) {
  return (
    <blockquote
      className={`border-l-2 border-accent pl-3 font-serif text-[1.0625rem] leading-[1.6] text-default ${className}`}
    >
      {children}
    </blockquote>
  )
}

function Meta({ step, dot = true }: { step: Step; dot?: boolean }) {
  return (
    <p className="flex flex-wrap items-center gap-x-2 text-meta text-muted">
      {dot && <Dot hue={step.hue} />}
      <span className="text-default">{step.source}</span>
      <span>{step.when}</span>
      <span className="flex items-center gap-1">
        <Icon name="folder" size="xs" />
        {step.place}
      </span>
    </p>
  )
}

/** The memory's frame: threads above the categories that are there today. On a phone, only the bar. */
function Frame({ active = 0, children }: { active?: number; children: ReactNode }) {
  return (
    <div className="flex min-h-dvh bg-surface">
      <div className="hidden w-64 shrink-0 border-r border-default bg-canvas px-3 pt-4 lg:block">
        <p className="px-2 text-h1 text-strong">Memoria</p>
        <SidebarGroup title="Fili">
          {threads.map((t, i) => (
            <SidebarItem key={t.name} label={t.name} leading={<Dot hue={t.hue} />} count={t.n} active={i === active} />
          ))}
        </SidebarGroup>
        <SidebarGroup title="Categorie">
          <SidebarItem label="Tecnologia" icon="folder" count={18} />
          <SidebarItem label="Storia" icon="folder" count={6} />
          <SidebarItem label="Scienza" icon="folder" count={9} />
        </SidebarGroup>
      </div>
      <main className="min-w-0 flex-1">
        <div className="flex h-12 items-center gap-1 px-2 text-body text-muted lg:hidden">
          <Button variant="ghost" className="ui-btn--icon min-h-11 min-w-11" aria-label="Indietro">
            <Icon name="arrow-left" />
          </Button>
          Memoria
        </div>
        {children}
      </main>
    </div>
  )
}

/* A: La domanda (recommended). A thread is a question the person carries. On top what they think now; below, how they
   got there: each article with its highlight, how it bears on the question and why, and, where it happened, the
   moment they changed their mind. It ends with what could continue it. */
function Question() {
  const current = steps[steps.length - 1]
  return (
    <Frame>
      <div className="mx-auto max-w-[44rem] px-5 pt-4 pb-20 lg:px-8 lg:pt-12">
        <h1 className="font-serif text-[2rem] leading-[1.12] tracking-[-0.015em] text-strong lg:text-[2.75rem]">
          {question}
        </h1>
        <div className="mt-6 rounded-card bg-accent-soft p-5">
          <p className="flex items-center justify-between text-meta text-on-accent-soft">
            Oggi penso
            <Button variant="ghost" size="sm" className="ui-btn--icon -my-2" aria-label="Riscrivi quello che pensi">
              <Icon name="pencil" size="sm" />
            </Button>
          </p>
          <p className="mt-1 font-serif text-[1.375rem] leading-[1.35] text-strong">{current.answer}</p>
        </div>
        <ol className="mt-10">
          {steps.map((s, i) => (
            <li key={s.title}>
              <div className="relative border-l-2 border-default pb-8 pl-6">
                <span
                  aria-hidden="true"
                  data-hue={s.bond ? bondHue[s.bond] : 'slate'}
                  className="absolute top-1 -left-[7px] size-3 rounded-full bg-hue-solid ring-4 ring-[var(--ot-surface)]"
                />
                <Meta step={s} dot={false} />
                <h2 className="mt-1.5 text-title text-strong">{s.title}</h2>
                <Quote className="mt-3">{s.quote}</Quote>
                {s.bond && (
                  <p className="mt-3 flex items-start gap-2 text-body text-default">
                    <Chip hue={bondHue[s.bond]}>{s.bond}</Chip>
                    <span>{s.why}</span>
                  </p>
                )}
              </div>
              {s.answer && i < steps.length - 1 && (
                <div className="relative border-l-2 border-default pb-8 pl-6">
                  <span className="absolute top-0 -left-[13px] flex size-6 items-center justify-center rounded-full bg-accent-soft text-on-accent-soft">
                    <Icon name="pencil" size="xs" />
                  </span>
                  <p className="text-meta text-muted">{i === 0 ? 'Pensavo' : 'Ho cambiato idea'}</p>
                  <p className="font-serif text-[1.1875rem] leading-[1.4] text-strong">{s.answer}</p>
                </div>
              )}
            </li>
          ))}
        </ol>
        <h2 className="mt-6 text-title text-strong">Potrebbe continuare con</h2>
        <ul className="mt-2 divide-y divide-soft">
          {next.map((n) => (
            <li key={n.title} className="flex items-center gap-3 py-2.5">
              <Dot hue={n.hue} />
              <span className="min-w-0 flex-1 text-body text-strong">
                {n.title} <span className="text-meta text-muted">{n.source}</span>
              </span>
              <Button size="sm" className="max-lg:min-h-11">
                Aggiungi
              </Button>
            </li>
          ))}
        </ul>
      </div>
    </Frame>
  )
}

/* B: Il sentiero. No container and nothing to name: an article is tied to another by a sentence. The page is one
   article, with what led here and where it leads; following a tie moves the page. Paths fork. */
function Tie({ why, step, to }: { why: string; step: Step; to?: boolean }) {
  return (
    <button
      type="button"
      className="flex w-full cursor-pointer flex-col gap-3 rounded-card border border-default bg-surface p-4 text-left hover:bg-hover"
    >
      <span className="flex items-start gap-2 text-body text-default">
        <Icon name="arrow-right" size="sm" className={`mt-0.5 shrink-0 text-accent ${to ? '' : 'max-lg:rotate-90'}`} />
        {why}
      </span>
      <span className="flex flex-col gap-1 border-t border-soft pt-3">
        <span className="flex items-center gap-2 text-meta text-muted">
          <Dot hue={step.hue} />
          {step.source}
        </span>
        <span className="text-body font-semibold text-strong">{step.title}</span>
      </span>
    </button>
  )
}

function Trail() {
  const here = steps[2]
  return (
    <div className="min-h-dvh bg-canvas">
      <div className="mx-auto max-w-[78rem] px-4 pt-4 pb-16 lg:px-8 lg:pt-8">
        <nav aria-label="Da dove sei passato" className="flex items-center gap-2 overflow-hidden text-meta text-muted">
          <Button
            variant="ghost"
            className="ui-btn--icon -ml-2 shrink-0 max-lg:min-h-11 max-lg:min-w-11"
            aria-label="Indietro"
          >
            <Icon name="arrow-left" />
          </Button>
          <span className="truncate">Perché SQLite basta</span>
          <Icon name="chevron-right" size="xs" className="shrink-0" />
          <span className="truncate text-strong">Quando il monolite non basta più</span>
        </nav>
        <div className="mt-6 grid items-center gap-6 lg:mt-12 lg:grid-cols-[17rem_minmax(0,1fr)_17rem] lg:gap-8">
          <section aria-labelledby="from" className="flex flex-col gap-3">
            <h2 id="from" className="text-title text-strong">
              Ci arrivi da
            </h2>
            <Tie step={steps[0]} why="Cosa succede quando «basta» smette di bastare." />
          </section>
          <article className="rounded-card border border-default bg-surface p-5 shadow-2 lg:p-8">
            <Meta step={here} />
            <h1 className="mt-3 font-serif text-[1.75rem] leading-[1.15] text-strong lg:text-[2.25rem]">
              {here.title}
            </h1>
            <Quote className="mt-5 text-[1.25rem]">{here.quote}</Quote>
            <p className="mt-4 flex items-start gap-2 text-body text-default">
              <Icon name="pencil" size="sm" className="mt-0.5 shrink-0 text-muted" />
              {here.why}
            </p>
            <Button className="mt-6 max-lg:min-h-11">Leggi</Button>
          </article>
          <section aria-labelledby="to" className="flex flex-col gap-3">
            <h2 id="to" className="text-title text-strong">
              Porta a
            </h2>
            <Tie to step={steps[3]} why="E se crescere volesse dire avere più parti, non meno?" />
            <Tie to step={steps[1]} why="Ma questi non sono mai cresciuti: per questo reggono?" />
            <Button variant="ghost" className="justify-start max-lg:min-h-11">
              <Icon name="plus" size="sm" />
              Collega un articolo
            </Button>
          </section>
        </div>
      </div>
    </div>
  )
}

/* C: La trama. Every thread is a line through time and every kept article a knot; where two lines meet, one article
   is in both. A dashed line is a thread Read noticed: articles close in meaning, kept months apart in different
   categories, that the person never tied. They name it, or say it is not one. */
type Knot = [time: number, lane: number]
const lines: { hue: Hue; knots: Knot[]; found?: boolean }[] = [
  {
    hue: 'teal',
    knots: [
      [4, 20],
      [34, 26],
      [64, 50],
      [88, 24],
    ],
  },
  {
    hue: 'violet',
    knots: [
      [12, 58],
      [28, 50],
      [46, 60],
      [64, 50],
      [92, 62],
    ],
  },
  {
    hue: 'orange',
    knots: [
      [20, 88],
      [46, 60],
      [70, 86],
      [94, 90],
    ],
  },
  {
    hue: 'slate',
    knots: [
      [24, 8],
      [50, 14],
      [74, 6],
      [96, 10],
    ],
    found: true,
  },
]

function Weave({ upright, className }: { upright?: boolean; className: string }) {
  const [w, h] = upright ? [350, 460] : [900, 340]
  const at = ([t, lane]: Knot): [number, number] =>
    upright
      ? [20 + (lane / 100) * (w - 40), 30 + (t / 100) * (h - 50)]
      : [20 + (t / 100) * (w - 40), 30 + (lane / 100) * (h - 70)]
  const path = (knots: Knot[]) =>
    knots
      .map(at)
      .map(([x, y], i, all) => {
        if (i === 0) return `M${x},${y}`
        const [px, py] = all[i - 1]
        return upright
          ? `C${px},${(py + y) / 2} ${x},${(py + y) / 2} ${x},${y}`
          : `C${(px + x) / 2},${py} ${(px + x) / 2},${y} ${x},${y}`
      })
      .join(' ')
  const years: [number, string][] = [
    [0, 'mar 2025'],
    [48, 'gen 2026'],
    [90, 'oggi'],
  ]
  return (
    <svg
      viewBox={`0 0 ${w} ${h}`}
      role="img"
      aria-label="Tre fili nel tempo: due articoli stanno in due fili. Un quarto filo, tratteggiato, l’ha notato Read."
      className={className}
    >
      {years.map(([t, label]) => {
        const [x, y] = at([t, 0])
        return upright ? (
          <text key={label} x={w - 4} y={y - 14} textAnchor="end" className="fill-[var(--ot-muted)] text-[12px]">
            {label}
          </text>
        ) : (
          <text key={label} x={x} y={h - 6} className="fill-[var(--ot-muted)] text-[13px]">
            {label}
          </text>
        )
      })}
      {lines.map((l) => (
        <path
          key={l.hue}
          data-hue={l.hue}
          d={path(l.knots)}
          fill="none"
          strokeWidth={l.hue === 'teal' ? 5 : 3}
          strokeLinecap="round"
          strokeDasharray={l.found ? '2 9' : undefined}
          className="stroke-[var(--hue-solid)]"
        />
      ))}
      {lines.flatMap((l) =>
        l.knots.map((k) => {
          const [x, y] = at(k)
          const shared = lines.filter((o) => o.knots.some((n) => n[0] === k[0] && n[1] === k[1])).length > 1
          return (
            <circle
              key={`${l.hue}-${k[0]}`}
              data-hue={l.hue}
              cx={x}
              cy={y}
              r={shared ? 11 : 7}
              strokeWidth={shared ? 4 : 3}
              className={
                shared
                  ? 'fill-[var(--ot-surface)] stroke-[var(--ot-text-strong)]'
                  : 'fill-[var(--ot-surface)] stroke-[var(--hue-solid)]'
              }
            />
          )
        }),
      )}
    </svg>
  )
}

function Trama() {
  return (
    <Frame active={-1}>
      <div className="mx-auto max-w-[62rem] px-4 pt-2 pb-16 lg:px-8 lg:pt-10">
        <h1 className="text-display text-strong">Fili</h1>
        <Weave className="mt-6 hidden w-full lg:block" />
        <Weave upright className="mt-4 w-full lg:hidden" />
        <div className="mt-6 grid gap-6 lg:grid-cols-2 lg:gap-10">
          <ul className="divide-y divide-soft">
            {threads.map((t, i) => (
              <li key={t.name}>
                <button type="button" className="flex min-h-14 w-full cursor-pointer items-center gap-3 py-3 text-left">
                  <Dot hue={t.hue} />
                  <span className="min-w-0 flex-1 font-serif text-[1.125rem] text-strong">{t.name}</span>
                  {i === 0 && <Chip hue="orange">2 ti contraddicono</Chip>}
                  <span className="text-meta text-muted tabular-nums">{t.n}</span>
                </button>
              </li>
            ))}
          </ul>
          <section aria-labelledby="found" className="rounded-card border border-dashed border-strong p-5">
            <h2 id="found" className="text-title text-strong">
              Questi quattro si parlano
            </h2>
            <ul className="mt-3 flex flex-col gap-2 text-body text-default">
              {[
                ['Il silenzio nelle biblioteche è un’invenzione recente', 'Storia'],
                ['Cuffie in ufficio: cosa abbiamo smesso di sentire', 'Lavoro'],
                ['Gli uccelli cantano più forte in città', 'Scienza'],
                ['Progettare una notifica che non suona', 'Tecnologia'],
              ].map(([title, place]) => (
                <li key={title} className="flex items-baseline justify-between gap-3">
                  <span className="min-w-0">{title}</span>
                  <span className="shrink-0 text-meta text-muted">{place}</span>
                </li>
              ))}
            </ul>
            <div className="mt-4 flex gap-2">
              <Button variant="primary" className="max-lg:min-h-11">
                Dagli un nome
              </Button>
              <Button variant="ghost" className="max-lg:min-h-11">
                Non è un filo
              </Button>
            </div>
          </section>
        </div>
      </div>
    </Frame>
  )
}

/* Nell'articolo: the gesture, the same for every proposal. Keeping an article close to a thread offers to continue it:
   which thread, how it bears on it, and why. */
function InArticle() {
  return (
    <div className="min-h-dvh bg-surface">
      <article className="mx-auto max-w-[38rem] px-5 pt-8 pb-96 lg:pt-14">
        <Meta step={steps[3]} />
        <h1 className="mt-4 font-serif text-[1.875rem] leading-[1.12] text-strong lg:text-[2.375rem]">
          {steps[3].title}
        </h1>
        <p className="mt-6 font-serif text-[1.1875rem] leading-[1.7] text-default">
          Dopo tre estati di siccità i boschi con una specie sola hanno perso un albero su cinque.{' '}
          <mark className="bg-highlight text-on-highlight">{steps[3].quote}</mark> I forestali ora piantano querce,
          tigli e aceri insieme, e lasciano che siano loro a trovare l’equilibrio.
        </p>
      </article>
      <form
        aria-label="Continua un filo"
        className="fixed inset-x-0 bottom-0 flex flex-col gap-4 rounded-t-card border border-default bg-pop p-5 shadow-2 lg:inset-x-auto lg:right-8 lg:bottom-8 lg:w-[26rem] lg:rounded-card"
      >
        <div className="flex items-center justify-between">
          <h2 className="text-title text-strong">Continua un filo</h2>
          <Button
            variant="ghost"
            className="ui-btn--icon -my-2 -mr-2 max-lg:min-h-11 max-lg:min-w-11"
            aria-label="Chiudi"
          >
            <Icon name="x" />
          </Button>
        </div>
        <div className="-mx-2 flex flex-col">
          <button
            type="button"
            aria-pressed="true"
            className="flex min-h-11 items-center gap-3 rounded-control bg-selected px-2 text-left text-body font-medium text-strong"
          >
            <Dot hue="teal" />
            <span className="flex-1">{question}</span>
            <Icon name="check" size="sm" className="text-accent" />
          </button>
          <button
            type="button"
            aria-pressed="false"
            className="flex min-h-11 items-center gap-3 rounded-control px-2 text-left text-body text-default"
          >
            <Icon name="plus" size="xs" className="-mx-0.5 text-muted" />
            Nuovo filo da qui
          </button>
        </div>
        <SegmentedControl
          label="Che cosa fa al filo"
          value="contraddice"
          onChange={() => {}}
          className="w-full"
          options={(['conferma', 'approfondisce', 'contraddice'] as const).map((b) => ({
            id: b,
            label: b,
          }))}
        />
        <textarea
          aria-label="Perché"
          rows={2}
          defaultValue={steps[3].why}
          className="ui-input h-auto w-full resize-none py-2"
        />
        <Button variant="primary" type="submit" className="max-lg:min-h-11">
          Aggiungi al filo
        </Button>
      </form>
    </div>
  )
}

export const A_La_domanda: StoryObj = { name: 'A · La domanda', render: () => <Question /> }
export const B_Il_sentiero: StoryObj = { name: 'B · Il sentiero', render: () => <Trail /> }
export const C_La_trama: StoryObj = { name: 'C · La trama', render: () => <Trama /> }
export const Nell_articolo: StoryObj = { name: 'Nell’articolo', render: () => <InArticle /> }
