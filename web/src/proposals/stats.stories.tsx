import type { Meta, StoryObj } from '@storybook/react-vite'
import type { ReactNode } from 'react'
import type { Bucket } from '../stats/buckets'
import { Columns, Field, fieldShape, Growth, Ranks, Week } from '../stats/charts'
import { Button, Icon, SegmentedControl, type Hue, type IconName } from '../ui'

// Proposals for "Statistiche": everything Read knows of how the person reads, what comes in and what stays. All three
// show the same data; they differ in what leads. Each number says where it comes from. A sample of made-up data, the
// same in all. A was chosen on 2026-12-21 and is built in web/src/stats. Shots: `make proposal-shots NAME=stats`.
const meta: Meta = { title: 'Proposals/stats', parameters: { layout: 'fullscreen' } }
export default meta

/* ---- the sample ---- */

let seed = 7
const rnd = () => (seed = (seed * 16807) % 2147483647) / 2147483647
const days: Bucket[] = Array.from({ length: 30 }, (_, i) => {
  const weekend = (i + 0) % 7 >= 5
  const all = Math.round((weekend ? 92 : 168) + rnd() * 46)
  const kept = Math.round(rnd() * 3.1)
  const opened = Math.round(4 + rnd() * (weekend ? 5 : 9))
  const date = new Date(2026, 10, 22 + i)
  return {
    label: date.toLocaleDateString('it', { weekday: 'short', day: 'numeric', month: 'short' }),
    date: date.toISOString(),
    arrived: all,
    opened: opened + kept,
    kept,
    minutes: 0,
    memory: 0,
  }
})
const sum = (f: (d: Bucket) => number) => days.reduce((n, d) => n + f(d), 0)
const kept = sum((d) => d.kept)
const opened = sum((d) => d.opened)
const arrived = sum((d) => d.arrived)
const n = (v: number) => v.toLocaleString('it', { useGrouping: true })
const perDay = days.map((d) => ({ label: d.label, value: d.opened }))
const weekDays = ['lun', 'mar', 'mer', 'gio', 'ven', 'sab', 'dom']
const cells = weekDays.map((_, d) =>
  Array.from({ length: 24 }, (_, h) => {
    const morning = d < 5 && (h === 7 || h === 8) ? 9 : d >= 5 && (h === 9 || h === 10) ? 7 : 0
    const evening = h >= 21 && h <= 22 ? 4 : 0
    const noon = h === 13 ? 2 : 0
    return h > 6 && h < 24 ? Math.round((morning + evening + noon) * (0.6 + rnd() * 0.6) + rnd() * 0.8) : 0
  }),
)
const memory: number[] = []
days.forEach((d, i) => memory.push((memory[i - 1] ?? 211) + d.kept))
const sources: { name: string; hue: Hue; opened: number; arrived: number }[] = [
  { name: 'Il Post', hue: 'orange', opened: 64, arrived: 612 },
  { name: 'Quanta Magazine', hue: 'violet', opened: 41, arrived: 48 },
  { name: 'Valigia Blu', hue: 'blue', opened: 33, arrived: 71 },
  { name: 'SQLite News', hue: 'teal', opened: 18, arrived: 22 },
  { name: 'Field Notes', hue: 'green', opened: 14, arrived: 19 },
]
const topics = [
  { name: 'Tecnologia / Database', n: 58, plus: 12 },
  { name: 'Politica / Europa', n: 44, plus: 6 },
  { name: 'Scienza / Matematica', n: 39, plus: 9 },
  { name: 'Società / Scuola', n: 27, plus: 1 },
  { name: 'Da ordinare', n: 11, plus: 4 },
]
const tasks = [
  { name: 'Leggere chi e cosa', tokens: 1_840_000 },
  { name: 'Scegliere i tuoi 5', tokens: 620_000 },
  { name: 'Riassunti', tokens: 210_000 },
  { name: 'Domande', tokens: 140_000 },
]

/* ---- pieces ---- */

function Dot({ hue }: { hue: Hue }) {
  return <span aria-hidden="true" data-hue={hue} className="me-2 inline-block size-2 rounded-full bg-hue-solid" />
}

function Period() {
  return (
    <SegmentedControl
      label="Periodo"
      value="30"
      onChange={() => {}}
      options={[
        { id: '7', label: '7 giorni' },
        { id: '30', label: '30 giorni' },
        { id: '365', label: 'Un anno' },
        { id: 'all', label: 'Tutto' },
      ]}
    />
  )
}

function Menu() {
  return (
    <Button variant="ghost" size="sm" className="ui-btn--icon -ml-2 lg:hidden" aria-label="Menu">
      <Icon name="menu" />
    </Button>
  )
}

const tip = (day: string, v: ReactNode) => (
  <>
    <span className="text-muted">{day}</span> {v}
  </>
)

const fieldTip = (d: Bucket) => tip(d.label, `${d.arrived} arrivati, ${d.opened} aperti, ${d.kept} conservati`)

function Dates() {
  return (
    <div className="mt-2 flex justify-between text-hint text-muted">
      <span>22 novembre</span>
      <span>6 dicembre</span>
      <span>21 dicembre</span>
    </div>
  )
}

function TheField() {
  return (
    <div>
      <Field
        cols={days}
        shape={fieldShape(days, true)}
        label={`Gli articoli di 30 giorni: ${n(arrived)} arrivati`}
        tip={fieldTip}
      />
      <Dates />
    </div>
  )
}

function Reading({ height }: { height?: number }) {
  return (
    <div>
      <Columns
        data={perDay}
        height={height}
        label="Articoli aperti ogni giorno"
        tip={(d, v) => tip(d, `${v} aperti`)}
      />
      <Dates />
    </div>
  )
}

function Hours() {
  return (
    <Week
      cells={cells}
      days={weekDays}
      label="Quando leggi, per giorno della settimana e ora"
      tip={(d, h, v) => tip(`${d}, ore ${h}`, `${v} aperti`)}
    />
  )
}

function Sources() {
  return (
    <Ranks
      rows={sources.map((s) => ({
        name: (
          <>
            <Dot hue={s.hue} />
            {s.name}
          </>
        ),
        value: s.opened,
        text: `${s.opened} di ${s.arrived}`,
      }))}
    />
  )
}

function Memory({ height }: { height?: number }) {
  return (
    <Growth
      values={memory}
      labels={days.map((d) => d.label)}
      height={height}
      label={`La memoria è cresciuta da ${memory[0]} a ${memory[29]} articoli`}
      tip={(d, v) => tip(d, `${v} conservati`)}
    />
  )
}

const Topics = () => <Ranks rows={topics.map((t) => ({ name: t.name, value: t.n, text: `${t.n}, +${t.plus}` }))} />

const Tokens = () => (
  <Ranks rows={tasks.map((t) => ({ name: t.name, value: t.tokens, text: `${n(Math.round(t.tokens / 1000))} mila` }))} />
)

function Facts({ rows }: { rows: [string, string][] }) {
  return (
    <dl className="flex flex-col divide-y divide-soft">
      {rows.map(([k, v]) => (
        <div key={k} className="flex items-baseline gap-3 py-2 text-body">
          <dt className="min-w-0 flex-1 text-default">{k}</dt>
          <dd className="text-strong tabular-nums">{v}</dd>
        </div>
      ))}
    </dl>
  )
}

const asked: [string, string][] = [
  ['Ricerche', '86'],
  ['Domande alla memoria', '19'],
  ['Domande agli articoli', '23'],
  ['Dagli agenti (MCP)', '61'],
  ['Da riga di comando', '14'],
]
const outside: [string, string][] = [
  ['Newsletter seguite', '9'],
  ['Lettere arrivate', '74'],
  ['Mandati a OpenTodo', '28'],
  ['Finiti lì', '21'],
]
const server: [string, string][] = [
  ['Letture delle fonti riuscite', '99,2%'],
  ['Fonti che non rispondono', '3'],
  ['Spazio usato', '412 MB'],
  ['Cresce ogni mese di', '38 MB'],
]
const five: [string, string][] = [
  ['Letti ogni giorno', '3,6 di 5'],
  ['Giorni finiti', '14 di 30'],
  ['Più come questo', '17'],
  ['Meno come questo', '9'],
]

type Insight = { icon: IconName; title: string; why: string; act?: string }
const insights: Insight[] = [
  {
    icon: 'clock',
    title: 'Leggi al mattino',
    why: 'Il 58% di quello che apri, lo apri tra le 7 e le 9.',
  },
  {
    icon: 'rss',
    title: '12 fonti non le apri mai',
    why: 'In 30 giorni hanno portato 1.640 articoli, un terzo di tutto.',
    act: 'Guardale',
  },
  {
    icon: 'library',
    title: 'Database cresce più di tutto',
    why: '12 articoli in più in un mese. Il più vicino a un tema tuo.',
    act: 'Cosa ne so',
  },
]

function InsightCard({ i }: { i: Insight }) {
  return (
    <li className="flex flex-col gap-1.5 rounded-surface border border-default bg-surface p-4">
      <Icon name={i.icon} size="sm" className="text-accent" />
      <h3 className="text-title text-strong">{i.title}</h3>
      <p className="flex-1 text-body text-muted">{i.why}</p>
      {i.act && (
        <span className="pt-1">
          <Button variant="link">{i.act}</Button>
        </span>
      )}
    </li>
  )
}

function Chapter({ title, lead, children }: { title: string; lead: string; children: ReactNode }) {
  return (
    <section className="grid gap-x-10 gap-y-5 border-t border-default pt-6 lg:grid-cols-[15rem_minmax(0,1fr)]">
      <div className="flex flex-col gap-2">
        <h2 className="text-h2 text-strong">{title}</h2>
        <p className="max-w-[40ch] text-body text-muted">{lead}</p>
      </div>
      <div className="grid min-w-0 gap-x-10 gap-y-8 md:grid-cols-2">{children}</div>
    </section>
  )
}

function Part({ title, wide, children }: { title: string; wide?: boolean; children: ReactNode }) {
  return (
    <div className={`flex min-w-0 flex-col gap-3 ${wide ? 'md:col-span-2' : ''}`}>
      <h3 className="text-body font-semibold text-strong">{title}</h3>
      {children}
    </div>
  )
}

/* A: Il campo (recommended). The page opens on the thing itself: every article of the month is a dot, a column is a
   day, and the few that were opened and kept are the lit strip at the foot. The three numbers above are its legend.
   Then what Read noticed, each with something to do, then a chapter per subject with everything there is. */
function TheFieldPage() {
  const legend: [string, number, string, string][] = [
    ['Arrivati', arrived, 'bg-stat-rest', 'da 183 fonti e 9 newsletter'],
    ['Aperti', opened, 'bg-stat-mid', 'circa 31 ore di lettura'],
    ['Conservati', kept, 'bg-accent', 'con 63 evidenziazioni'],
  ]
  return (
    <main className="min-h-dvh bg-canvas">
      <div className="mx-auto flex max-w-[72rem] flex-col gap-10 px-4 pt-4 pb-20 lg:px-10 lg:pt-8">
        <header className="flex flex-wrap items-center gap-x-3 gap-y-3">
          <Menu />
          <h1 className="flex-1 text-h1 text-strong">Statistiche</h1>
          <Period />
        </header>
        <section className="flex flex-col gap-8">
          <dl className="grid grid-cols-3 gap-4 lg:max-w-[46rem] lg:gap-10">
            {legend.map(([k, v, c, more]) => (
              <div key={k} className="flex flex-col gap-1">
                <dt className="flex items-center gap-2 text-body text-default">
                  <span aria-hidden="true" className={`size-2.5 rounded-full ${c}`} />
                  {k}
                </dt>
                <dd className="text-[1.75rem] leading-none font-semibold tracking-[-0.03em] text-strong lg:text-[3.25rem]">
                  {n(v)}
                </dd>
                <dd className="text-meta text-muted">{more}</dd>
              </div>
            ))}
          </dl>
          <TheField />
          <p className="-mt-4 text-meta text-muted">Ogni punto è un articolo, ogni colonna un giorno.</p>
        </section>
        <ul aria-label="Cosa ho notato" className="grid gap-3 md:grid-cols-3">
          {insights.map((i) => (
            <InsightCard key={i.title} i={i} />
          ))}
        </ul>
        <Chapter title="Come leggi" lead="Un articolo conta quando lo apri. Quelli saltati non contano.">
          <Part title="Quando" wide>
            <Hours />
          </Part>
          <Part title="Ogni giorno">
            <Reading />
          </Part>
          <Part title="I tuoi 5">
            <Facts rows={five} />
          </Part>
        </Chapter>
        <Chapter title="Le fonti" lead="Quanti articoli apri di quelli che arrivano, nel periodo.">
          <Part title="Le più lette">
            <Sources />
          </Part>
          <Part title="Da sistemare">
            <Facts
              rows={[
                ['Mai aperte', '12'],
                ['Ferme da tempo', '7'],
                ['Non rispondono', '3'],
                ['Portano più di 20 articoli al giorno', '4'],
              ]}
            />
          </Part>
        </Chapter>
        <Chapter title="La memoria" lead="Quello che hai conservato resta, anche se la fonte sparisce.">
          <Part title={`${memory[29]} articoli conservati`}>
            <Memory />
            <Dates />
          </Part>
          <Part title="Di cosa parla">
            <Topics />
          </Part>
        </Chapter>
        <Chapter title="Cerca, chiedi, collega" lead="Dall’app, dagli agenti e dalla riga di comando.">
          <Part title="Cerca e chiedi">
            <Facts rows={asked} />
          </Part>
          <Part title="Posta e OpenTodo">
            <Facts rows={outside} />
          </Part>
        </Chapter>
        <Chapter title="AI e server" lead="Il costo è una stima con i prezzi che hai scritto nelle impostazioni.">
          <Part title="2,8 milioni di token, circa 1,90 $">
            <Tokens />
          </Part>
          <Part title="Il tuo server">
            <Facts rows={server} />
          </Part>
        </Chapter>
      </div>
    </main>
  )
}

/* B: Il cruscotto. Everything at once, on one board: tiles of different sizes, the numbers first, for someone who
   opens it often and knows where to look. The least words; what Read noticed is a column at the side. */
function Tile({ title, big, span, children }: { title: string; big?: string; span?: string; children?: ReactNode }) {
  return (
    <section
      className={`flex min-w-0 flex-col gap-3 rounded-surface border border-default bg-surface p-4 ${span ?? ''}`}
    >
      <h2 className="text-meta font-medium text-muted">{title}</h2>
      {big && <p className="-mt-2 text-display text-strong">{big}</p>}
      {children}
    </section>
  )
}

function BoardPage() {
  return (
    <main className="min-h-dvh bg-canvas">
      <div className="mx-auto flex max-w-[84rem] flex-col gap-4 px-4 pt-4 pb-20 lg:px-8 lg:pt-6">
        <header className="flex flex-wrap items-center gap-3">
          <Menu />
          <h1 className="flex-1 text-h1 text-strong">Statistiche</h1>
          <Period />
        </header>
        <div className="grid gap-3 md:grid-cols-2 lg:grid-cols-4">
          <Tile title="Aperti" big={n(opened)} span="lg:col-span-2">
            <Reading height={110} />
          </Tile>
          <Tile title="Quando leggi" span="lg:col-span-2">
            <Hours />
          </Tile>
          <Tile title="Conservati" big={n(memory[29])}>
            <Memory height={96} />
          </Tile>
          <Tile title="I tuoi 5" big="3,6 di 5">
            <Facts rows={five.slice(1)} />
          </Tile>
          <Tile title="Le fonti più lette" span="lg:row-span-2">
            <Sources />
            <Facts
              rows={[
                ['Mai aperte', '12'],
                ['Ferme', '7'],
                ['Non rispondono', '3'],
              ]}
            />
          </Tile>
          <Tile title="Cosa ho notato" span="lg:row-span-2">
            <ul className="flex flex-col gap-4">
              {insights.map((i) => (
                <li key={i.title} className="flex flex-col gap-1">
                  <h3 className="text-body font-semibold text-strong">{i.title}</h3>
                  <p className="text-meta text-muted">{i.why}</p>
                  {i.act && (
                    <Button variant="link" className="self-start">
                      {i.act}
                    </Button>
                  )}
                </li>
              ))}
            </ul>
          </Tile>
          <Tile title="Di cosa parla la memoria" span="lg:col-span-2">
            <Topics />
          </Tile>
          <Tile title="Cerca e chiedi">
            <Facts rows={asked} />
          </Tile>
          <Tile title="AI" big="1,90 $">
            <Tokens />
          </Tile>
          <Tile title="Posta e OpenTodo">
            <Facts rows={outside} />
          </Tile>
          <Tile title="Il tuo server">
            <Facts rows={server} />
          </Tile>
        </div>
      </div>
    </main>
  )
}

/* C: Il racconto. A page to read, as a letter from your reader: one large sentence per discovery, with the number in
   it, and its chart under it. Fewer things at a time; all the other numbers fold in "Tutti i numeri" at the end. */
function Say({ children, chart, act }: { children: ReactNode; chart: ReactNode; act?: string }) {
  return (
    <section className="flex flex-col gap-6">
      <h2 className="font-serif text-[1.75rem] leading-[1.2] tracking-[-0.015em] text-balance text-strong lg:text-[2.5rem]">
        {children}
      </h2>
      {chart}
      {act && (
        <Button className="self-start" variant="secondary">
          {act}
        </Button>
      )}
    </section>
  )
}

const Mark = ({ children }: { children: ReactNode }) => <span className="text-accent">{children}</span>

function StoryPage() {
  return (
    <main className="min-h-dvh bg-surface">
      <div className="mx-auto flex max-w-[46rem] flex-col gap-20 px-4 pt-4 pb-20 lg:pt-10">
        <header className="flex flex-wrap items-center gap-3">
          <Menu />
          <h1 className="flex-1 text-h1 text-strong">Il tuo mese</h1>
          <Period />
        </header>
        <Say chart={<TheField />}>
          Sono arrivati {n(arrived)} articoli. Ne hai aperti <Mark>{opened}</Mark> e conservati <Mark>{kept}</Mark>.
        </Say>
        <Say chart={<Hours />}>
          Leggi al mattino: il <Mark>58%</Mark> tra le 7 e le 9.
        </Say>
        <Say chart={<Sources />} act="Guarda le 12 che non apri mai">
          Cinque fonti fanno <Mark>metà</Mark> di quello che leggi.
        </Say>
        <Say chart={<Memory />} act="Cosa ne so">
          La tua memoria ha <Mark>{memory[29]}</Mark> articoli, e i database crescono più di tutto.
        </Say>
        <section className="flex flex-col gap-4">
          <h2 className="text-h2 text-strong">Tutti i numeri</h2>
          <div className="grid gap-x-10 gap-y-8 md:grid-cols-2">
            <Part title="I tuoi 5">
              <Facts rows={five} />
            </Part>
            <Part title="Cerca e chiedi">
              <Facts rows={asked} />
            </Part>
            <Part title="Posta e OpenTodo">
              <Facts rows={outside} />
            </Part>
            <Part title="Il tuo server">
              <Facts rows={server} />
            </Part>
            <Part title="Di cosa parla la memoria">
              <Topics />
            </Part>
            <Part title="AI, circa 1,90 $">
              <Tokens />
            </Part>
          </div>
        </section>
      </div>
    </main>
  )
}

export const AIlCampo: StoryObj = { name: 'A · Il campo', render: () => <TheFieldPage /> }
export const BIlCruscotto: StoryObj = { name: 'B · Il cruscotto', render: () => <BoardPage /> }
export const CIlRacconto: StoryObj = { name: 'C · Il racconto', render: () => <StoryPage /> }
