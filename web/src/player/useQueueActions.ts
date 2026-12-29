import type { Item } from '../api'
import type { Words } from '../i18n/words'
import type { IconName } from '../ui'
import { playable } from './queue'
import { usePlayer, useShown } from './usePlayer'
import { useQueue } from './useQueue'

/** What can be done with an item and the queue, for the sheets that name an item's actions; nothing where it has no
 * sound here. */
export function useQueueActions(words: Words, item: Item): { icon: IconName; label: string; run: () => void }[] {
  const { items, queue } = useQueue()
  const player = usePlayer()
  const { now } = useShown(player)
  if (!queue || !player || !playable(player, item)) return []
  const there = items.some((i) => i.id === item.id)
  return [
    ...(now?.item.id === item.id
      ? []
      : [{ icon: 'list-start' as const, label: words.playNext, run: () => queue.add([item], true) }]),
    there
      ? { icon: 'x' as const, label: words.outOfQueue, run: () => queue.leave(item.id) }
      : { icon: 'list-end' as const, label: words.toQueue, run: () => queue.add([item]) },
  ]
}

/** Lines up those of a list that are not heard yet and have a sound here; undefined when there is none. */
export function useQueueAll(list: Item[]): (() => void) | undefined {
  const { items, queue } = useQueue()
  const player = usePlayer()
  useShown(player)
  if (!queue || !player) return
  const there = new Set(items.map((i) => i.id))
  const fresh = list.filter((i) => !i.read && !there.has(i.id) && playable(player, i))
  return fresh.length > 0 ? () => queue.add(fresh) : undefined
}
