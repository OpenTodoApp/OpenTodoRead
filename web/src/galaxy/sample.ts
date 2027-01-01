import type { Galaxy, GalaxyStar, GalaxyTheme } from '../api'

/** A small galaxy for the workbench and the tests, always the same. */
export function sampleGalaxy(): Galaxy {
  let seed = 7
  const rnd = () => {
    seed = (seed * 16807) % 2147483647
    return seed / 2147483647
  }
  const bell = () => (rnd() + rnd() + rnd() + rnd() - 2) * 0.9
  const kinds: [string[], string[], number, number, number, number[]][] = [
    [
      ['NASA', 'Telescopio'],
      ['Il telescopio vede una galassia mai vista', 'Un razzo torna intero dalla Luna'],
      -0.62,
      -0.55,
      70,
      [8, 7, 9, 8, 7, 9, 8, 14],
    ],
    [
      ['Pasta', 'forno'],
      ['Pasta al forno per la domenica', 'Il pane che si fa la sera prima'],
      0.72,
      0.5,
      50,
      [6, 6, 6, 7, 6, 6, 7, 6],
    ],
    [
      ['Database', 'SQLite'],
      ['SQLite sul telefono, dieci anni dopo', 'Un indice che si scrive da solo'],
      -0.5,
      0.45,
      80,
      [9, 10, 9, 11, 10, 10, 11, 10],
    ],
    [
      ['Clima', 'oceani'],
      ['Gli oceani sono più caldi di un grado', 'Dove finisce il ghiaccio del Nord'],
      0.1,
      -0.7,
      60,
      [3, 4, 3, 4, 3, 4, 4, 35],
    ],
    [
      ['Architettura', 'case'],
      ['Una casa di legno su un lago', 'Il museo che era una fabbrica'],
      0.75,
      -0.25,
      55,
      [7, 7, 6, 7, 7, 7, 7, 7],
    ],
    [
      ['Musica', 'dischi'],
      ['I dischi che hanno cambiato il jazz', 'Un’orchestra senza direttore'],
      0.15,
      0.7,
      45,
      [5, 6, 5, 6, 5, 6, 6, 6],
    ],
    [
      ['Sonno', 'memoria'],
      ['Che cosa fa la memoria mentre dormi', 'Dormire poco costa più di quanto sembra'],
      0.05,
      0,
      65,
      [8, 8, 8, 8, 8, 8, 8, 9],
    ],
  ]
  const filed: (string | undefined)[] = [
    'Spazio',
    'Cucina',
    'Tecnologia/Database',
    undefined,
    'Case',
    undefined,
    'Tecnologia/Cervello',
  ]
  const stars: GalaxyStar[] = []
  const themes: GalaxyTheme[] = []
  kinds.forEach(([names, titles, x, y, count, weeks], theme) => {
    const first = stars.length
    for (let i = 0; i < count; i++) {
      const dice = rnd()
      const id = stars.length + 1
      stars.push({
        id,
        title: `${titles[i % titles.length]}${i > 1 ? `, ${i}` : ''}`,
        source: ['Il Post', 'Quanta', 'Aeon'][i % 3],
        sourceId: ['post', 'quanta', 'aeon'][i % 3],
        ...(i % 4 === 0 && filed[theme] && { collections: [filed[theme]!] }),
        published: new Date(Date.UTC(2026, 11, 24 - (i % 50))).toISOString(),
        ...(dice < 0.08 ? { kept: id + 1000, read: true } : dice < 0.4 ? { read: true } : {}),
        x: x + bell() * 0.22,
        y: y + bell() * 0.22,
        theme,
        part: count === 80 ? 7 + (i % 2) : -1,
        near: Array.from({ length: 5 }, (_, n) => first + ((i + n + 1) % count) + 1),
      })
    }
    themes.push({ id: theme, parent: -1, names, articles: count, unread: 0, kept: 0, weeks })
  })
  themes.push(
    { id: 7, parent: 2, names: ['Indici'], articles: 40, unread: 0, kept: 0, weeks: [5, 5, 5, 5, 5, 5, 5, 5] },
    { id: 8, parent: 2, names: ['Telefono'], articles: 40, unread: 0, kept: 0, weeks: [5, 5, 5, 5, 5, 5, 5, 5] },
  )
  for (const t of themes) {
    const mine = stars.filter((s) => s.theme === t.id || s.part === t.id)
    t.unread = mine.filter((s) => !s.read && !s.kept).length
    t.kept = mine.filter((s) => s.kept).length
  }
  return { state: 'ready', made: '2026-12-24T10:00:00Z', themes, stars }
}
