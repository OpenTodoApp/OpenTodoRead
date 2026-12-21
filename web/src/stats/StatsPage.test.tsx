import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { en } from '../i18n/words'
import { bucketsOf, change, stepOf } from './buckets'
import { fieldShape } from './charts'
import { emptyStats, sampleStats } from './sample'
import { StatsPage } from './StatsPage'
import type { StatsGoal } from './StatsView'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

function open(answer: (url: string) => unknown, onGo: (g: StatsGoal) => void = () => {}) {
  const calls: string[] = []
  vi.stubGlobal('fetch', async (url: string, init: RequestInit = {}) => {
    calls.push(`${init.method ?? 'GET'} ${url}${init.body ? ` ${String(init.body)}` : ''}`)
    return new Response(JSON.stringify(answer(url)), { status: 200 })
  })
  render(<StatsPage words={en} lang="en" demo={false} onMenu={() => {}} onGo={onGo} />)
  return calls
}

describe('the statistics', () => {
  it('shows the period, asks for another, and leads where an insight says', async () => {
    const went: StatsGoal[] = []
    const calls = open(
      (url) => sampleStats(30, { period: url.includes('period=7') ? '7' : '30' }),
      (g) => went.push(g),
    )
    const total = sampleStats().totals.arrived.toLocaleString('en')
    expect(await screen.findAllByText(total)).toBeTruthy()
    expect(calls[0]).toMatch(/^GET \/api\/v1\/stats\?period=30&timezone=/)
    fireEvent.click(screen.getByRole('button', { name: 'Look at them' }))
    fireEvent.click(screen.getByRole('button', { name: 'What I know about it' }))
    expect(went).toEqual([
      { to: 'sources', care: 'never' },
      { to: 'memory', about: 'Database' },
    ])
    fireEvent.click(screen.getByRole('radio', { name: '7 days' }))
    await waitFor(() => expect(calls.some((c) => c.includes('period=7'))).toBe(true))
    // Every number of the charts is in the table too.
    expect(within(screen.getByRole('table', { hidden: true })).getAllByRole('row', { hidden: true })).toHaveLength(31)
  })

  it('keeps the prices the person writes', async () => {
    const calls = open(() => sampleStats())
    fireEvent.click(await screen.findByRole('button', { name: 'Write the prices' }))
    fireEvent.change(screen.getByLabelText('Written'), { target: { value: '4,5' } })
    fireEvent.click(screen.getByRole('button', { name: 'Save' }))
    await waitFor(() =>
      expect(calls).toContain('PUT /api/v1/stats/prices {"prices":{"example-model":{"in":0.5,"out":4.5}}}'),
    )
  })

  it('says that it has just begun when there is nothing', async () => {
    open(() => emptyStats())
    expect(await screen.findByText(en.stats.empty)).toBeTruthy()
  })
})

describe('the columns', () => {
  it('are days, then weeks, then months, and lose no article', () => {
    const { days } = sampleStats(365)
    const all = days.reduce((n, d) => n + d.arrived, 0)
    for (const [step, columns] of [
      ['day', 365],
      ['week', 53],
      ['month', 13],
    ] as const) {
      const cols = bucketsOf(days, step, 'en')
      expect(cols).toHaveLength(columns)
      expect(cols.reduce((n, c) => n + c.arrived, 0)).toBe(all)
      expect(cols.at(-1)?.memory).toBe(days.at(-1)?.memory)
    }
    expect([stepOf(30), stepOf(365), stepOf(900)]).toEqual(['day', 'week', 'month'])
  })

  it('make a dot worth more articles when there are many', () => {
    const cols = bucketsOf(sampleStats(30).days, 'day', 'en')
    expect(fieldShape(cols, true).per).toBeLessThan(fieldShape(cols, false).per)
    const busy = cols.map((c) => ({ ...c, arrived: 40_000 }))
    expect(fieldShape(busy, true).tall).toBeLessThanOrEqual(36)
  })

  it('compare only with a period that had enough', () => {
    expect([change(120, 100), change(5, 3), change(5, undefined)]).toEqual([20, null, null])
  })
})
