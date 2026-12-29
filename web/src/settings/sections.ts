import type { GuidePage } from '../help/pages'
import type { Words } from '../i18n/words'
import type { IconName } from '../ui'

export type SectionId =
  | 'account'
  | 'appearance'
  | 'keyboard'
  | 'sources'
  | 'rules'
  | 'today'
  | 'notifications'
  | 'opentodo'
  | 'services'
  | 'search'
  | 'listening'
  | 'ai'
  | 'tokens'
  | 'about'

/** A section of the settings: its address, icon, words, and the group it is listed under (as OpenTodo's
 * settingsSections). */
/** line is said in the list; lead, when there is one, opens the section's page instead; help is its page of the guide. */
export type Section = { id: SectionId; icon: IconName; label: string; line: string; lead?: string; help?: GuidePage }
export type Group = { id: string; label: string; sections: Section[] }

/** The groups of sections: nothing that the demo refuses. */
export function groups(words: Words, demo: boolean): Group[] {
  return [
    {
      id: 'you',
      label: words.groupYou,
      sections: [
        { id: 'account', icon: 'user-round', label: words.account, line: words.accountLine, help: 'account' },
        { id: 'appearance', icon: 'palette', label: words.appearance, line: words.appearanceLine, help: 'themes' },
        { id: 'keyboard', icon: 'keyboard', label: words.keyboard, line: words.keyboardLine, help: 'deciding' },
      ],
    },
    {
      id: 'reading',
      label: words.groupReading,
      sections: [
        { id: 'sources', icon: 'rss', label: words.sources, line: words.sourcesLine, help: 'sources' },
        {
          id: 'rules',
          icon: 'list-checks',
          label: words.rules,
          line: words.rulesLine,
          help: 'rules',
        },
        {
          id: 'today',
          icon: 'sparkles',
          label: words.today,
          line: words.todayLine,
          lead: words.todayBody,
          help: 'five',
        },
        ...(demo
          ? []
          : [
              {
                id: 'notifications' as const,
                icon: 'bell' as const,
                label: words.notifications,
                line: words.notificationsLine,
                help: 'watchers' as const,
              },
              {
                id: 'opentodo' as const,
                icon: 'check' as const,
                label: words.opentodo,
                line: words.opentodoLine,
                lead: words.opentodoBody,
                help: 'opentodo' as const,
              },
              {
                id: 'services' as const,
                icon: 'upload' as const,
                label: words.services,
                line: words.servicesLine,
                help: 'services' as const,
              },
            ]),
      ],
    },
    {
      id: 'ai',
      label: words.groupAI,
      sections: [
        { id: 'search', icon: 'search', label: words.searchSettings, line: words.searchLine, help: 'search' },
        { id: 'ai', icon: 'sparkles', label: words.ai, line: words.aiLine, help: 'ai' },
        ...(demo
          ? []
          : [
              {
                id: 'listening' as const,
                icon: 'headphones' as const,
                label: words.listening,
                line: words.listeningLine,
                help: 'sources' as const,
              },
              {
                id: 'tokens' as const,
                icon: 'plug' as const,
                label: words.tokens,
                line: words.tokensLine,
                lead: words.tokensBody,
                help: 'agents' as const,
              },
            ]),
      ],
    },
  ]
}

/** About is set apart, at the end of the list, as in OpenTodo. */
export function about(words: Words): Section {
  return { id: 'about', icon: 'heart', label: words.aboutApp, line: words.aboutLine }
}

export function find(words: Words, demo: boolean, id?: string): Section | undefined {
  if (id === 'about') return about(words)
  return groups(words, demo)
    .flatMap((g) => g.sections)
    .find((s) => s.id === id)
}
