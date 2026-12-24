import type { Meta, StoryObj } from '@storybook/react-vite'
import type { ComponentProps } from 'react'
import { it as words } from '../i18n/words'
import { OwnWords } from './OwnWords'

const meta: Meta = { title: 'Settings/OwnWords' }
export default meta

const nothing = () => {}
const picks = [
  {
    id: 1,
    title: 'Come decidiamo cosa non costruire',
    source: 'Field Notes',
    why: 'Chi fa prodotti racconta le proprie rinunce',
    now: false,
  },
  {
    id: 2,
    title: 'SQLite 3.52 porta le colonne generate negli indici',
    source: 'SQLite News',
    why: 'Una scelta di prodotto spiegata da chi l’ha fatta',
    now: true,
  },
  {
    id: 3,
    title: 'Un anno di prezzi cambiati tre volte',
    source: 'Stratechery',
    why: 'Numeri veri su come si vende un software',
    now: false,
  },
  {
    id: 4,
    title: 'Il lavoro del designer dopo l’AI',
    source: 'Il Post',
    why: 'Dove va il mestiere, con esempi',
    now: true,
  },
  {
    id: 5,
    title: 'Leggere meno, ricordare di più',
    source: 'Quanta Magazine',
    why: 'Un esperimento utile a chi progetta app',
    now: true,
  },
]

const leaving = [
  { id: 8, title: 'Raccolti 40 milioni per l’app delle note', source: 'Il Post' },
  { id: 9, title: 'Le notizie di questa mattina', source: 'Il Post' },
]

function draw(p: Partial<ComponentProps<typeof OwnWords>>) {
  return (
    <main className="mx-auto max-w-[49rem] bg-canvas p-4 max-lg:bg-ground">
      <OwnWords
        words={words}
        ai
        text="come si costruiscono i prodotti"
        thumbs={7}
        onText={nothing}
        onTry={nothing}
        onThumbs={nothing}
        onBack={nothing}
        onUse={nothing}
        onSee={nothing}
        onSetUp={nothing}
        {...p}
      />
    </main>
  )
}

// A request as saved: try it, or add what the thumbs say.
export const Saved: StoryObj = { render: () => draw({}) }

// Nothing asked yet: a few ways to begin.
export const Empty: StoryObj = { render: () => draw({ text: '' }) }

// Rewritten with the thumbs, in the field and to change, and tried on today's articles.
export const RewrittenAndTried: StoryObj = {
  render: () =>
    draw({
      text: 'Come si costruiscono i prodotti, raccontato da chi lo fa. Mi interessa dove sta andando lo sviluppo del software con l’AI. Saggi più che notizie, niente annunci di finanziamenti.',
      before: 'come si costruiscono i prodotti',
      tried: { picks, leaving },
    }),
}

// Without an AI the request waits, and the way to set one up is here.
export const WithoutAI: StoryObj = { render: () => draw({ ai: false }) }
