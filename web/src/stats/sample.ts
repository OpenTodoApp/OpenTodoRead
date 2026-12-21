import type { Stats, StatsDay } from '../api'

/** Made-up statistics for the workbench and the tests: the same at every run. */
export function sampleStats(length = 30, more: Partial<Stats> = {}): Stats {
  let seed = 7
  const random = () => (seed = (seed * 16807) % 2147483647) / 2147483647
  let memory = 211
  const days: StatsDay[] = Array.from({ length }, (_, i) => {
    const date = new Date(Date.UTC(2026, 11, 21 - length + 1 + i))
    const weekend = date.getUTCDay() % 6 === 0
    const kept = Math.round(random() * 3.1)
    const opened = kept + Math.round(4 + random() * (weekend ? 5 : 9))
    memory += kept
    return {
      date: date.toISOString().slice(0, 10),
      arrived: Math.round((weekend ? 92 : 168) + random() * 46),
      opened,
      kept,
      minutes: opened * 5,
      memory,
    }
  })
  const sum = (k: 'arrived' | 'opened' | 'kept' | 'minutes') => days.reduce((n, d) => n + d[k], 0)
  const totals = { arrived: sum('arrived'), opened: sum('opened'), kept: sum('kept'), minutes: sum('minutes') }
  return {
    period: '30',
    from: days[0].date,
    to: days[length - 1].date,
    since: '2026-11-01',
    totals,
    before: { arrived: 4710, opened: 236, kept: 51, minutes: 1180 },
    days,
    week: Array.from({ length: 7 }, (_, d) =>
      Array.from({ length: 24 }, (_, h) => {
        const morning = d < 5 ? (h === 7 || h === 8 ? 9 : 0) : h === 9 || h === 10 ? 7 : 0
        const later = h === 21 || h === 22 ? 4 : h === 13 ? 2 : 0
        return h > 6 ? Math.round((morning + later) * (0.6 + random() * 0.6) + random() * 0.8) : 0
      }),
    ),
    five: { chosen: 154, opened: 108, days: 27, more: 17, less: 9 },
    sources: {
      all: 183,
      top: [
        { id: '1', name: 'Il Post', opened: 64, arrived: 612, minutes: 310 },
        { id: '2', name: 'Quanta Magazine', opened: 41, arrived: 48, minutes: 480 },
        { id: '3', name: 'Valigia Blu', opened: 33, arrived: 71, minutes: 240 },
        { id: '4', name: 'SQLite News', opened: 18, arrived: 22, minutes: 60 },
        { id: '5', name: 'Field Notes', opened: 14, arrived: 19, minutes: 90 },
      ],
      broken: 3,
      quiet: 7,
      never: 12,
      loved: 21,
      loud: 4,
    },
    memory: {
      all: memory,
      subjects: [
        { category: 'Tecnologia/Database', count: 58, fresh: 12 },
        { category: 'Politica/Europa', count: 44, fresh: 6 },
        { category: 'Scienza/Matematica', count: 39, fresh: 9 },
        { category: 'Società/Scuola', count: 27, fresh: 1 },
        { category: '', count: 11, fresh: 4 },
      ],
      highlights: 312,
      notes: 48,
      fresh: 63,
      echoes: 17,
    },
    asked: {
      searches: { app: 71, mcp: 24, cli: 9 },
      questions: { app: 17, mcp: 6 },
      memory: { app: 12, mcp: 7 },
      tools: [
        { name: 'get_today', count: 28 },
        { name: 'search_memory', count: 24 },
        { name: 'what_do_i_know', count: 7 },
      ],
      calls: 61,
    },
    mail: { newsletters: 9, letters: 74 },
    opentodo: { linked: true, sent: 28, done: 21 },
    ai: {
      ready: true,
      requests: 412,
      tokensIn: 2_610_000,
      tokensOut: 200_000,
      tasks: [
        { name: 'tag', requests: 300, tokensIn: 1_730_000, tokensOut: 110_000 },
        { name: 'pick', requests: 30, tokensIn: 600_000, tokensOut: 20_000 },
        { name: 'summary', requests: 60, tokensIn: 170_000, tokensOut: 40_000 },
        { name: 'ask', requests: 22, tokensIn: 110_000, tokensOut: 30_000 },
      ],
      models: [{ name: 'example-model', requests: 412, tokensIn: 2_610_000, tokensOut: 200_000, cost: 1.9 }],
      prices: { 'example-model': { in: 0.5, out: 3 } },
      cost: 1.9,
    },
    server: { bytes: 431_800_000, grew: 39_800_000, grewSince: '2026-11-22', fetches: 41_200, failed: 330 },
    insights: [
      { kind: 'never', n: 12, count: 1640, percent: 33 },
      { kind: 'hours', from: 7, until: 9, percent: 58 },
      { kind: 'subject', name: 'Tecnologia/Database', n: 12, count: 58 },
    ],
    ...more,
  }
}

/** The statistics of a server that has just begun to count. */
export function emptyStats(): Stats {
  const none = { arrived: 0, opened: 0, kept: 0, minutes: 0 }
  const s = sampleStats()
  return {
    ...s,
    since: undefined,
    before: undefined,
    totals: none,
    days: s.days.map((d) => ({ date: d.date, ...none, memory: 0 })),
    week: s.week.map((d) => d.map(() => 0)),
    five: { chosen: 0, opened: 0, days: 0, more: 0, less: 0 },
    sources: { all: 0, top: [], broken: 0, quiet: 0, never: 0, loved: 0, loud: 0 },
    memory: { all: 0, subjects: [], highlights: 0, notes: 0, fresh: 0, echoes: 0 },
    asked: { searches: {}, questions: {}, memory: {}, tools: [], calls: 0 },
    mail: { newsletters: 0, letters: 0 },
    opentodo: { linked: false, sent: 0, done: 0 },
    ai: { ready: false, requests: 0, tokensIn: 0, tokensOut: 0, tasks: [], models: [], prices: {} },
    server: { bytes: 900_000, grew: 0, fetches: 0, failed: 0 },
    insights: [],
  }
}
