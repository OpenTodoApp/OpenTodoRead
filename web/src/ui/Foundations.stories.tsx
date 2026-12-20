import type { Meta, StoryObj } from '@storybook/react-vite'

const meta: Meta = { title: 'Foundations/Tokens' }
export default meta

const surfaces = ['bg-canvas', 'bg-surface', 'bg-raised', 'bg-sunken', 'bg-hover', 'bg-selected', 'bg-accent-soft']
const tones = ['text-strong', 'text-default', 'text-muted', 'text-faint', 'text-accent']

export const Colours: StoryObj = {
  render: () => (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap gap-2">
        {surfaces.map((s) => (
          <div key={s} className={`${s} h-16 w-28 rounded-card border border-default p-2 text-hint text-muted`}>
            {s}
          </div>
        ))}
      </div>
      <div className="flex flex-col gap-1 rounded-card border border-default bg-surface p-3">
        {tones.map((t) => (
          <p key={t} className={`${t} text-body`}>
            {t}: Perché SQLite basta per la maggior parte delle app
          </p>
        ))}
      </div>
    </div>
  ),
}

export const Type: StoryObj = {
  render: () => (
    <div className="flex flex-col gap-2 text-strong">
      <p className="text-display">Display 28</p>
      <p className="text-h1">Heading 1 · 22</p>
      <p className="text-h2">Heading 2 · 20</p>
      <p className="text-title">Title · 16</p>
      <p className="text-prose text-default">Prose · 15: testo corrente, aiuto, riassunti.</p>
      <p className="text-body text-default">Body · 13: righe e controlli.</p>
      <p className="text-meta text-muted">Meta · 12.5: fonte, ora, conteggi.</p>
      <p className="text-hint text-faint">Hint · 11.5</p>
      <p className="font-serif text-[1.1875rem] leading-[1.65] text-default">Serif · 19: il testo di un articolo.</p>
    </div>
  ),
}
