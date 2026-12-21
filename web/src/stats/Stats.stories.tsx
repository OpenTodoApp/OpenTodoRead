import type { Meta, StoryObj } from '@storybook/react-vite'
import type { Stats } from '../api'
import { it as words } from '../i18n/words'
import { Prices } from './Prices'
import { emptyStats, sampleStats } from './sample'
import { StatsView } from './StatsView'

// The statistics as "Il campo", the design the maintainer chose (Proposals/stats, A).
const meta: Meta = { title: 'Stats/Il campo', parameters: { layout: 'fullscreen' } }
export default meta

const nothing = () => {}
const view = (stats: Stats) => (
  <div className="min-h-dvh bg-canvas">
    <StatsView
      words={words}
      lang="it"
      stats={stats}
      onPeriod={nothing}
      onGo={nothing}
      onPrices={async () => {}}
      onMenu={nothing}
    />
  </div>
)

export const UnMese: StoryObj = { name: 'Un mese', render: () => view(sampleStats()) }

export const UnAnno: StoryObj = {
  name: 'Un anno, contato da poco',
  render: () => {
    const s = sampleStats(365, { period: '365', since: '2026-08-10', before: undefined })
    return view({
      ...s,
      days: s.days.map((d) => (d.date < '2026-08-10' ? { ...d, arrived: 0, opened: 0, kept: 0, minutes: 0 } : d)),
    })
  },
}

export const UnaSettimana: StoryObj = {
  name: 'Una settimana',
  render: () => view(sampleStats(7, { period: '7', before: undefined, insights: [{ kind: 'more', percent: 31 }] })),
}

export const Vuota: StoryObj = { name: 'Appena cominciato', render: () => view(emptyStats()) }

export const Prezzi: StoryObj = {
  render: () => {
    const { models, prices } = sampleStats().ai
    return (
      <div className="min-h-dvh bg-canvas">
        <Prices words={words} models={models} prices={prices} onSave={async () => {}} onClose={nothing} />
      </div>
    )
  },
}
