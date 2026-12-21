import type { Meta, StoryObj } from '@storybook/react-vite'
import type { ReactNode } from 'react'
import { Button, Icon, type Hue, type IconName } from '../ui'

// Proposals for "i tuoi 5 di oggi": the maintainer found it basic. Today the five are the first rows of the list with a
// small "why" line, a "Scelti dai tuoi segnali · Scegli di nuovo" line above them and nothing that explains how they
// were chosen. Each proposal makes the five a moment of its own (a date, how long they take, how far you are), tells
// for each one why it is there in words a person understands, and explains how Read chooses, with the signals and
// what you can change. The fourth story is the "Come scelgo" page that all three link to. At a phone and a computer
// width. Shots: `make proposal-shots NAME=five`.
const meta: Meta = { title: 'Proposals/five', parameters: { layout: 'fullscreen' } }
export default meta

type Pick = {
  source: string
  hue: Hue
  title: string
  excerpt: string
  minutes: number
  why: string
  icon: IconName
  done?: boolean
}

const picks: Pick[] = [
  {
    source: 'Il Post',
    hue: 'orange',
    title: 'Il governo ha approvato il decreto sulle bollette',
    excerpt: 'Prevede uno sconto per le famiglie con un reddito basso e un tetto ai prezzi del gas fino a marzo.',
    minutes: 4,
    why: 'Ne parlano 5 delle tue fonti',
    icon: 'newspaper',
    done: true,
  },
  {
    source: 'SQLite News',
    hue: 'teal',
    title: 'SQLite 3.52 porta le colonne generate negli indici',
    excerpt: 'Una novità piccola che cambia come si scrivono le query più comuni, con esempi.',
    minutes: 6,
    why: 'Riprende «SQLite in production», che hai conservato',
    icon: 'library',
    done: true,
  },
  {
    source: 'Quanta Magazine',
    hue: 'violet',
    title: 'Una nuova dimostrazione del teorema dei quattro colori',
    excerpt: 'Più corta di quella del 1976, e controllata da un computer in poche ore.',
    minutes: 11,
    why: 'Leggi quasi tutto di Quanta Magazine',
    icon: 'heart',
  },
  {
    source: 'Valigia Blu',
    hue: 'blue',
    title: 'Cosa cambia con la nuova legge europea sull’intelligenza artificiale',
    excerpt: 'Quali sistemi saranno vietati, quali controllati, e da quando.',
    minutes: 9,
    why: 'La tua regola «intelligenza artificiale»',
    icon: 'layers',
  },
  {
    source: 'Field Notes',
    hue: 'teal',
    title: 'Leggere meno, ricordare di più',
    excerpt: 'Un esperimento di un mese con una sola fonte al giorno e un quaderno accanto.',
    minutes: 8,
    why: 'Tra i più recenti, da una fonte che apri spesso',
    icon: 'clock',
  },
]

const total = picks.reduce((n, p) => n + p.minutes, 0)
const done = picks.filter((p) => p.done).length

function Dot({ hue }: { hue: Hue }) {
  return <span aria-hidden="true" data-hue={hue} className="size-2 shrink-0 rounded-full bg-hue-solid" />
}

function Why({ p }: { p: Pick }) {
  return (
    <span className="inline-flex items-center gap-1.5 rounded-full bg-accent-soft px-2.5 py-0.5 text-meta text-accent">
      <Icon name={p.icon} size="xs" />
      {p.why}
    </span>
  )
}

function Correct() {
  return (
    <span className="flex items-center gap-0.5">
      <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label="Più come questo">
        <Icon name="thumbs-up" size="sm" />
      </Button>
      <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label="Meno come questo">
        <Icon name="thumbs-down" size="sm" />
      </Button>
    </span>
  )
}

function Progress() {
  return (
    <span role="img" aria-label={`${done} di 5 letti`} className="flex gap-1">
      {picks.map((p, i) => (
        <span key={i} className={`h-1.5 w-6 rounded-full ${p.done ? 'bg-accent' : 'bg-sunken'}`} />
      ))}
    </span>
  )
}

function Menu() {
  return (
    <Button variant="ghost" size="sm" className="ui-btn--icon -ml-2 lg:hidden" aria-label="Menu">
      <Icon name="menu" />
    </Button>
  )
}

/** The words under the five on how they were chosen, the same in every proposal. */
function HowLine({ children }: { children?: ReactNode }) {
  return (
    <p className="flex flex-wrap items-center gap-x-2 gap-y-1 text-meta text-muted">
      <Icon name="sparkles" size="xs" />
      Scelti dai tuoi segnali: le notizie di cui parlano più fonti, quelle che riprendono ciò che conservi, le fonti che
      leggi di più e le tue regole.
      <a href="#" className="text-accent">
        Come scelgo
      </a>
      {children}
    </p>
  )
}

/* A: Il mattino (recommended). The five open the day like a small edition of your own: the date, "5 articoli, circa 38
   minuti", how far you are, and one sentence on how they were chosen with a link to "Come scelgo". Each is numbered,
   with room: the source, a larger title, two lines, and why it is here as a coloured line that reads like a sentence.
   Read ones fold to a quiet line with a tick, so the next one is always the first thing you see. "Più come questo /
   meno" sit at the end of each, and the question comes after the fifth. */
function Morning() {
  return (
    <div className="min-h-dvh bg-canvas">
      <div className="mx-auto flex max-w-[42rem] flex-col gap-6 px-4 pt-4 pb-16 lg:px-8 lg:pt-10">
        <header className="flex flex-col gap-3">
          <div className="flex items-center gap-2">
            <Menu />
            <p className="text-meta font-medium tracking-wide text-muted uppercase">Sabato 21 dicembre</p>
          </div>
          <h1 className="font-serif text-[2rem] leading-[1.1] tracking-[-0.015em] text-strong lg:text-[2.5rem]">
            I tuoi 5 di oggi
          </h1>
          <div className="flex flex-wrap items-center gap-3 text-meta text-muted">
            <Progress />
            <span>
              {done} di 5 letti · ancora circa {total - picks.filter((p) => p.done).reduce((n, p) => n + p.minutes, 0)}{' '}
              minuti
            </span>
            <Button variant="ghost" size="sm" className="ml-auto">
              <Icon name="rotate-ccw" size="sm" />
              Scegli di nuovo
            </Button>
          </div>
          <HowLine />
        </header>
        <ol className="flex flex-col gap-3">
          {picks.map((p, i) =>
            p.done ? (
              <li key={p.title} className="flex items-center gap-3 rounded-card px-4 py-2 text-meta text-muted">
                <span className="grid size-6 place-items-center rounded-full bg-success-soft text-on-success-soft">
                  <Icon name="check" size="xs" />
                </span>
                <span className="truncate">{p.title}</span>
              </li>
            ) : (
              <li key={p.title} className="flex gap-4 rounded-card border border-default bg-surface p-4 lg:p-5">
                <span className="font-serif text-[2rem] leading-none text-faint tabular-nums">{i + 1}</span>
                <div className="flex min-w-0 flex-1 flex-col gap-2">
                  <span className="flex items-center gap-2 text-meta text-muted">
                    <Dot hue={p.hue} />
                    <span className="text-default">{p.source}</span>
                    <span aria-hidden="true">·</span>
                    {p.minutes} min
                  </span>
                  <h2 className="text-[1.1875rem] leading-[1.3] font-semibold text-strong">{p.title}</h2>
                  <p className="line-clamp-2 text-body text-muted">{p.excerpt}</p>
                  <div className="flex flex-wrap items-center gap-2 pt-1">
                    <Why p={p} />
                    <span className="ml-auto">
                      <Correct />
                    </span>
                  </div>
                </div>
              </li>
            ),
          )}
        </ol>
      </div>
    </div>
  )
}

/* B: Rassegna. The five as a front page: the first, the one most worth your time, large with its reason as a kicker
   above the title ("NE PARLANO 5 DELLE TUE FONTI"); the other four in a grid of two on a computer, one under the other
   on a phone. Under them, "Come li ho scelti" in three sentences, not a link. More of a newspaper; read ones fade. */
function FrontPage() {
  const [lead, ...rest] = picks.slice(2).concat(picks.slice(0, 2))
  return (
    <div className="min-h-dvh bg-canvas">
      <div className="mx-auto flex max-w-[60rem] flex-col gap-6 px-4 pt-4 pb-16 lg:px-8 lg:pt-10">
        <header className="flex items-end gap-3 border-b-2 border-strong pb-3">
          <Menu />
          <div className="flex flex-col">
            <p className="text-meta text-muted">Sabato 21 dicembre · {total} minuti</p>
            <h1 className="font-serif text-[2rem] leading-none text-strong lg:text-[2.75rem]">I tuoi 5</h1>
          </div>
          <span className="ml-auto pb-1">
            <Progress />
          </span>
        </header>
        <article className="flex flex-col gap-3">
          <p className="flex items-center gap-1.5 text-hint font-semibold tracking-wide text-accent uppercase">
            <Icon name={lead.icon} size="xs" />
            {lead.why}
          </p>
          <h2 className="font-serif text-[1.75rem] leading-[1.15] text-strong lg:text-[2.25rem]">{lead.title}</h2>
          <p className="max-w-[40rem] text-[1.0625rem] leading-relaxed text-default">{lead.excerpt}</p>
          <span className="flex items-center gap-2 text-meta text-muted">
            <Dot hue={lead.hue} />
            {lead.source} · {lead.minutes} min
            <span className="ml-auto">
              <Correct />
            </span>
          </span>
        </article>
        <div className="grid gap-x-8 gap-y-5 border-t border-default pt-5 lg:grid-cols-2">
          {rest.map((p) => (
            <article key={p.title} className="flex flex-col gap-1.5">
              <p
                className={`flex items-center gap-1.5 text-hint font-semibold tracking-wide uppercase ${p.done ? 'text-muted' : 'text-accent'}`}
              >
                <Icon name={p.done ? 'check' : p.icon} size="xs" />
                {p.done ? 'Letto' : p.why}
              </p>
              <h3 className={`font-serif text-[1.25rem] leading-[1.25] ${p.done ? 'text-muted' : 'text-strong'}`}>
                {p.title}
              </h3>
              <span className="flex items-center gap-2 text-meta text-muted">
                <Dot hue={p.hue} />
                {p.source} · {p.minutes} min
              </span>
            </article>
          ))}
        </div>
        <section aria-labelledby="how" className="flex flex-col gap-2 rounded-card bg-sunken p-4 lg:p-5">
          <h2 id="how" className="text-body font-semibold text-strong">
            Come li ho scelti
          </h2>
          <p className="text-meta text-muted">
            Tra i 214 articoli non letti degli ultimi tre giorni, ho messo prima quelli di cui parlano più fonti, quelli
            che riprendono qualcosa che hai conservato e quelli delle fonti che apri di più; al massimo due dalla stessa
            fonte. I pollici su e giù mi correggono per domani.
          </p>
          <div className="flex gap-2">
            <Button size="sm">Scegli di nuovo</Button>
            <Button variant="ghost" size="sm">
              Cambia come scelgo
            </Button>
          </div>
        </section>
      </div>
    </div>
  )
}

/* C: Uno alla volta. One article fills the screen, with "Perché te lo propongo" in a box under it; you read it, put it
   off or skip it, and the next one comes. Five dots say where you are. Nothing else on screen: it is the calmest, and
   it is the "hai finito?" moment made literal. The rest of the list is one tap away, not in view. */
function OneAtATime() {
  const p = picks[2]
  return (
    <div className="flex min-h-dvh flex-col bg-canvas">
      <header className="flex items-center gap-3 px-4 pt-4 lg:px-8 lg:pt-6">
        <Menu />
        <span className="text-meta font-medium text-default">I tuoi 5</span>
        <span className="flex gap-1.5" role="img" aria-label="3 di 5">
          {picks.map((x, i) => (
            <span
              key={i}
              className={`size-2 rounded-full ${i === 2 ? 'bg-accent' : x.done ? 'bg-accent/40' : 'bg-sunken'}`}
            />
          ))}
        </span>
        <span className="text-meta text-muted">3 di 5</span>
        <Button variant="ghost" size="sm" className="ml-auto">
          Tutta la lista
        </Button>
      </header>
      <main className="mx-auto flex w-full max-w-[38rem] flex-1 flex-col justify-center gap-5 px-5 py-10">
        <span className="flex items-center gap-2 text-meta text-muted">
          <Dot hue={p.hue} />
          <span className="text-default">{p.source}</span> · {p.minutes} min
        </span>
        <h1 className="font-serif text-[1.875rem] leading-[1.15] text-strong lg:text-[2.5rem]">{p.title}</h1>
        <p className="text-[1.0625rem] leading-relaxed text-default">{p.excerpt}</p>
        <aside className="flex gap-3 rounded-card bg-accent-soft p-4">
          <Icon name={p.icon} size="sm" className="mt-0.5 shrink-0 text-accent" />
          <div className="flex flex-col gap-0.5">
            <p className="text-meta font-semibold text-strong">Perché te lo propongo</p>
            <p className="text-meta text-default">
              Di Quanta Magazine hai aperto 9 articoli su 10 nell’ultimo mese. Oggi ne ha scritto uno solo.
            </p>
          </div>
        </aside>
        <div className="flex flex-wrap items-center gap-2 pt-2">
          <Button variant="primary">
            <Icon name="book-open" size="sm" />
            Leggi
          </Button>
          <Button>
            <Icon name="clock" size="sm" />
            Più tardi
          </Button>
          <Button variant="ghost">Salta</Button>
          <span className="ml-auto">
            <Correct />
          </span>
        </div>
      </main>
    </div>
  )
}

/* Come scelgo: the page each proposal links to, in Settings › I tuoi 5. It shows the signals as they weigh today, in
   words and as bars you can move (more weight to what your sources agree on, less to what is new), the sources you
   gave more or less room, what your thumbs taught it lately, and the prompt for the AI, with an example. Every part
   says what it does. */
function HowIChoose() {
  const signals: [IconName, string, string, number][] = [
    ['newspaper', 'Ne parlano più fonti', 'Una notizia ripresa da molte delle tue fonti', 0.8],
    ['library', 'Riprende ciò che conservi', 'Un articolo vicino a qualcosa nella tua memoria', 0.7],
    ['heart', 'Fonti che leggi di più', 'Quanto apri di una fonte nell’ultimo mese', 0.6],
    ['layers', 'Le tue regole', 'Gli articoli che una regola mette in una raccolta', 0.5],
    ['clock', 'Più recenti', 'Gli ultimi tre giorni, i più nuovi prima', 0.3],
  ]
  return (
    <div className="min-h-dvh bg-canvas">
      <div className="mx-auto flex max-w-[44rem] flex-col gap-8 px-4 pt-4 pb-16 lg:px-8 lg:pt-10">
        <header className="flex flex-col gap-2">
          <div className="flex items-center gap-2">
            <Menu />
            <h1 className="text-h1 text-strong">Come scelgo i tuoi 5</h1>
          </div>
          <p className="text-body text-muted">
            Ogni mattina guardo gli articoli non letti degli ultimi tre giorni e ne scelgo cinque, al massimo due dalla
            stessa fonte. Gli altri restano nella lista. Qui vedi cosa conta e puoi cambiarlo.
          </p>
        </header>
        <section aria-labelledby="signals" className="flex flex-col gap-3">
          <h2 id="signals" className="text-h3 text-strong">
            Cosa conta
          </h2>
          <ul className="flex flex-col divide-y [&>*]:border-default rounded-card border border-default bg-surface">
            {signals.map(([icon, name, hint, w]) => (
              <li key={name} className="flex items-center gap-3 px-4 py-3">
                <span className="grid size-8 shrink-0 place-items-center rounded-full bg-accent-soft text-accent">
                  <Icon name={icon} size="sm" />
                </span>
                <span className="flex min-w-0 flex-1 flex-col">
                  <span className="text-body text-strong">{name}</span>
                  <span className="text-meta text-muted">{hint}</span>
                </span>
                <input
                  type="range"
                  aria-label={`Peso di ${name}`}
                  defaultValue={w * 100}
                  className="w-24 accent-accent lg:w-36"
                />
              </li>
            ))}
          </ul>
        </section>
        <section aria-labelledby="learned" className="flex flex-col gap-3">
          <h2 id="learned" className="text-h3 text-strong">
            Cosa ho imparato da te
          </h2>
          <p className="text-meta text-muted">
            I pollici su e giù negli ultimi 30 giorni: 14 «più come questo», 9 «meno». Ne ho tratto queste preferenze.
          </p>
          <div className="flex flex-wrap gap-2">
            {[
              ['Quanta Magazine', '+2', 'green'],
              ['The Go Blog', '+1', 'green'],
              ['Hacker News', '−1', 'red'],
              ['Reuters World', '−2', 'red'],
            ].map(([n, v, tone]) => (
              <span
                key={n}
                className={`inline-flex items-center gap-1.5 rounded-full px-3 py-1 text-meta ${tone === 'green' ? 'bg-success-soft text-on-success-soft' : 'bg-danger-soft text-on-danger-soft'}`}
              >
                {n}
                <span className="font-semibold tabular-nums">{v}</span>
              </span>
            ))}
          </div>
        </section>
        <section aria-labelledby="prompt" className="flex flex-col gap-3">
          <h2 id="prompt" className="text-h3 text-strong">
            Con l’AI: dimmi tu cosa cerchi
          </h2>
          <p className="text-meta text-muted">
            Se hai configurato un’AI, legge i 40 candidati migliori e sceglie seguendo quello che scrivi qui, spiegando
            il perché di ognuno. Senza, scelgo con i segnali qui sopra.
          </p>
          <textarea
            aria-label="Cosa cerchi"
            rows={3}
            defaultValue="Database e software fatto bene, scienza spiegata, poca politica interna. Niente startup che raccolgono fondi."
            className="w-full resize-none rounded-card border border-default bg-surface px-3 py-2 text-body text-default"
          />
          <div className="flex gap-2">
            <Button variant="primary" size="sm">
              Salva
            </Button>
            <Button variant="ghost" size="sm">
              <Icon name="sparkles" size="sm" />
              Riscrivilo dalle mie correzioni
            </Button>
          </div>
        </section>
      </div>
    </div>
  )
}

/* D: Il mattino, più avanti (recommended now). A, with every choice opened up. The head says what happened overnight
   in one sentence ("214 articoli nuovi da 61 fonti; ne ho scelti 5, circa 38 minuti"). Each article has "Perché?":
   open, it shows the signals that chose it as bars with their weight, in words, and what a thumb would change
   ("Meno come questo: Il Post scende un po’ e questo articolo lascia il posto al sesto"). The sixth, the one that
   would come next, waits in grey under the fifth, so the choice is never a black box. */
function MorningFurther() {
  const open = picks[2]
  const parts: [IconName, string, number][] = [
    ['heart', 'Di Quanta Magazine apri 9 articoli su 10', 6],
    ['clock', 'Uscito stamattina', 2],
    ['newspaper', 'Ne parla solo lei', 0],
  ]
  return (
    <div className="min-h-dvh bg-canvas">
      <div className="mx-auto flex max-w-[42rem] flex-col gap-6 px-4 pt-4 pb-16 lg:px-8 lg:pt-10">
        <header className="flex flex-col gap-3">
          <div className="flex items-center gap-2">
            <Menu />
            <p className="text-meta font-medium tracking-wide text-muted uppercase">Sabato 21 dicembre</p>
          </div>
          <h1 className="font-serif text-[2rem] leading-[1.1] tracking-[-0.015em] text-strong lg:text-[2.5rem]">
            I tuoi 5 di oggi
          </h1>
          <p className="text-body text-default">
            Da ieri sera sono arrivati <b>214 articoli</b> da 61 fonti. Ne ho scelti 5, circa <b>{total} minuti</b>: due
            notizie di cui parlano tutti, uno che riprende qualcosa che hai conservato, e due dalle fonti che ami.
          </p>
          <div className="flex flex-wrap items-center gap-3 text-meta text-muted">
            <Progress />
            <span>{done} di 5</span>
            <a href="#" className="ml-auto text-accent">
              Come scelgo
            </a>
          </div>
        </header>
        <ol className="flex flex-col gap-3">
          {picks.map((p, i) =>
            p.done ? (
              <li key={p.title} className="flex items-center gap-3 rounded-card px-4 py-2 text-meta text-muted">
                <span className="grid size-6 place-items-center rounded-full bg-success-soft text-on-success-soft">
                  <Icon name="check" size="xs" />
                </span>
                <span className="truncate">{p.title}</span>
              </li>
            ) : (
              <li key={p.title} className="flex gap-4 rounded-card border border-default bg-surface p-4 lg:p-5">
                <span className="font-serif text-[2rem] leading-none text-faint tabular-nums">{i + 1}</span>
                <div className="flex min-w-0 flex-1 flex-col gap-2">
                  <span className="flex items-center gap-2 text-meta text-muted">
                    <Dot hue={p.hue} />
                    <span className="text-default">{p.source}</span>
                    <span aria-hidden="true">·</span>
                    {p.minutes} min
                  </span>
                  <h2 className="text-[1.1875rem] leading-[1.3] font-semibold text-strong">{p.title}</h2>
                  {p !== open && <p className="line-clamp-2 text-body text-muted">{p.excerpt}</p>}
                  <div className="flex flex-wrap items-center gap-2 pt-1">
                    <Why p={p} />
                    <button type="button" aria-expanded={p === open} className="text-meta text-accent">
                      Perché?
                    </button>
                    <span className="ml-auto">
                      <Correct />
                    </span>
                  </div>
                  {p === open && (
                    <div className="mt-1 flex flex-col gap-3 rounded-card bg-sunken p-3">
                      <ul className="flex flex-col gap-2">
                        {parts.map(([icon, text, w]) => (
                          <li key={text} className="flex items-center gap-2 text-meta text-default">
                            <Icon name={icon} size="xs" className="shrink-0 text-muted" />
                            <span className="min-w-0 flex-1">{text}</span>
                            <span className="h-1.5 w-20 overflow-hidden rounded-full bg-surface">
                              <span
                                className="block h-full rounded-full bg-accent"
                                style={{ width: `${(w / 6) * 100}%` }}
                              />
                            </span>
                          </li>
                        ))}
                      </ul>
                      <p className="text-meta text-muted">
                        <b className="text-default">Meno come questo</b>: Quanta Magazine scende un po’ nelle prossime
                        scelte e al suo posto arriva il sesto. <b className="text-default">Più come questo</b>: più
                        matematica e scienza spiegata.
                      </p>
                    </div>
                  )}
                </div>
              </li>
            ),
          )}
          <li className="flex items-center gap-4 rounded-card border border-dashed border-default px-4 py-3 text-meta text-muted">
            <span className="font-serif text-[1.5rem] leading-none text-faint">6</span>
            <span className="min-w-0 flex-1">
              Il sesto, se ne scarti uno:{' '}
              <span className="text-default">Come funziona il nuovo sistema di allerta meteo</span>
            </span>
          </li>
        </ol>
      </div>
    </div>
  )
}

/* Fine: after the fifth, the day ends with a small summary instead of a bare question: what you read and kept, the
   time it took, what Read learned from your thumbs, and what will happen tomorrow. "Altri 5" and "Basta per oggi" stay;
   the rest of the list is still one tap away. */
function End() {
  return (
    <div className="grid min-h-dvh place-items-center bg-canvas px-4 py-10">
      <section aria-label="Hai finito" className="flex w-full max-w-[32rem] flex-col items-center gap-5 text-center">
        <span className="grid size-14 place-items-center rounded-full bg-success-soft text-on-success-soft">
          <Icon name="check" size="lg" />
        </span>
        <h1 className="font-serif text-[1.875rem] leading-tight text-strong">Fatto per oggi</h1>
        <dl className="grid w-full grid-cols-3 gap-2">
          {[
            ['5', 'letti'],
            ['34', 'minuti'],
            ['2', 'conservati'],
          ].map(([v, k]) => (
            <div key={k} className="flex flex-col rounded-card bg-surface p-3">
              <dt className="order-2 text-meta text-muted">{k}</dt>
              <dd className="text-h1 text-strong tabular-nums">{v}</dd>
            </div>
          ))}
        </dl>
        <div className="flex w-full flex-col gap-2 rounded-card border border-default bg-surface p-4 text-left text-meta text-default">
          <p className="flex items-start gap-2">
            <Icon name="thumbs-up" size="sm" className="mt-0.5 shrink-0 text-muted" />
            Ho capito che ti interessa la matematica spiegata: domani Quanta Magazine avrà un po’ più spazio.
          </p>
          <p className="flex items-start gap-2">
            <Icon name="library" size="sm" className="mt-0.5 shrink-0 text-muted" />
            «Leggere meno, ricordare di più» è nella tua memoria, sotto Studio.
          </p>
          <p className="flex items-start gap-2">
            <Icon name="clock" size="sm" className="mt-0.5 shrink-0 text-muted" />I prossimi 5 domattina. Gli altri 209
            restano in Da leggere.
          </p>
        </div>
        <div className="flex gap-2">
          <Button>Basta per oggi</Button>
          <Button variant="primary">Altri 5</Button>
        </div>
      </section>
    </div>
  )
}

export const A_Il_mattino: StoryObj = { name: 'A · Il mattino', render: () => <Morning /> }
export const B_Rassegna: StoryObj = { name: 'B · Rassegna', render: () => <FrontPage /> }
export const C_Uno_alla_volta: StoryObj = { name: 'C · Uno alla volta', render: () => <OneAtATime /> }
export const Come_scelgo: StoryObj = { name: 'Come scelgo', render: () => <HowIChoose /> }
export const D_Il_mattino_piu_avanti: StoryObj = {
  name: 'D · Il mattino, più avanti',
  render: () => <MorningFurther />,
}
export const Fine_della_giornata: StoryObj = { name: 'Fine della giornata', render: () => <End /> }
