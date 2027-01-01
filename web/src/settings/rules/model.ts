import type { RuleAction, RuleBody, RuleCondition, RuleWordsField } from '../../api'
import { type Hue, type IconName } from '../../ui'

/** The kinds of block a condition is built with; longer and shorter share one. */
export type BlockId = RuleWordsField | 'about' | 'source' | 'folder' | 'kind' | 'length' | 'paid'
export const BLOCKS: BlockId[] = [
  'about',
  'title',
  'text',
  'author',
  'any',
  'source',
  'folder',
  'kind',
  'length',
  'paid',
]
export const blockIcon: Record<BlockId, IconName> = {
  about: 'sparkles',
  title: 'a-large-small',
  text: 'text-quote',
  author: 'user-round',
  any: 'search',
  source: 'rss',
  folder: 'folder',
  kind: 'layers',
  length: 'clock',
  paid: 'lock',
}

export type Do = RuleAction['do']
export const ACTIONS: Do[] = ['label', 'keep', 'later', 'queue', 'read']
export const actionIcon: Record<Do, IconName> = {
  label: 'tag',
  keep: 'bookmark',
  later: 'clock',
  queue: 'list-end',
  read: 'check',
}
export function actionHue(a: RuleAction, hueOf: (collection: string) => Hue): Hue {
  return a.do === 'label'
    ? hueOf(a.label)
    : a.do === 'keep'
      ? 'orange'
      : a.do === 'later'
        ? 'violet'
        : a.do === 'queue'
          ? 'blue'
          : 'slate'
}

export const isLength = (c: RuleCondition): c is Extract<RuleCondition, { minutes: number }> =>
  c.field === 'longer' || c.field === 'shorter'
/** That it is behind a paywall, which has nothing to fill in. */
export const isPaid = (c: RuleCondition): c is Extract<RuleCondition, { field: 'paid' }> => c.field === 'paid'
export const blockOf = (c: RuleCondition): BlockId => (isLength(c) ? 'length' : c.field)
export const isWords = (id: BlockId): id is RuleWordsField =>
  id === 'title' || id === 'text' || id === 'author' || id === 'any'

/** A condition being made: with a key, so that a block keeps its place and focus while others come and go. */
export type Draft = { when: (RuleCondition & { key: number })[]; then: RuleAction[] }
let keys = 0
const keyed = <T extends RuleCondition>(c: T) => ({ ...c, key: ++keys })
export const newBlock = (id: BlockId) =>
  keyed(
    id === 'length'
      ? { field: 'longer', minutes: 10 }
      : id === 'paid'
        ? { field: 'paid' }
        : ({ field: id, values: [] } as RuleCondition),
  )
export const draftOf = (r: RuleBody): Draft => ({ when: r.when.map(keyed), then: r.then })

/** What the draft says so far, without the blocks not filled in yet; undefined when it cannot be tried. */
export function bodyOf(d: Draft): RuleBody | undefined {
  const when = d.when
    .filter((c) => (isPaid(c) ? true : isLength(c) ? c.minutes >= 1 : c.values.length > 0))
    .map(({ key: _, ...c }) => c as RuleCondition)
  return when.some((c) => isLength(c) || !c.not) ? { when, then: d.then } : undefined
}

export type StarterId = 'ads' | 'subject' | 'author' | 'long'
export const starters: Record<StarterId, RuleBody> = {
  ads: { when: [{ field: 'title', values: ['sponsor'] }], then: [{ do: 'read' }] },
  subject: { when: [{ field: 'title', values: [] }], then: [{ do: 'label', label: '' }] },
  author: { when: [{ field: 'author', values: [] }], then: [{ do: 'keep' }] },
  long: {
    when: [
      { field: 'kind', values: ['podcast'] },
      { field: 'longer', minutes: 40 },
    ],
    then: [{ do: 'later', until: 'weekend' }],
  },
}
export const starterHue: Record<StarterId, Hue> = { ads: 'slate', subject: 'blue', author: 'orange', long: 'violet' }

/** Whether the rule needs the AI to say what an article is about. */
export const asks = (when: RuleCondition[]) => when.some((c) => c.field === 'about')

/** Whether the rule needs the page of each article, where its site says whether it is behind a paywall. */
export const looks = (when: RuleCondition[]) => when.some(isPaid)

/** The words a rule looks for in a field, to show where they are. */
export const wordsIn = (when: RuleCondition[], ...fields: RuleWordsField[]) =>
  when.flatMap((c) => (!isLength(c) && !isPaid(c) && !c.not && (fields as string[]).includes(c.field) ? c.values : []))

const plain = (c: string) => c.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase()

/** text cut where one of the words is found, as the server finds it: without case or accents, inside longer words too
 * and, in quotes, only as it is written. Odd parts are the words found. */
export function parts(text: string, words: string[]): string[] {
  let folded = ''
  const at: number[] = [] // where in text each character of folded comes from
  let i = 0
  for (const c of text) {
    for (const f of plain(c)) {
      folded += f
      for (let n = 0; n < f.length; n++) at.push(i)
    }
    i += c.length
  }
  at.push(text.length)
  const letter = (c: string | undefined) => !!c && /[\p{L}\p{N}]/u.test(c)
  const found: [number, number][] = []
  for (const w of words) {
    const exact = /^".+"$/.test(w)
    const look = [...(exact ? w.slice(1, -1) : w)].map(plain).join('')
    if (!look) continue
    for (let p = folded.indexOf(look); p >= 0; p = folded.indexOf(look, p + look.length)) {
      const end = p + look.length
      const inside =
        (letter(look[0]) && letter(folded[p - 1])) || (letter(look[look.length - 1]) && letter(folded[end]))
      if (!exact || !inside) found.push([at[p], at[end]])
    }
  }
  const out: string[] = []
  let from = 0
  for (const [a, b] of found.sort((x, y) => x[0] - y[0])) {
    if (a < from) continue
    out.push(text.slice(from, a), text.slice(a, b))
    from = b
  }
  return [...out, text.slice(from)]
}

/** The start of a long text, or what is around the first word found in it. */
export function around(text: string, words: string[]): string[] | undefined {
  const cut = parts(text, words)
  if (cut.length < 3) return undefined
  const [before, ...rest] = cut
  return [before.length > 40 ? '…' + before.slice(before.lastIndexOf(' ', before.length - 30)) : before, ...rest]
}
