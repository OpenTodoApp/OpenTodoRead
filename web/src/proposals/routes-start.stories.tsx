import type { Meta, StoryObj } from '@storybook/react-vite'
import { useMemo, useState } from 'react'
import type { Route, RoutePage, Step } from '../api'
import { en as words } from '../i18n/words'
import { glide } from '../routes/glide'
import { RouteList } from '../routes/RouteList'
import { moved, RouteView } from '../routes/RouteView'
import { Walk } from '../routes/Walk'
import { SegmentedControl } from '../ui'
import { close, large, small, type Kept } from './routes-sample'

// Starting a route, redrawn after the maintainer used the first version with two kept articles (2026-12-22): a card
// came up at the bottom, its slider had two places to be in, and nothing said why to write a thought. Here a route
// goes on along its own line: a few kept articles that could come next, a search, and, after two articles, the
// question of what they tell. To touch, from no route at all, with a memory of 2, 22 or 4,000 articles.
const meta: Meta = { title: 'Proposals/routes-start', parameters: { layout: 'fullscreen' } }
export default meta

type Size = '2' | '22' | '4000'
type Mine = { id: number; title: string; steps: Step[] }

const memories: Record<Size, () => Kept[]> = {
  '2': () => small().kept.slice(0, 2),
  '22': () => small().kept,
  '4000': () => large().kept,
}

function Start() {
  const [size, setSize] = useState<Size>('2')
  const [mine, setMine] = useState<Mine[]>([])
  const [at, setAt] = useState<number>()
  const [walking, setWalking] = useState(false)
  const kept = useMemo(() => memories[size]().map((k, i) => ({ ...k, id: i + 1, category: '' })), [size])
  const route = mine.find((r) => r.id === at)

  const brief = (r: Mine): Route => ({
    id: r.id,
    title: r.title,
    answer: r.steps.findLast((s) => !s.kept)?.text,
    articles: r.steps.filter((s) => s.kept).length,
    line: r.steps.map((s) => ({ kept: s.kept?.id, contradicts: s.bond === 'contradicts' })),
    createdAt: '',
    changedAt: '',
  })
  const change = (f: (r: Mine) => Mine) => setMine((all) => all.map((r) => (r.id === at ? f(r) : r)))
  const steps = (f: (s: Step[]) => Step[]) => change((r) => ({ ...r, steps: f(r.steps) }))
  const add = (s: Partial<Step>) =>
    glide(() => steps((all) => [...all, { id: Math.max(0, ...all.map((x) => x.id)) + 1, text: '', at: '', ...s }]))
  const go = (id?: number) =>
    glide(() => {
      setAt(id)
      scrollTo(0, 0)
    })

  // From the closest to the farthest: of the title's words, then of the last articles.
  const next = useMemo(() => {
    if (!route) return []
    const inside = new Set(route.steps.map((s) => s.kept?.id))
    const last = kept.filter((k) => inside.has(k.id)).slice(-3)
    const asked = route.title
      .toLowerCase()
      .split(/[^\p{L}\d]+/u)
      .filter((w) => w.length > 3)
      .map((w) => w.slice(0, 5))
    const near = (k: (typeof kept)[number]) =>
      last.reduce((n, l) => n + close(k.v, l.v), 0) +
      asked.filter((w) => `${k.title} ${k.quote ?? ''}`.toLowerCase().includes(w)).length
    return kept
      .filter((k) => !inside.has(k.id))
      .sort((a, b) => near(b) - near(a))
      .slice(0, 60)
  }, [route, kept])
  const page: RoutePage | undefined = route && { route: brief(route), steps: route.steps, next }

  return (
    <main className="flex min-h-dvh flex-col bg-surface">
      {page && route ? (
        <RouteView
          key={route.id}
          words={words}
          page={page}
          routes={mine.map(brief)}
          busy={false}
          onTitle={(title) => change((r) => ({ ...r, title }))}
          onSteps={steps}
          onChange={(id, { place, bond, text }) =>
            steps((all) => {
              const now = all.map((s) =>
                s.id === id ? { ...s, text: text ?? s.text, bond: (bond ?? s.bond) || undefined } : s,
              )
              return place === undefined ? now : moved(id, place)(now)
            })
          }
          onRemoveStep={(id) => glide(() => steps((all) => all.filter((s) => s.id !== id)))}
          onRemove={() => {
            setMine((all) => all.filter((r) => r.id !== route.id))
            go()
          }}
          onAdd={(id) => add({ kept: kept.find((k) => k.id === id) })}
          onThink={(text) => add({ text })}
          onFind={async (q) => {
            const inside = new Set(route.steps.map((s) => s.kept?.id))
            const said = q.toLowerCase()
            return kept.filter((k) => !inside.has(k.id) && `${k.title} ${k.quote ?? ''}`.toLowerCase().includes(said))
          }}
          onBack={() => go()}
          onCross={go}
          onRead={() => {}}
          onWalk={() => setWalking(true)}
        />
      ) : (
        <>
          <div className="flex justify-end px-4 pt-4 lg:px-8">
            <SegmentedControl<Size>
              label="Kept articles, to try"
              value={size}
              onChange={(s) => {
                setSize(s)
                setMine([])
              }}
              options={[
                { id: '2', label: '2 articles' },
                { id: '22', label: '22' },
                { id: '4000', label: '4,000' },
              ]}
            />
          </div>
          <RouteList
            words={words}
            routes={mine.map(brief)}
            onMenu={() => {}}
            onOpen={go}
            onNew={(title) => {
              const id = mine.length + 1
              setMine((all) => [{ id, title, steps: [] }, ...all])
              go(id)
            }}
          />
        </>
      )}
      {page && walking && (
        <Walk
          words={words}
          page={page}
          onThink={(text) => add({ text })}
          onRead={() => {}}
          onClose={() => setWalking(false)}
        />
      )}
    </main>
  )
}

export const FromNothing: StoryObj = { name: 'From nothing', render: () => <Start /> }
