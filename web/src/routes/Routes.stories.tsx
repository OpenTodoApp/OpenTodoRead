import type { Meta, StoryObj } from '@storybook/react-vite'
import type { Route, RouteFor, RoutePage } from '../api'
import { it as words } from '../i18n/words'
import { large } from '../proposals/routes-sample'
import { ContinueView } from './ContinueRoute'
import { RouteList } from './RouteList'
import { RouteView } from './RouteView'
import { Walk } from './Walk'

// The routes ("Rotte"), the design the maintainer chose (Proposals/routes), piece by piece.
const meta: Meta = { title: 'Memory/Rotte', parameters: { layout: 'fullscreen' } }
export default meta

const nothing = () => {}
const AT = '2026-12-01T10:00:00Z'
const memory = large()
const kept = new Map(
  memory.kept.map((k, i) => [k.id, { id: i + 1, title: k.title, source: k.source, category: '', quote: k.quote }]),
)
const pages: RoutePage[] = memory.routes.map((r, i) => {
  const steps = r.stops.map((s, n) => ({
    id: n + 1,
    kept: s.kept && kept.get(s.kept.id),
    bond: s.bond,
    text: s.text,
    at: AT,
  }))
  const route: Route = {
    id: i + 1,
    title: r.title,
    answer: r.stops.findLast((s) => !s.kept)?.text,
    articles: steps.filter((s) => s.kept).length,
    line: steps.map((s) => ({ kept: s.kept?.id, contradicts: s.bond === 'contradicts' })),
    createdAt: AT,
    changedAt: AT,
  }
  return { route, steps, next: [...kept.values()].slice(0, 9) }
})
const routes = pages.map((p) => p.route)
const long = pages[0]
const short: RoutePage = { ...pages[1], steps: pages[1].steps.slice(0, 5) }

const view = (page: RoutePage) => (
  <main className="flex min-h-dvh flex-col bg-surface">
    <RouteView
      words={words}
      page={page}
      routes={routes}
      busy={false}
      onTitle={nothing}
      onSteps={nothing}
      onChange={nothing}
      onRemoveStep={nothing}
      onRemove={nothing}
      onAdd={nothing}
      onThink={nothing}
      onBack={nothing}
      onCross={nothing}
      onRead={nothing}
      onFind={async () => []}
      onWalk={nothing}
    />
  </main>
)

export const List: StoryObj = {
  name: 'Elenco',
  render: () => (
    <main className="min-h-dvh bg-surface">
      <RouteList words={words} routes={routes.slice(0, 8)} onMenu={nothing} onOpen={nothing} onNew={nothing} />
    </main>
  ),
}
export const Empty: StoryObj = {
  name: 'Nessuna rotta',
  render: () => (
    <main className="min-h-dvh bg-surface">
      <RouteList words={words} routes={[]} onMenu={nothing} onOpen={nothing} onNew={nothing} />
    </main>
  ),
}
const fresh: RoutePage = { ...pages[1], steps: [] }
export const Fresh: StoryObj = { name: 'Appena aperta', render: () => view(fresh) }
export const Short: StoryObj = { name: 'Una rotta', render: () => view(short) }
export const Long: StoryObj = { name: 'Una rotta di 80 tappe', render: () => view(long) }
export const Walking: StoryObj = {
  name: 'Percorri',
  render: () => <Walk words={words} page={long} onThink={nothing} onRead={nothing} onClose={nothing} />,
}
const near: RouteFor[] = routes.slice(0, 6).map((r, i) => ({ ...r, in: i === 1 }))
export const Continue: StoryObj = {
  name: 'Continua una rotta',
  render: () => (
    <main className="min-h-dvh bg-surface">
      <ContinueView words={words} routes={near} onToggle={nothing} onNew={nothing} onClose={nothing} />
    </main>
  ),
}
