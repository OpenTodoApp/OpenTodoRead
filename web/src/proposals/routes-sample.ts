// The sample of Proposals/routes: a small memory written by hand, and a large one made up from parts (4,160 articles,
// 30 routes, one of 80 stops) to see that the design holds with a memory of years.
import type { Hue } from '../ui'

const TOPICS = ['simple', 'repair', 'food', 'france', 'history', 'nature', 'tech', 'craft', 'slow', 'learn'] as const
type Topic = (typeof TOPICS)[number]
type Vec = Partial<Record<Topic, number>>
/** A kept article; quote is what the person highlighted, when they did. */
export type Kept = { id: string; title: string; source: string; quote?: string; v: number[] }
/** A stop is a kept article or, with no article, a thought. */
export type Stop = { id: number; kept?: Kept; bond?: Bond; text: string }
export type Bond = 'supports' | 'deepens' | 'contradicts'
export type Route = { id: number; hue: Hue; title: string; stops: Stop[] }
export type Memory = { kept: Kept[]; routes: Route[] }

const vec = (v: Vec) => {
  const all = TOPICS.map((t) => v[t] ?? 0)
  const size = Math.hypot(...all) || 1
  return all.map((n) => n / size)
}
export const close = (a: number[], b: number[]) => a.reduce((n, x, i) => n + x * b[i], 0)

let ids = 1
export const stop = (kept?: Kept, text = '', bond?: Bond): Stop => ({ id: ids++, kept, text, bond })
export const newId = () => ids++

const K = (id: string, source: string, title: string, quote: string, v: Vec): Kept => ({
  id,
  source,
  title,
  quote,
  v: vec(v),
})
const written: Kept[] = [
  K(
    'sqlite',
    'Field Notes',
    'Perché SQLite basta per la maggior parte delle app',
    'La complessità che togli è quella che non devi più sorvegliare.',
    { tech: 3, simple: 3 },
  ),
  K(
    'ponti',
    'Pietre',
    'I ponti romani che portano ancora i camion',
    'Nessuno li progettò per durare duemila anni. Non avevano pezzi che si potessero rompere.',
    { history: 3, simple: 2, slow: 1 },
  ),
  K(
    'motore',
    'Officina',
    'Il motore del 1962 che i meccanici non vogliono cambiare',
    'Ogni vite si raggiunge con una mano sola.',
    { repair: 3, craft: 2, tech: 1, simple: 1 },
  ),
  K(
    'monolite',
    'Changelog',
    'Quando il monolite non basta più',
    'Per quattro anni la semplicità ci ha fatto correre. Il quinto è stata il muro.',
    { tech: 3, simple: 2 },
  ),
  K(
    'foreste',
    'Radici',
    'Le foreste miste resistono meglio al caldo',
    'Quello che sembrava disordine era la riserva.',
    { nature: 3, repair: 1, slow: 1 },
  ),
  K(
    'citta',
    'Pietre',
    'Perché le città medievali si riparano meglio',
    'Una strada storta si aggiusta un sasso alla volta.',
    { history: 3, repair: 3 },
  ),
  K(
    'burro',
    'Tegami',
    'Il burro bianco, spiegato da chi lo sbaglia',
    'La salsa non impazzisce per il calore, ma per la fretta.',
    { food: 3, france: 3, slow: 1 },
  ),
  K(
    'brodo',
    'Tegami',
    'Un fondo bruno in due giorni',
    'Il primo giorno non succede niente. È il giorno più importante.',
    { food: 3, france: 2, slow: 3 },
  ),
  K(
    'coltelli',
    'Lame',
    'Imparare a tagliare una cipolla, per un mese',
    'Quando la mano smette di pensare al coltello, comincia a pensare alla cipolla.',
    { food: 2, craft: 3, learn: 3, france: 1 },
  ),
  K('formaggio', 'Alpeggi', 'La cantina dove il Comté aspetta tre anni', 'L’affinatore batte la forma e ascolta.', {
    food: 2,
    france: 2,
    slow: 3,
    craft: 2,
  }),
  K(
    'mercato',
    'Quartiere',
    'Il mercato di Lione alle cinque di mattina',
    'Gli chef non chiedono cosa c’è. Chiedono cosa è arrivato male.',
    { food: 3, france: 3 },
  ),
  K('liutaio', 'Bottega', 'Il liutaio che impara dai violini rotti', 'Un violino intero non ti dice niente.', {
    craft: 3,
    repair: 3,
    learn: 2,
  }),
  K(
    'apprendista',
    'Bottega',
    'Perché gli apprendisti spazzavano il pavimento',
    'Dal pavimento si vede tutto quello che cade.',
    { learn: 3, craft: 2, history: 1 },
  ),
  K(
    'ghiacciai',
    'Radici',
    'Leggere un ghiacciaio come un diario',
    'Ogni strato è un inverno che qualcuno ha dimenticato.',
    { nature: 3, slow: 3, history: 1 },
  ),
  K(
    'orologio',
    'Field Notes',
    'L’orologio che batte una volta l’anno',
    'Hanno dovuto chiedersi chi lo avrebbe caricato fra mille anni.',
    { slow: 3, craft: 2, tech: 2 },
  ),
  K('semi', 'Radici', 'I semi che aspettano trent’anni il fuoco', 'La pazienza, per una pianta, è una strategia.', {
    nature: 3,
    slow: 3,
  }),
  K(
    'tempio',
    'Pietre',
    'Il tempio che ricostruiscono da capo ogni vent’anni',
    'Non conservano l’edificio. Conservano chi sa costruirlo.',
    { history: 2, craft: 3, learn: 2, repair: 2, slow: 2 },
  ),
  K(
    'errori',
    'Quaderni',
    'Si impara di più quando si sbaglia una volta su sei',
    'Se riesce sempre, stai ripetendo. Se non riesce mai, stai indovinando.',
    { learn: 3 },
  ),
  K('bistrot', 'Quartiere', 'Come nacque il menù fisso', 'Prima c’era la libertà di non pensarci.', {
    food: 2,
    france: 3,
    history: 2,
    simple: 1,
  }),
  K('unix', 'Changelog', 'Piccoli programmi che si parlano', 'Fai una cosa sola, e lascia una porta aperta.', {
    tech: 3,
    simple: 3,
    craft: 1,
  }),
  K(
    'micelio',
    'Radici',
    'La rete sotto il bosco',
    'Gli alberi più vecchi danno zucchero a piante che non vedranno crescere.',
    { nature: 3, learn: 1 },
  ),
  K(
    'calligrafia',
    'Bottega',
    'Mille volte la stessa lettera',
    'Alla centesima la scrivi bene. Alla millesima la scrivi tu.',
    { craft: 3, learn: 3, slow: 1 },
  ),
]
const by = (id: string) => written.find((k) => k.id === id)!

export const small = (): Memory => ({
  kept: written,
  routes: [
    {
      id: newId(),
      hue: 'orange',
      title: 'Le cose semplici durano di più?',
      stops: [
        stop(by('sqlite')),
        stop(undefined, 'Sì: meno parti, meno guasti.'),
        stop(by('ponti'), 'Dura chi non ha giunti.', 'supports'),
        stop(by('monolite'), 'Semplice da avviare non vuol dire semplice da far crescere.', 'contradicts'),
        stop(by('motore'), '', 'deepens'),
        stop(undefined, 'Dura ciò che è facile da riparare, non ciò che ha meno parti.'),
      ],
    },
    {
      id: newId(),
      hue: 'violet',
      title: 'Imparare con le mani',
      stops: [stop(by('apprendista')), stop(by('coltelli'), '', 'supports'), stop(by('liutaio')), stop(by('motore'))],
    },
    {
      id: newId(),
      hue: 'blue',
      title: 'La pazienza in cucina',
      stops: [stop(by('brodo')), stop(by('coltelli')), stop(by('formaggio'), 'Aspettare è un ingrediente.')],
    },
  ],
})

/* ---- the large one ---- */

const subjects: Record<Topic, [source: string, names: string]> = {
  simple: [
    'Essenziale',
    'Le case piccole|Gli oggetti senza schermo|Le regole brevi|I menù di tre piatti|Le stanze vuote|I giochi con poche carte|I taccuini a righe|Le biciclette a una marcia|Le ricette di tre righe|I contratti di una pagina|Le lampade senza interruttore|Gli armadi mezzi vuoti|Le frasi corte|I piani di emergenza|Le chiavi inglesi|Le mappe senza nomi',
  ],
  repair: [
    'Officina',
    'Le lavatrici degli anni Ottanta|I telefoni che si aprono|Le scarpe risuolate|I tetti di ardesia|Le radio a valvole|I caffè delle riparazioni|I motori diesel|Le giacche rammendate|I ponti di ferro|Le biciclette da corsa|Gli orologi da polso|Le barche di legno|I trattori sovietici|Le porcellane incollate|I pianoforti scordati|Le strade di porfido',
  ],
  food: [
    'Tegami',
    'Il pane a lievito naturale|La pasta ripiena|I fagioli secchi|Le conserve di pomodoro|Il riso saltato|Le zuppe del lunedì|Il caffè della moka|Le acciughe sotto sale|I dolci al cucchiaio|Il tonno in scatola|Le erbe amare|Il fritto fatto in casa|La polenta|Gli agrumi d’inverno|Il pesce povero|Le uova',
  ],
  france: [
    'Quartiere',
    'Le brasserie di Parigi|I formaggi a crosta lavata|La cucina francese di campagna|I vini della Loira|Le boulangerie di provincia|La cucina francese dopo Escoffier|I mercati di Lione|Le salse madri|Il pot-au-feu|Le crêpe bretoni|La cassoulet|I bistrot di quartiere|Il burro di Normandia|La pasticceria francese|Le ostriche di Cancale|La bouillabaisse',
  ],
  history: [
    'Pietre',
    'Gli acquedotti romani|Le mura di Lucca|I monasteri benedettini|Le poste dei Tasso|Le navi vichinghe|I catasti napoleonici|Le fiere medievali|I fari dell’Atlantico|Le biblioteche perdute|I cantieri delle cattedrali|Le strade consolari|I mulini ad acqua|Gli archivi di stato|Le città ideali|I trattati di pace|Le ferrovie dell’Ottocento',
  ],
  nature: [
    'Radici',
    'Le torbiere|I lupi degli Appennini|Le barriere coralline|I licheni|Le api selvatiche|I fiumi che cambiano letto|Le querce secolari|I corvi|Le maree|I boschi dopo il fuoco|Le anguille|I prati stabili|Le nuvole basse|I funghi|Le rondini|I ghiacciai alpini',
  ],
  tech: [
    'Changelog',
    'I database embedded|I protocolli di rete|Il codice senza dipendenze|I microservizi|Le code di messaggi|I formati di file|Il software fatto in casa|I compilatori|Gli aggiornamenti automatici|Le interfacce a riga di comando|I backup|Le pagine statiche|I sistemi operativi|Le cache|I test automatici|Gli standard del web',
  ],
  craft: [
    'Bottega',
    'I coltellinai di Maniago|La carta a mano|Le sedie di Chiavari|Il vetro soffiato|I tappeti annodati|La legatoria|I cappelli di paglia|La tornitura del legno|I fabbri|Le campane|La ceramica di Faenza|I sarti napoletani|La doratura|Gli intarsi|I burattini|Le vele cucite',
  ],
  slow: [
    'Field Notes',
    'Le stagionature lunghe|I viaggi in treno|I diari di una vita|Le lettere scritte a mano|I film di quattro ore|Gli esperimenti di un secolo|I giardini zen|Le passeggiate senza meta|Gli orologi solari|Le traduzioni infinite|I romanzi a puntate|Le attese in sala d’aspetto|I cammini a piedi|Le amicizie a distanza|Il compostaggio|Le partite di scacchi per posta',
  ],
  learn: [
    'Quaderni',
    'Le lingue imparate da adulti|I compiti a casa|Gli appunti presi male|La memoria dei musicisti|Le domande stupide|I maestri severi|Gli errori ripetuti|Il disegno dal vero|La lettura ad alta voce|I tutorial|Le prove generali|L’allenamento a corpo libero|La matematica spiegata ai nonni|Le scuole serali|Il gioco degli scacchi|L’improvvisazione',
  ],
}
const angles: [string, Topic, string?][] = [
  ['cosa cambia dopo dieci anni', 'slow', 'Dopo dieci anni resta quello che nessuno ha provato a migliorare.'],
  ['una guida per chi comincia', 'learn'],
  ['chi li tiene in vita', 'craft', 'Qualcuno se ne occupa, e di solito è uno solo.'],
  ['quanto costa farne a meno', 'simple'],
  ['la storia che non si racconta', 'history', 'Negli archivi la versione ufficiale occupa mezza pagina.'],
  ['quando si rompe qualcosa', 'repair', 'Il guasto era l’unica cosa che nessuno aveva nascosto.'],
  ['un anno di appunti', 'slow'],
  ['i numeri, finalmente', 'tech'],
  ['perché tornano', 'history'],
  ['il parere di chi ha smesso', 'learn', 'Ho smesso il giorno in cui ho capito come si faceva.'],
  ['le mani che servono', 'craft'],
  ['la versione più semplice', 'simple', 'Ho tolto finché ha smesso di funzionare, poi ho rimesso l’ultima cosa.'],
  ['come si riparano', 'repair'],
  ['una difesa', 'simple'],
  ['lettera da lontano', 'slow'],
  ['cosa insegnano', 'learn'],
  ['dieci errori comuni', 'learn'],
  ['il lavoro che non si vede', 'craft', 'Se è fatto bene, nessuno chiede chi lo ha fatto.'],
  ['prima e dopo il 1950', 'history'],
  ['una visita', 'nature'],
  ['chi ci guadagna', 'tech'],
  ['l’ultima generazione', 'history'],
  ['cosa dice la ricerca', 'nature'],
  ['e se avessimo torto', 'learn', 'La spiegazione era elegante. Era anche sbagliata.'],
  ['le stagioni contano', 'nature'],
  ['manuale per impazienti', 'slow'],
]
const names: [string, Topic, Topic][] = [
  ['Le cose semplici durano di più?', 'simple', 'repair'],
  ['Imparare con le mani', 'craft', 'learn'],
  ['La pazienza in cucina', 'food', 'slow'],
  ['Chi ripara il mondo', 'repair', 'craft'],
  ['Cosa sa un bosco', 'nature', 'slow'],
  ['Software che dura', 'tech', 'repair'],
  ['Si può imparare tutto da adulti?', 'learn', 'slow'],
  ['Le città che funzionano', 'history', 'repair'],
  ['Pane', 'food', 'craft'],
  ['Quanto è vecchio il nuovo?', 'history', 'tech'],
  ['Vini della Loira', 'france', 'nature'],
  ['Il lavoro invisibile', 'craft', 'history'],
  ['Meno strumenti', 'simple', 'tech'],
  ['Parigi prima dei turisti', 'france', 'history'],
  ['Perché ci annoiamo?', 'slow', 'learn'],
  ['Animali che ricordano', 'nature', 'learn'],
  ['Case piccole', 'simple', 'craft'],
  ['Il ritorno della carta', 'craft', 'slow'],
  ['Mangiare d’inverno', 'food', 'nature'],
  ['Internet fatto in casa', 'tech', 'craft'],
  ['Cosa resta di Roma', 'history', 'slow'],
  ['Si può fare senza auto?', 'simple', 'history'],
  ['Fiumi', 'nature', 'history'],
  ['Maestri', 'learn', 'craft'],
  ['La salsa perfetta', 'france', 'food'],
  ['Backup e altre paure', 'tech', 'slow'],
  ['Riparare i vestiti', 'repair', 'simple'],
  ['Camminare', 'slow', 'nature'],
  ['Dove finiscono gli archivi', 'history', 'tech'],
  ['Ricette di tre righe', 'food', 'simple'],
]
const thoughts = [
  'Sì: meno parti, meno guasti.',
  'Forse conta di più chi se ne prende cura.',
  'No, durano quelle che qualcuno sa rifare.',
  'Il semplice costa: qualcuno ha dovuto togliere il resto.',
  'Dipende da quanto spesso le usi.',
  'Ho confuso semplice con familiare.',
  'Quello che dura è quello che si lascia aprire.',
  'Una cosa semplice in mano sbagliata dura poco.',
  'Dura ciò che è facile da riparare, non ciò che ha meno parti.',
]
const hues: Hue[] = ['orange', 'violet', 'blue', 'teal', 'pink', 'lime', 'indigo', 'red', 'cyan', 'yellow', 'green']

let made: Memory | undefined
/** Always the same: the randomness has a fixed seed. */
export function large(): Memory {
  if (made) return made
  let seed = 11
  const rnd = () => (seed = (seed * 16807) % 2147483647) / 2147483647
  const kept = [...written]
  for (const t of TOPICS) {
    const [source, list] = subjects[t]
    list.split('|').forEach((name, i) =>
      angles.forEach(([angle, lean, quote], j) => {
        const v: Vec = { [t]: 3 }
        v[lean] = (v[lean] ?? 0) + 1.6
        const other = TOPICS[Math.floor(rnd() * TOPICS.length)]
        v[other] = (v[other] ?? 0) + rnd() * 1.4
        kept.push({
          id: `${t}-${i}-${j}`,
          source,
          title: `${name}: ${angle}`,
          quote: rnd() < 0.5 ? quote : undefined,
          v: vec(v),
        })
      }),
    )
  }
  const used: Kept[] = []
  const routes = names.map(([title, a, b], n): Route => {
    const at = vec({ [a]: 3, [b]: 2 })
    const best = (from: Kept[], many: number) =>
      from
        .map((k) => [k, close(k.v, at)] as const)
        .sort((x, y) => y[1] - x[1])
        .slice(0, many)
        .map((x) => x[0])
    const fresh = best(kept, 260)
    const shared = best(used, 20)
    const size = n === 0 ? 80 : 3 + Math.floor(rnd() * rnd() * 34)
    const stops: Stop[] = []
    const inside = new Set<Kept>()
    let said = 0
    while (stops.length < size) {
      const every = n === 0 ? 9 : 7
      if (stops.length % every === every - 1 && (n === 0 || rnd() < 0.5)) {
        stops.push(
          stop(undefined, n === 0 ? thoughts[said++ % thoughts.length] : thoughts[Math.floor(rnd() * thoughts.length)]),
        )
        continue
      }
      const from = shared.length && rnd() < 0.14 ? shared : fresh
      const k = from[Math.floor(rnd() * from.length)]
      if (inside.has(k)) continue
      inside.add(k)
      stops.push(stop(k, '', rnd() < 0.16 ? 'contradicts' : rnd() < 0.3 ? 'supports' : undefined))
    }
    used.push(...inside)
    return { id: newId(), hue: hues[n % hues.length], title, stops }
  })
  return (made = { kept, routes })
}
