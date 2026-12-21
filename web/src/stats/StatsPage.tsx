import { useCallback, useEffect, useState } from 'react'
import { api, type Stats, type StatsPeriod } from '../api'
import type { Words } from '../i18n/words'
import { Problem } from '../ui'
import { StatsView, type StatsGoal } from './StatsView'

/** The statistics at /statistics: loads a period, and keeps the one on screen until the next has come. */
export function StatsPage({
  words,
  lang,
  demo,
  onMenu,
  onGo,
}: {
  words: Words
  lang: string
  demo: boolean
  onMenu: () => void
  onGo: (g: StatsGoal) => void
}) {
  const [period, setPeriod] = useState<StatsPeriod>('30')
  const [stats, setStats] = useState<Stats | null>(null)
  const [problem, setProblem] = useState('')
  const load = useCallback(() => {
    let current = true
    api.stats(period).then(
      (s) => {
        if (!current) return
        setStats(s)
        setProblem('')
      },
      (e: unknown) => {
        if (current) setProblem(e instanceof Error && e.message ? e.message : words.offline)
      },
    )
    return () => {
      current = false
    }
  }, [period, words])
  useEffect(load, [load])

  if (!stats)
    return (
      <main aria-label={words.stats.title} className="min-w-0 flex-1 p-4 lg:p-10">
        <Problem>{problem}</Problem>
      </main>
    )
  return (
    <StatsView
      words={words}
      lang={lang}
      stats={stats}
      demo={demo}
      loading={problem || stats.period === period ? null : period}
      onPeriod={setPeriod}
      onGo={onGo}
      onMenu={onMenu}
      onPrices={async (prices) => {
        await api.setPrices(prices)
        load()
      }}
    />
  )
}
