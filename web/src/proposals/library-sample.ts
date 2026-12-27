import { useMemo, useState } from 'react'

// The articles of Proposals/library and what a person did with them: enough to touch every state an article can be in,
// with an empty library, a small one and one of a year. The time stands still, on a Sunday morning.

export const NOW = new Date(2026, 11, 27, 11, 0)

/** Where an article is: one place and one only. Kept and in a collection are marks on top of it. */
export type Status = 'new' | 'later' | 'started' | 'read' | 'skipped'
/** What a person did, which is what they remember: "I put it off on Wednesday". */
export type Act = 'opened' | 'read' | 'later' | 'kept' | 'skipped' | 'back'
export type Article = {
  id: number
  title: string
  source: string
  minutes: number
  status: Status
  /** Hours since it arrived. */
  arrived: number
  /** The place in the memory it is kept in. */
  kept?: string
  collections: string[]
  /** How far a person got, from 0 to 1. */
  progress?: number
}
export type Event = { id: number; act: Act; ago: number }
export type Size = 'vuota' | 'pochi' | 'tanti'

type Row = [
  title: string,
  source: string,
  minutes: number,
  status: Status,
  arrived: number,
  acts: [Act, number][],
  more?: Partial<Article>,
]

/** A route of the person, kept as a collection in its order. */
export const wasRoute = 'Le cose semplici durano?'

const rows: Row[] = [
  ['Perché i ponti romani sono ancora in piedi', 'Il Post', 9, 'started', 20, [['opened', 1]], { progress: 0.4 }],
  ['Il giornale di carta che si stampa in cucina', 'Internazionale', 7, 'new', 5, []],
  [
    'Una settimana senza notifiche',
    'Doppiozero',
    6,
    'read',
    26,
    [
      ['opened', 2],
      ['read', 2],
    ],
  ],
  ['La biblioteca che presta attrezzi', 'Il Post', 5, 'later', 30, [['later', 3]]],
  [
    'SQLite, vent’anni dopo',
    'Quanta Magazine',
    14,
    'read',
    60,
    [
      ['opened', 14],
      ['read', 13],
      ['kept', 13],
    ],
    { kept: 'Tecnica', collections: [wasRoute] },
  ],
  [
    'Come si restaura un affresco strappato',
    'Doppiozero',
    11,
    'read',
    70,
    [
      ['opened', 15],
      ['read', 15],
    ],
  ],
  ['Il pane di segale di Castelvecchio', 'Dissapore', 4, 'skipped', 40, [['skipped', 16]]],
  [
    'Le mappe sbagliate che hanno cambiato i confini',
    'Il Post',
    12,
    'started',
    80,
    [['opened', 17]],
    { progress: 0.7 },
  ],
  [
    'Il mestiere di chi ripara fari',
    'Internazionale',
    10,
    'read',
    110,
    [
      ['later', 88],
      ['opened', 63],
      ['read', 62],
    ],
  ],
  [
    'Un orto sul tetto della stazione',
    'Dissapore',
    5,
    'read',
    100,
    [
      ['opened', 64],
      ['read', 64],
    ],
  ],
  [
    'Perché il codice vecchio non muore',
    'Quanta Magazine',
    16,
    'read',
    120,
    [
      ['opened', 86],
      ['read', 86],
      ['kept', 85],
    ],
    { kept: 'Tecnica', collections: [wasRoute] },
  ],
  [
    'Il suono delle città di notte',
    'Doppiozero',
    8,
    'read',
    130,
    [
      ['opened', 87],
      ['read', 87],
    ],
  ],
  ['Lettere da un faro della Bretagna', 'Internazionale', 18, 'later', 150, [['later', 88]]],
  [
    'La sedia più copiata del mondo',
    'Domus',
    7,
    'read',
    160,
    [
      ['opened', 111],
      ['read', 110],
      ['kept', 110],
    ],
    { kept: 'Design', collections: [wasRoute] },
  ],
  [
    'Tre modi di fare una lista',
    'Doppiozero',
    5,
    'read',
    170,
    [
      ['opened', 112],
      ['read', 112],
    ],
  ],
  [
    'Chi ha inventato il segnalibro',
    'Il Post',
    3,
    'read',
    190,
    [
      ['opened', 136],
      ['read', 136],
    ],
  ],
  [
    'Il fiume che cambia letto ogni secolo',
    'Quanta Magazine',
    13,
    'later',
    200,
    [
      ['opened', 137],
      ['later', 136],
    ],
    { progress: 0.2 },
  ],
  [
    'Una lingua con quaranta parole per la neve',
    'Internazionale',
    9,
    'read',
    240,
    [
      ['opened', 184],
      ['read', 183],
      ['kept', 183],
    ],
    { kept: 'Lingue' },
  ],
  ['Cucinare con l’acqua di mare', 'Dissapore', 6, 'new', 9, []],
  ['Il colore che non si riesce a fotografare', 'Domus', 8, 'new', 12, []],
  ['Dove finiscono i satelliti', 'Quanta Magazine', 11, 'new', 21, []],
]

const subjects = [
  'Il museo',
  'La strada',
  'Il mercato',
  'La fabbrica',
  'Il teatro',
  'La scuola',
  'Il porto',
  'La valle',
  'Il treno',
  'La foresta',
]
const turns = [
  'che nessuno visita',
  'dopo la piena',
  'visto da chi ci lavora',
  'e i suoi archivi',
  'in dieci fotografie',
  'raccontato dai bambini',
  'che riapre',
  'di cent’anni fa',
  'senza corrente',
  'tradotto male',
  'e la sua ombra',
  'a mezzanotte',
]
const names = ['Il Post', 'Internazionale', 'Doppiozero', 'Quanta Magazine', 'Dissapore', 'Domus']
const shelves = ['Tecnica', 'Design', 'Lingue']

/** A year of reading, always the same. */
function year(): Row[] {
  return Array.from({ length: subjects.length * turns.length * 3 }, (_, i): Row => {
    const ago = 210 + i * 24
    const status: Status =
      i % 9 === 4 ? 'later' : i % 11 === 6 ? 'started' : i % 7 === 3 ? 'skipped' : i % 5 === 2 ? 'new' : 'read'
    const kept = status === 'read' && i % 6 === 0 ? shelves[i % 3] : undefined
    const acts: [Act, number][] =
      status === 'new'
        ? []
        : status === 'later'
          ? [['later', ago]]
          : status === 'skipped'
            ? [['skipped', ago]]
            : [
                ['opened', ago],
                ...(status === 'read' ? ([['read', ago]] as [Act, number][]) : []),
                ...(kept ? ([['kept', ago]] as [Act, number][]) : []),
              ]
    const part = Math.floor(i / 120)
    return [
      `${subjects[i % 10]} ${turns[Math.floor(i / 10) % 12]}${part ? `, parte ${part + 1}` : ''}`,
      names[(i * 5 + part) % 6],
      3 + ((i * 7) % 17),
      status,
      ago + 20,
      acts,
      { kept, progress: status === 'started' ? 0.3 : undefined },
    ]
  })
}

function sample(size: Size): { articles: Article[]; events: Event[] } {
  const all = size === 'tanti' ? [...rows, ...year()] : size === 'pochi' ? rows : rows.filter((r) => r[3] === 'new')
  return {
    articles: all.map(([title, source, minutes, status, arrived, , more], i) => ({
      id: i + 1,
      title,
      source,
      minutes,
      status,
      arrived,
      collections: [],
      ...more,
    })),
    events: all.flatMap((r, i) => r[5].map(([act, ago]) => ({ id: i + 1, act, ago }))),
  }
}

/** The library while it is touched: what each action changes, what is said of it, and taking it back. */
export function useLibrary(size: Size) {
  const first = useMemo(() => sample(size), [size])
  const [state, setState] = useState(first)
  const [said, setSaid] = useState<{ text: string; before: typeof first } | null>(null)

  const last = useMemo(() => {
    const seen = new Map<number, number>()
    for (const e of state.events) seen.set(e.id, Math.min(seen.get(e.id) ?? Infinity, e.ago))
    return seen
  }, [state.events])

  function change(id: number, to: Partial<Article>, act?: Act, text?: string) {
    setState((s) => ({
      articles: s.articles.map((a) => (a.id === id ? { ...a, ...to } : a)),
      events: act ? [...s.events, { id, act, ago: 0 }] : s.events,
    }))
    setSaid(text ? { text, before: state } : null)
  }
  return {
    ...state,
    /** Hours since the person last did something with it; undefined when they never did. */
    touched: (a: Article) => last.get(a.id),
    /** Hours since it was read or skipped: opening it again does not change that. */
    done: (a: Article) =>
      state.events.reduce<number | undefined>(
        (at, e) => (e.id === a.id && e.act === a.status ? Math.min(at ?? Infinity, e.ago) : at),
        undefined,
      ),
    change,
    said: said?.text,
    hush: () => setSaid(null),
    undo: () => {
      if (said) setState(said.before)
      setSaid(null)
    },
  }
}
export type Library = ReturnType<typeof useLibrary>

/** The day some hours ago, as a number that grows going back: 0 is today. */
export function dayOf(ago: number): number {
  const then = new Date(NOW.getTime() - ago * 3_600_000)
  return Math.round(
    (new Date(2026, 11, 27).getTime() - new Date(then.getFullYear(), then.getMonth(), then.getDate()).getTime()) /
      86_400_000,
  )
}
export function dateOf(day: number): Date {
  return new Date(2026, 11, 27 - day)
}
export function dayName(day: number): string {
  if (day === 0) return 'Oggi'
  if (day === 1) return 'Ieri'
  const d = dateOf(day)
  const name = d.toLocaleDateString('it', {
    weekday: 'long',
    day: 'numeric',
    month: 'long',
    year: d.getFullYear() === 2026 ? undefined : 'numeric',
  })
  return name[0].toUpperCase() + name.slice(1)
}

export const text = [
  'La prima cosa che si nota è il silenzio. Poi, dopo qualche minuto, ci si accorge che non è silenzio: è un rumore basso e continuo, di quelli che si sentono solo quando smettono.',
  'Chi lavora qui lo sa da sempre. «All’inizio cercavamo di farlo durare», racconta una delle persone che se ne occupa da più tempo. «Poi abbiamo capito che bastava non rovinarlo».',
  'La differenza sembra piccola, ma cambia tutto. Fare durare qualcosa vuol dire aggiungere: un rinforzo, una vernice, una regola. Non rovinarlo vuol dire togliere, e fermarsi prima.',
  'Negli archivi ci sono i disegni di quattro progetti diversi, tutti scartati. Il quinto, quello costruito, sta in un foglio solo. Sul retro qualcuno ha scritto a matita: «Così si può riparare».',
  'È una frase che torna spesso, in questo mestiere. Una cosa che si può riparare invecchia insieme a chi la usa. Una che non si può riparare, a un certo punto, semplicemente si butta.',
  'Non è nostalgia. I materiali di oggi sono migliori, e nessuno rimpiange quelli di ieri. Quello che si è perso è l’abitudine a immaginare la mano di chi verrà dopo.',
  'Per questo ogni primavera si apre, si guarda, si annota. Il registro ha più di novant’anni e quasi tutte le righe dicono la stessa cosa: niente da segnalare.',
  'Quasi tutte. Ogni tanto una riga è più lunga, e racconta un tentativo. Molti non hanno funzionato. Sono quelli che si rileggono più volentieri.',
  'Prima di uscire si chiude la porta, che è l’unica parte nuova. L’hanno cambiata due anni fa. Quella vecchia è appoggiata al muro, pronta, nel caso servisse un pezzo.',
]
