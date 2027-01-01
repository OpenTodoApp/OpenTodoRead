import { LINKS } from '../links'

/** The pages of the guide, in its order: docs/guide/<page>.md and docs/guide/it/<page>.md. */
export const PAGES = [
  'five',
  'fronts',
  'deciding',
  'listen',
  'time',
  'explore',
  'library',
  'memory',
  'galaxy',
  'atlas',
  'collections',
  'tables',
  'watchers',
  'sources',
  'newsletters',
  'rules',
  'search',
  'ai',
  'agents',
  'apps',
  'opentodo',
  'services',
  'statistics',
  'themes',
  'phone',
  'account',
] as const
export type GuidePage = (typeof PAGES)[number]

/** The same page on the website, in English. */
export const onWebsite = (page?: GuidePage) => `${LINKS.guide}${page ? `${page}/` : ''}`
