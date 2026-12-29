import type { Item } from '../api'
import { isEpisode } from './episodes'

/** Where the original of an article is: its page, or the file it came from. A newsletter has none. */
export const originalOf = (item: Pick<Item, 'id' | 'url' | 'file'>) => item.url || (item.file ? fileOf(item.id) : '')

/** Whether its pages can be shown as they are: only a PDF has any. */
export const hasPages = (item: Pick<Item, 'file'>) => item.file === 'application/pdf'

/** The file an article came from, as it was brought. */
export const fileOf = (id: number) => `/api/v1/items/${id}/file`

/** Reading the whole text from its page in place of the feed's, or going back to that. None for a file, nor for what is
 * heard or watched, nor while its page is read or has nothing more. */
export function pageTurn(
  item: Item,
  work: string | undefined,
  { onPage, onFeed }: { onPage?: () => void; onFeed?: () => void },
): (() => void) | undefined {
  if (!item.url || item.file || item.video || item.page === 'said' || isEpisode(item)) return
  if (item.page === 'read') return onFeed
  return work === 'reading' || work === 'no-more' ? undefined : onPage
}
