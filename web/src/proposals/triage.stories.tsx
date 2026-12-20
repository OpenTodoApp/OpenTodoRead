import type { Meta, StoryObj } from '@storybook/react-vite'
import { Button, Chip, Icon, Kbd, type Hue, type IconName } from '../ui'
import { stories, type Story } from './fixtures'

// Proposals for deciding before reading (triage): read now, later, into a collection, or skip, without the article
// taking the screen. One story per alternative, each at a phone and a computer width. The sidebar stays as it is and
// is left out here. Shots: `make proposal-shots NAME=triage`.
const meta: Meta = { title: 'Proposals/triage', parameters: { layout: 'fullscreen' } }
export default meta

/** Why each article is in front of the person: the reader says it, no AI needed. */
const why: Record<number, string> = {
  1: 'Ne parlano 4 delle tue fonti',
  2: 'Regola: Database',
  3: 'Segui Quanta Magazine',
  4: 'Segui NASA',
  5: 'Hai letto tutto di The Go Blog',
  6: 'Ne parlano 2 delle tue fonti',
}
const list = stories.slice(0, 6)
const left = 41

type Decision = { icon: IconName; label: string; key: string; primary?: boolean }
const decisions: Decision[] = [
  { icon: 'book-open', label: 'Leggi ora', key: 'Invio', primary: true },
  { icon: 'clock', label: 'Più tardi', key: 'd' },
  { icon: 'layers', label: 'In una raccolta', key: 'c' },
  { icon: 'x', label: 'Salta', key: 's' },
]

function Dot({ hue }: { hue: Hue }) {
  return <span aria-hidden="true" data-hue={hue} className="size-2 shrink-0 rounded-full bg-hue-solid" />
}

function Meta({ s }: { s: Story }) {
  return (
    <span className="flex min-w-0 items-center gap-2 text-meta text-muted">
      <Dot hue={s.hue} />
      <span className="truncate text-default">{s.source}</span>
      <span aria-hidden="true">·</span>
      <span className="shrink-0">{s.time}</span>
      <span aria-hidden="true">·</span>
      <span className="shrink-0">{s.minutes} min</span>
    </span>
  )
}

function Why({ s }: { s: Story }) {
  return (
    <p className="flex flex-wrap items-center gap-1.5 text-meta text-muted">
      <Icon name="sparkles" size="xs" />
      <span>{why[s.id]}</span>
      {s.about.map((a) => (
        <Chip key={a}>{a}</Chip>
      ))}
    </p>
  )
}

function Header({ title, children }: { title: string; children?: React.ReactNode }) {
  return (
    <header className="flex flex-col gap-1 px-4 pt-4 pb-3 lg:px-8 lg:pt-8">
      <div className="flex items-center gap-2">
        <Button variant="ghost" size="sm" className="ui-btn--icon -ml-2 lg:hidden" aria-label="Menu">
          <Icon name="menu" />
        </Button>
        <h1 className="text-h1 text-strong">{title}</h1>
        <span className="mt-1 text-meta text-muted tabular-nums">{left} da decidere</span>
      </div>
      {children}
    </header>
  )
}

/* A: Nella lista. The list is where you decide. A tap opens the row in place: the start of the text, why it is here,
   and the four decisions; only "Leggi ora" opens the article. On a computer the decisions also sit at the end of the
   row under the pointer; on a phone a row swipes right for later and left to skip, as a task row in OpenTodo. */
function InTheList() {
  const [open, hover, swiped] = [list[0], list[1], list[2]]
  return (
    <div className="min-h-dvh bg-canvas">
      <div className="mx-auto max-w-[46rem]">
        <Header title="Da decidere" />
        <ul className="flex flex-col gap-1 px-2 pb-10">
          {list.map((s) =>
            s.id === open.id ? (
              <li key={s.id} className="flex flex-col gap-3 rounded-card bg-surface px-4 py-4 shadow-2">
                <Meta s={s} />
                <h2 className="text-[1.0625rem] leading-[1.35] font-semibold text-strong">{s.title}</h2>
                <p className="text-body text-default">{s.excerpt}</p>
                <Why s={s} />
                <div className="flex flex-wrap gap-2">
                  {decisions.map((d) => (
                    <Button key={d.label} size="sm" variant={d.primary ? 'primary' : 'secondary'}>
                      <Icon name={d.icon} size="sm" />
                      {d.label}
                    </Button>
                  ))}
                </div>
              </li>
            ) : s.id === swiped.id ? (
              <li key={s.id} className="relative overflow-hidden rounded-card lg:hidden">
                <div className="absolute inset-0 flex items-center gap-2 bg-accent px-4 text-meta font-medium text-on-accent">
                  <Icon name="clock" size="sm" />
                  Più tardi
                </div>
                <div className="relative flex translate-x-28 flex-col gap-1 bg-canvas px-4 py-3">
                  <span className="line-clamp-2 text-[0.9375rem] leading-[1.35] font-semibold text-strong">
                    {s.title}
                  </span>
                  <Meta s={s} />
                </div>
              </li>
            ) : (
              <li
                key={s.id}
                className={`group flex items-center gap-3 rounded-card px-4 py-3 ${s.id === hover.id ? 'lg:bg-hover' : ''}`}
              >
                <div className="flex min-w-0 flex-1 flex-col gap-1">
                  <span className="line-clamp-2 text-[0.9375rem] leading-[1.35] font-semibold text-strong">
                    {s.title}
                  </span>
                  <Meta s={s} />
                </div>
                {s.id === hover.id && (
                  <div className="hidden shrink-0 items-center gap-0.5 lg:flex">
                    {decisions.map((d) => (
                      <Button key={d.label} variant="ghost" size="sm" className="ui-btn--icon" aria-label={d.label}>
                        <Icon name={d.icon} />
                      </Button>
                    ))}
                  </div>
                )}
              </li>
            ),
          )}
        </ul>
      </div>
    </div>
  )
}

/* B: Una alla volta, like OpenTodo's Inbox triage. "Decidi" turns the list into one card at a time: the source, the
   title, the start of the text, why it is here and who else writes about it. One key per decision, j and k to move;
   on a phone the decisions are a bar at the bottom and the card swipes. The list stays for those who prefer it. */
function OneAtATime() {
  const s = list[0]
  const done = 3
  return (
    <div className="flex min-h-dvh flex-col bg-canvas">
      <Header title="Decidi">
        <div className="mt-2 h-1 overflow-hidden rounded-full bg-sunken" aria-hidden="true">
          <div className="h-full rounded-full bg-accent" style={{ width: `${(done / (done + left)) * 100}%` }} />
        </div>
      </Header>
      <main className="flex flex-1 flex-col px-4 pb-28 lg:items-center lg:px-8 lg:pt-6 lg:pb-10">
        <article className="flex w-full max-w-[46rem] flex-col gap-4 rounded-card border border-soft bg-surface p-5 shadow-2 lg:p-8">
          <div className="flex items-center justify-between gap-2">
            <Meta s={s} />
            <span className="shrink-0 text-meta text-faint tabular-nums">
              {done + 1} di {done + left}
            </span>
          </div>
          <h2 className="font-serif text-[1.625rem] leading-[1.15] tracking-[-0.01em] text-strong lg:text-[2rem]">
            {s.title}
          </h2>
          <p className="font-serif text-[1.0625rem] leading-[1.6] text-default">{s.excerpt}</p>
          <Why s={s} />
          <div className="flex flex-col gap-1.5 rounded-card bg-sunken p-3">
            <p className="text-meta font-medium text-default">Ne scrivono anche</p>
            {[
              ['Internazionale', 'red', 'Bruxelles mette limiti all’AI in scuole e ospedali'],
              ['Reuters', 'blue', 'EU agrees curbs on AI in public services'],
            ].map(([src, hue, t]) => (
              <p key={src} className="flex min-w-0 items-center gap-2 text-meta text-muted">
                <Dot hue={hue as Hue} />
                <span className="shrink-0 text-default">{src}</span>
                <span className="truncate">{t}</span>
              </p>
            ))}
          </div>
          <div className="hidden flex-wrap gap-2 pt-2 lg:flex">
            {decisions.map((d) => (
              <Button key={d.label} variant={d.primary ? 'primary' : 'secondary'}>
                <Icon name={d.icon} size="sm" />
                {d.label}
                <Kbd>{d.key}</Kbd>
              </Button>
            ))}
          </div>
        </article>
        <p className="mt-4 hidden text-meta text-faint lg:block">
          <Kbd>j</Kbd> avanti · <Kbd>k</Kbd> indietro · <Kbd>a</Kbd> salta tutti gli articoli di questa storia
        </p>
      </main>
      <nav
        aria-label="Decisioni"
        className="fixed inset-x-0 bottom-0 grid grid-cols-4 border-t border-default bg-surface px-2 pt-2 pb-6 lg:hidden"
      >
        {decisions.map((d) => (
          <button
            key={d.label}
            type="button"
            className={`flex flex-col items-center gap-1 rounded-control py-1.5 text-meta ${d.primary ? 'text-accent' : 'text-default'}`}
          >
            <Icon name={d.icon} />
            {d.label}
          </button>
        ))}
      </nav>
    </div>
  )
}

/* C: Anteprima. A tap shows a preview, never the article: on a computer in the right pane (the start of the text,
   why it is here, the decisions, big), on a phone in a half sheet over the list. "Leggi ora" opens the article in
   that same place. */
function Preview() {
  const s = list[0]
  const card = (
    <div className="flex flex-col gap-4">
      <Meta s={s} />
      <h2 className="font-serif text-[1.5rem] leading-[1.15] text-strong lg:text-[2rem]">{s.title}</h2>
      <p className="font-serif text-[1.0625rem] leading-[1.6] text-default">{s.excerpt}</p>
      <Why s={s} />
      <div className="grid grid-cols-2 gap-2 pt-1 lg:flex lg:flex-wrap">
        {decisions.map((d) => (
          <Button key={d.label} variant={d.primary ? 'primary' : 'secondary'}>
            <Icon name={d.icon} size="sm" />
            {d.label}
          </Button>
        ))}
      </div>
    </div>
  )
  return (
    <div className="relative flex min-h-dvh bg-canvas lg:h-dvh">
      <section className="flex w-full flex-col lg:w-[400px] lg:shrink-0 lg:border-r lg:border-default">
        <Header title="Da decidere" />
        <ul className="flex flex-col gap-1 px-2 pb-10 lg:overflow-y-auto">
          {list.map((x) => (
            <li
              key={x.id}
              aria-current={x.id === s.id}
              className={`flex flex-col gap-1 rounded-card px-4 py-3 ${x.id === s.id ? 'bg-surface shadow-2' : ''}`}
            >
              <span className="line-clamp-2 text-[0.9375rem] leading-[1.35] font-semibold text-strong">{x.title}</span>
              <Meta s={x} />
            </li>
          ))}
        </ul>
      </section>
      <aside aria-label="Anteprima" className="hidden min-w-0 flex-1 bg-surface lg:block">
        <div className="mx-auto max-w-[36rem] px-8 pt-16">{card}</div>
      </aside>
      <div className="fixed inset-0 flex flex-col justify-end bg-black/30 lg:hidden">
        <aside aria-label="Anteprima" className="rounded-t-[1.25rem] bg-surface px-5 pt-3 pb-8 shadow-2">
          <div className="mx-auto mb-4 h-1 w-10 rounded-full bg-sunken" aria-hidden="true" />
          {card}
        </aside>
      </div>
    </div>
  )
}

export const A_Nella_lista: StoryObj = { name: 'A · Nella lista', render: () => <InTheList /> }
export const B_Una_alla_volta: StoryObj = { name: 'B · Una alla volta', render: () => <OneAtATime /> }
export const C_Anteprima: StoryObj = { name: 'C · Anteprima', render: () => <Preview /> }
