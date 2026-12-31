import { useCallback, useEffect, useState } from 'react'
import { api, type Stats, type StatsPeriod } from '../api'
import type { Words } from '../i18n/words'
import { Problem } from '../ui'
import { HelpLink } from '../help/HelpLink'
import { MenuButton } from '../reader/MenuButton'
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
      <main aria-label={words.stats.title} className="min-w-0 flex-1 overflow-y-auto lg:min-h-0">
        <div className="page">
          <header className="flex items-center gap-1">
            <h1 className="page-title">{words.stats.title}</h1>
            <HelpLink words={words} page="statistics" topic={words.stats.title} className="me-auto" />
            <MenuButton words={words} onMenu={onMenu} />
          </header>
          <Problem>{problem}</Problem>
        </div>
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
