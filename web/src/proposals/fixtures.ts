import type { Hue } from '../ui'

export type Story = {
  id: number
  source: string
  hue: Hue
  time: string
  title: string
  excerpt: string
  minutes: number
  unread: boolean
  saved?: boolean
  about: string[]
}

export const sources: { name: string; hue: Hue; unread: number; folder: string }[] = [
  { name: 'Il Post', hue: 'orange', unread: 14, folder: 'Notizie' },
  { name: 'Internazionale', hue: 'red', unread: 6, folder: 'Notizie' },
  { name: 'The Go Blog', hue: 'cyan', unread: 2, folder: 'Tech' },
  { name: 'Field Notes', hue: 'teal', unread: 3, folder: 'Tech' },
  { name: 'Quanta Magazine', hue: 'violet', unread: 4, folder: 'Scienza' },
  { name: 'NASA', hue: 'blue', unread: 1, folder: 'Scienza' },
]

export const talked = [
  { name: 'Unione Europea', n: 9 },
  { name: 'intelligenza artificiale', n: 7 },
  { name: 'SQLite', n: 4 },
  { name: 'Marte', n: 3 },
]

export const stories: Story[] = [
  {
    id: 1,
    source: 'Il Post',
    hue: 'orange',
    time: '09:12',
    title: 'L’Unione Europea ha trovato un accordo sulle regole per l’intelligenza artificiale nei servizi pubblici',
    excerpt:
      'Dopo tre giorni di negoziati i governi hanno accettato limiti più stretti per i sistemi usati da scuole, ospedali e tribunali.',
    minutes: 6,
    unread: true,
    about: ['Unione Europea', 'intelligenza artificiale'],
  },
  {
    id: 2,
    source: 'Field Notes',
    hue: 'teal',
    time: '08:40',
    title: 'Perché SQLite basta per la maggior parte delle app',
    excerpt:
      'Un solo file, nessun server, transazioni affidabili. Abbiamo riportato tre servizi su SQLite e il cercapersone ha smesso di suonare.',
    minutes: 4,
    unread: true,
    saved: true,
    about: ['SQLite'],
  },
  {
    id: 3,
    source: 'Quanta Magazine',
    hue: 'violet',
    time: '07:55',
    title: 'I corvi ricordano i volti per anni, e lo insegnano ai piccoli',
    excerpt: 'Uno studio durato dieci anni mostra che i corvi selvatici serbano rancore, e lo tramandano.',
    minutes: 9,
    unread: true,
    about: ['corvi'],
  },
  {
    id: 4,
    source: 'NASA',
    hue: 'blue',
    time: '07:20',
    title: 'La mappa più profonda del fondale oceanico finora',
    excerpt: 'Il sonar dei pescherecci ha riempito i vuoti lasciati dai satelliti.',
    minutes: 3,
    unread: true,
    about: ['oceano'],
  },
  {
    id: 5,
    source: 'The Go Blog',
    hue: 'cyan',
    time: 'ieri',
    title: 'Go 1.26: cosa cambia per i server',
    excerpt: 'Mappe più veloci, un nuovo tracer e meno allocazioni in net/http.',
    minutes: 7,
    unread: false,
    about: ['Go'],
  },
  {
    id: 6,
    source: 'Internazionale',
    hue: 'red',
    time: 'ieri',
    title: 'Su Marte un rover ha trovato rocce che si formano solo nell’acqua',
    excerpt: 'Le immagini del cratere Jezero confermano che per milioni di anni lì c’era un lago.',
    minutes: 5,
    unread: false,
    about: ['Marte'],
  },
]

export const body = [
  'Dopo tre giorni di negoziati a Bruxelles, i governi dell’Unione Europea hanno trovato un accordo sulle regole per i sistemi di intelligenza artificiale usati dalle amministrazioni pubbliche.',
  'Le nuove norme vietano l’uso di sistemi che assegnano un punteggio alle persone e impongono una verifica umana per ogni decisione che riguarda scuole, ospedali e tribunali.',
  'Secondo la Commissione le regole entreranno in vigore nel 2028. Diverse associazioni per i diritti digitali le hanno giudicate un passo avanti, ma insufficiente.',
]
