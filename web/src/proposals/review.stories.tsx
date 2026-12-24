import type { Meta, StoryObj } from '@storybook/react-vite'
import { useState } from 'react'
import type { Mark } from '../api'
import { it as words } from '../i18n/words'
import { Sitting } from '../memory/Sitting'
import { Button, Icon } from '../ui'

// Going back over what one highlighted (Readwise's daily review, without its streaks and counts): where it happens, and
// what is around it. For each highlight one says how soon it should come back.
const meta: Meta = { title: 'Proposals/review', parameters: { layout: 'fullscreen' } }
export default meta

const marks: Mark[] = [
  {
    id: 1,
    keptId: 1,
    at: 0,
    createdAt: '2026-03-04T08:00:00Z',
    title: 'Il Gattopardo',
    quote: 'Se vogliamo che tutto rimanga come è, bisogna che tutto cambi.',
    note: 'Tancredi, non il Principe.',
    hide: [9, 10],
  },
  {
    id: 2,
    keptId: 2,
    at: 0,
    createdAt: '2026-05-04T08:00:00Z',
    title: 'Local-first software',
    quote: 'The network is optional: your work does not wait for a server.',
  },
  {
    id: 3,
    keptId: 3,
    at: 0,
    createdAt: '2026-06-04T08:00:00Z',
    title: 'Le città invisibili',
    quote: 'D’una città non godi le sette o le settantasette meraviglie, ma la risposta che dà a una tua domanda.',
  },
]
const nothing = () => {}

function One({ list }: { list: Mark[] }) {
  const [all, setAll] = useState(list)
  return (
    <Sitting
      words={words}
      marks={all}
      onAnswer={nothing}
      onAsk={(m, question, hide) => setAll(all.map((x) => (x.id === m.id ? { ...x, question, hide } : x)))}
      onRead={nothing}
      onClose={nothing}
    />
  )
}

const answers = (
  <div className="-ms-3 flex flex-wrap gap-1">
    {[words.soonAgain, words.laterAgain, words.neverAgain].map((w) => (
      <Button key={w} variant="ghost" className="max-lg:min-h-11">
        {w}
      </Button>
    ))}
  </div>
)

/** A: nothing around, one at a time, from Today and from the memory; then it is over. */
export const AUnaSeduta: StoryObj = { name: 'A · Una seduta', render: () => <One list={marks.slice(1)} /> }

/** A, when one asked to be asked: some words are covered until one wants to see them. */
export const ANascosta: StoryObj = { name: 'A · Con le parole nascoste', render: () => <One list={marks} /> }

/** B: the highlight that Today gives back has the three answers under it, and the next comes in its place. */
export const BInOggi: StoryObj = {
  name: 'B · Dentro Oggi',
  render: () => (
    <main className="min-h-screen bg-surface">
      <div className="mx-auto max-w-[62rem] px-5 py-10 lg:px-12">
        <div className="grid gap-8 lg:grid-cols-2">
          {['Perché i ponti semplici durano', 'Un server in un file solo'].map((t) => (
            <div key={t} className="border-t border-soft pt-6">
              <p className="font-serif text-[1.25rem] text-strong">{t}</p>
              <p className="mt-1 text-meta text-muted">Works in Progress · 9 min</p>
            </div>
          ))}
        </div>
        <section aria-label={words.fromYourMemory} className="mt-14 border-t border-soft pt-12">
          <figure className="flex flex-col gap-5">
            <blockquote className="max-w-[34ch] font-serif text-[1.5rem] leading-[1.35] text-strong lg:text-[1.875rem]">
              <span className="rounded-chip bg-highlight box-decoration-clone px-1 text-on-highlight">
                {marks[1].quote}
              </span>
            </blockquote>
            <figcaption className="text-body text-muted">{marks[1].title}</figcaption>
            {answers}
          </figure>
        </section>
        <h2 className="mt-14 border-t border-soft pt-12 font-serif text-[1.75rem] text-strong">{words.thatsAll}</h2>
      </div>
    </main>
  ),
}

/** C: a sheet in the memory with all of them, each with its answers: quicker, and there is more to look at. */
export const CUnFoglio: StoryObj = {
  name: 'C · Un foglio',
  render: () => (
    <main className="min-h-screen bg-surface">
      <div className="mx-auto max-w-[46rem] px-5 py-10 lg:px-12">
        <Button variant="ghost" className="-ms-3">
          <Icon name="arrow-left" /> {words.memory}
        </Button>
        <h1 className="mt-4 font-serif text-[2rem] text-strong">{words.fromYourMemory}</h1>
        {marks.map((m) => (
          <figure key={m.id} className="mt-10 flex flex-col gap-3 border-t border-soft pt-8">
            <blockquote className="font-serif text-[1.25rem] leading-[1.45] text-strong">{m.quote}</blockquote>
            <figcaption className="text-body text-muted">{m.title}</figcaption>
            {answers}
          </figure>
        ))}
      </div>
    </main>
  ),
}
