import type { Item } from '../api'
import type { Words } from '../i18n/words'
import type { IconName } from '../ui'

export const signalIcon: Record<NonNullable<Item['reason']>, IconName> = {
  covered: 'newspaper',
  echo: 'library',
  taste: 'heart',
  rule: 'layers',
  recent: 'clock',
  older: 'clock',
  source: 'thumbs-up',
  only: 'rss',
  words: 'search',
  about: 'sparkles',
}

/** Why an article is here: a word or two for its card, the whole sentence for who asks, and how much it weighed when
 * the signals chose it. */
export type Reason = { icon: IconName; short: string; text: string; weight?: number }

/** The reasons of an article, the strongest first: why it was chosen for today, with every signal; otherwise when it
 * comes back, who else covers it, the rule that collected it, what it follows up. */
export function reasonsOf(item: Item, words: Words, lang: string): Reason[] {
  if (item.why) {
    const signals = (item.signals ?? []).map((s) => ({
      icon: signalIcon[s.kind],
      short: shortOf(s.kind, item, words),
      text: s.text,
      weight: s.weight,
    }))
    const stated = signals.find((s) => s.text === item.why)
    const first: Reason = stated ?? {
      icon: item.reason ? signalIcon[item.reason] : 'sparkles',
      short: item.reason ? shortOf(item.reason, item, words) : words.short.chosen,
      text: item.why,
    }
    return [first, ...signals.filter((s) => s !== stated)]
  }
  const all: Reason[] = []
  if (item.later) {
    const back =
      item.later === 'someday'
        ? ''
        : new Date(item.later).toLocaleString(lang, { weekday: 'short', hour: '2-digit', minute: '2-digit' })
    all.push({
      icon: 'clock',
      short: back || words.short.someday,
      text: back ? words.backAt(back) : words.whenTime,
    })
  }
  // With its versions, its row says how many sources and opens them.
  if (item.covered && !item.versions)
    all.push({
      icon: signalIcon.covered,
      short: shortOf('covered', item, words),
      text: words.coveredBy(item.covered),
    })
  if (item.byRule) all.push({ icon: signalIcon.rule, short: item.byRule, text: words.byRule(item.byRule) })
  if (item.echo)
    all.push({ icon: signalIcon.echo, short: shortOf('echo', item, words), text: words.echoOf(item.echo.title) })
  return all
}

function shortOf(kind: NonNullable<Item['reason']>, item: Item, words: Words): string {
  if (kind === 'covered') return words.short.covered(item.covered ?? 1)
  if (kind === 'rule') return item.byRule || words.short.rule
  return words.short[kind]
}
