import type { Galaxy, GalaxyStar, GalaxyTheme, Source, World, Worlds } from '../api'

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

/** The same stars spread over twelve sources, and the map of these, for the workbench and the tests. */
export function sampleWorlds(): { galaxy: Galaxy; worlds: Worlds } {
  const names = [
    ['Cielo Alto', 'Spazio'],
    ['Orbita', 'Spazio'],
    ['Il forno di Ida', 'Cucina'],
    ['Sale e pepe', 'Cucina'],
    ['Query Weekly', 'Tecnologia'],
    ['SQLite News', 'Tecnologia'],
    ['Maree', 'Natura'],
    ['Ghiaccio', 'Natura'],
    ['Case sul lago', ''],
    ['Il Giradischi', ''],
    ['Quanta', 'Scienza'],
    ['Il Post', 'Notizie'],
  ] as const
  // Each theme has one source that writes about it, or two; Il Post has something of all.
  const of = [[0, 0, 1], [2, 3], [4, 5, 4], [6, 7], [8], [9], [10]]
  const places = [
    [-0.72, -0.5],
    [-0.42, -0.68],
    [0.68, 0.42],
    [0.42, 0.66],
    [-0.66, 0.34],
    [-0.4, 0.58],
    [0.02, -0.62],
    [0.3, -0.5],
    [0.74, -0.24],
    [0.04, 0.44],
    [-0.28, 0.06],
    [0.18, -0.06],
    [-0.9, -0.04],
  ]
  const g = sampleGalaxy()
  const stars = g.stars.map((s, i) => {
    const at = i % 6 === 5 ? 11 : of[s.theme][i % of[s.theme].length]
    return { ...s, source: names[at][0], sourceId: `s${at}` }
  })
  const sources: World[] = names.map(([name, folder], i) => {
    const mine = stars.filter((s) => s.sourceId === `s${i}`)
    const count = new Map<number, number>()
    for (const s of mine) count.set(s.theme, (count.get(s.theme) ?? 0) + 1)
    return {
      id: `s${i}`,
      name,
      folder,
      x: places[i][0],
      y: places[i][1],
      size: Math.sqrt(mine.length) / 42,
      articles: mine.length,
      themes: [...count]
        .sort((a, b) => b[1] - a[1])
        .map(([id, articles]) => ({ id, names: g.themes[id].names, articles })),
      like: [],
      recent: Math.min(20, mine.length),
      elsewhere: 0,
      same: [],
    }
  })
  sources.push({ ...sources[0], id: 's12', name: 'Diario di bordo', folder: '', x: -0.9, y: -0.04, size: 0.03, articles: 0, themes: [], like: [], recent: 0 }) // prettier-ignore
  const alike = (a: number, b: number, close: number, theme: number) => {
    sources[a].like.push({ id: `s${b}`, name: sources[b].name, close, themes: [theme] })
    sources[b].like.push({ id: `s${a}`, name: sources[a].name, close, themes: [theme] })
  }
  alike(0, 1, 0.9, 0)
  alike(2, 3, 0.7, 1)
  alike(4, 5, 0.8, 2)
  alike(6, 7, 0.9, 3)
  alike(7, 11, 0.5, 3)
  for (const [a, b] of [
    [0, 1],
    [1, 0],
  ]) {
    sources[a].elsewhere = 11
    sources[a].same = [{ id: `s${b}`, name: sources[b].name, articles: a ? 11 : 8 }]
  }
  const ref = (i: number) => ({ id: `s${i}`, name: sources[i].name })
  return {
    galaxy: { ...g, stars },
    worlds: {
      state: 'ready',
      made: g.made,
      sources,
      leaning: [
        { themes: [], collection: 'Case', names: ['Case'], articles: 24, kept: 14, sources: [ref(8)] },
        { themes: [5], names: ['Musica', 'dischi'], articles: 38, kept: 3, sources: [ref(9)] },
      ],
      far: [
        { id: 'history', name: 'Storia', x: 1.05, y: 0.05 },
        { id: 'books', name: 'Libri e idee', x: -0.95, y: 0.72 },
      ],
    },
  }
}

/** The sources of these worlds as their own page knows them. */
export const sampleFollowed = (w: Worlds): Source[] =>
  w.sources.map((s) => ({
    id: s.id,
    url: `https://${s.id}.example/feed`,
    name: s.name,
    title: s.name,
    siteUrl: `https://${s.id}.example`,
    folder: s.folder,
    unread: 0,
    every: 0,
  }))
