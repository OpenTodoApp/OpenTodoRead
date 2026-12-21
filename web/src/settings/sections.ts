import type { Person } from '../api'
import type { Words } from '../i18n/words'
import type { IconName } from '../ui'

export type SectionId =
  'account' | 'sources' | 'rules' | 'today' | 'opentodo' | 'search' | 'ai' | 'tokens' | 'people' | 'about'

/** A section of the settings: its address, icon, words, and the group it is listed under (as OpenTodo's
 * settingsSections). */
/** line is said in the list; lead, when there is one, opens the section's page instead. */
export type Section = { id: SectionId; icon: IconName; label: string; line: string; lead?: string }
export type Group = { id: string; label: string; sections: Section[] }

/** The groups of sections this person sees: the server's only for the owner, nothing that the demo refuses. */
export function groups(words: Words, me: Person, demo: boolean): Group[] {
  const owner = me.role === 'owner' && !demo
  const list: Group[] = [
    {
      id: 'you',
      label: words.groupYou,
      sections: [{ id: 'account', icon: 'user-round', label: words.account, line: words.accountLine }],
    },
    {
      id: 'reading',
      label: words.groupReading,
      sections: [
        { id: 'sources', icon: 'rss', label: words.sources, line: words.sourcesLine },
        { id: 'rules', icon: 'list-checks', label: words.rules, line: words.rulesLine, lead: words.rulesBody },
        { id: 'today', icon: 'sparkles', label: words.today, line: words.todayLine, lead: words.todayBody },
        ...(demo
          ? []
          : [
              {
                id: 'opentodo' as const,
                icon: 'check' as const,
                label: words.opentodo,
                line: words.opentodoLine,
                lead: words.opentodoBody,
              },
            ]),
      ],
    },
    {
      id: 'ai',
      label: words.groupAI,
      sections: [
        { id: 'search', icon: 'search', label: words.searchSettings, line: words.searchLine },
        { id: 'ai', icon: 'sparkles', label: words.ai, line: words.aiLine },
        ...(demo
          ? []
          : [
              {
                id: 'tokens' as const,
                icon: 'key-round' as const,
                label: words.tokens,
                line: words.tokensLine,
                lead: words.tokensBody,
              },
            ]),
      ],
    },
  ]
  if (owner)
    list.push({
      id: 'server',
      label: words.groupServer,
      sections: [{ id: 'people', icon: 'users', label: words.people, line: words.peopleLine }],
    })
  return list
}

/** About is set apart, at the end of the list, as in OpenTodo. */
export function about(words: Words): Section {
  return { id: 'about', icon: 'heart', label: words.aboutApp, line: words.aboutLine }
}

export function find(words: Words, me: Person, demo: boolean, id?: string): Section | undefined {
  if (id === 'about') return about(words)
  return groups(words, me, demo)
    .flatMap((g) => g.sections)
    .find((s) => s.id === id)
}
