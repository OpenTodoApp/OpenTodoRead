import type { StatsDay } from '../api'

export type Step = 'day' | 'week' | 'month'
/** A column of the charts: a day, a week or a month, with what happened in it. */
export type Bucket = StatsDay & { label: string }

/** How long a column is: as many days as leave the columns wide enough to read. */
export function stepOf(days: number): Step {
  return days <= 45 ? 'day' : days <= 400 ? 'week' : 'month'
}

/** A date of the server ("2026-12-21") as a day of this device, whatever its time zone. */
export function dayOf(date: string): Date {
  const [y, m, d] = date.split('-').map(Number)
  return new Date(y, m - 1, d)
}

/** The days, put together by step. Weeks are counted back from the last day, so the last one is whole. */
export function bucketsOf(days: StatsDay[], step: Step, lang: string): Bucket[] {
  const groups: StatsDay[][] = []
  days.forEach((d, i) => {
    const last = groups.at(-1)
    const begins =
      step === 'day' ||
      !last ||
      (step === 'week' ? (days.length - i) % 7 === 0 : d.date.slice(0, 7) !== last[0].date.slice(0, 7))
    if (begins) groups.push([d])
    else last.push(d)
  })
  const day = (d: string) => dayOf(d).toLocaleDateString(lang, { day: 'numeric', month: 'short' })
  return groups.map((g) => {
    const [first, last] = [g[0], g[g.length - 1]]
    const sum = (k: 'arrived' | 'opened' | 'kept' | 'minutes') => g.reduce((n, d) => n + d[k], 0)
    return {
      date: first.date,
      label:
        step === 'day'
          ? dayOf(first.date).toLocaleDateString(lang, { weekday: 'short', day: 'numeric', month: 'short' })
          : step === 'week'
            ? `${day(first.date)} – ${day(last.date)}`
            : dayOf(first.date).toLocaleDateString(lang, { month: 'long', year: 'numeric' }),
      arrived: sum('arrived'),
      opened: sum('opened'),
      kept: sum('kept'),
      minutes: sum('minutes'),
      memory: last.memory,
    }
  })
}

/** The change from before to now, in percent; null when there was too little before to compare with. */
export function change(now: number, before: number | undefined): number | null {
  return before === undefined || before < 10 ? null : Math.round((100 * (now - before)) / before)
}
