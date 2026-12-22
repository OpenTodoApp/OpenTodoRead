import { useState } from 'react'
import { markdownSource, plainText } from '../ui'

/** Which links go along with a copied summary, remembered on this device. */
export interface CopyLinks {
  original: boolean
  read: boolean
}

const key = 'otr.summary-links'

function read(): CopyLinks {
  try {
    const c = JSON.parse(localStorage.getItem(key) ?? '{}') as Record<string, unknown> | null
    return { original: c?.original === true, read: c?.read === true }
  } catch {
    return { original: false, read: false }
  }
}

export function useCopyLinks(): [CopyLinks, (which: keyof CopyLinks) => void] {
  const [links, setLinks] = useState(read)
  function toggle(which: keyof CopyLinks) {
    const next = { ...links, [which]: !links[which] }
    localStorage.setItem(key, JSON.stringify(next))
    setLinks(next)
  }
  return [links, toggle]
}

export type NamedLink = { name: string; url: string }

/** The summary as text, then each link on its line. */
export const asText = (summary: string, links: NamedLink[]) =>
  [plainText(summary), links.map((l) => `${l.name}: ${l.url}`).join('\n')].filter(Boolean).join('\n\n')

/** The summary's Markdown, then the links on one line. A parenthesis in an address would close the link early. */
export const asMarkdown = (summary: string, links: NamedLink[]) =>
  [
    markdownSource(summary),
    links.map((l) => `[${l.name}](${l.url.replace(/\(/g, '%28').replace(/\)/g, '%29')})`).join(' · '),
  ]
    .filter(Boolean)
    .join('\n\n')
