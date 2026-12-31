import type { FamilyApp } from '../api'
import type { Words } from '../i18n/words'
import { AppMark, hasMark, type MarkedApp } from '../ui'

/** Their names, which are never translated. */
const names: Record<MarkedApp, string> = {
  opentodo: 'OpenTodo',
  family: 'OpenTodo Family',
  read: 'OpenTodo Read',
  wall: 'OpenTodo Wall',
}

/** The apps this version can draw, each with its name, and its host when the same app is there twice. */
function named(apps: FamilyApp[]) {
  const known = apps.flatMap(({ app, url }) => (hasMark(app) ? [{ app, url }] : []))
  return known.map((a) => ({
    ...a,
    name: known.some((b) => b !== a && b.app === a.app) ? `${names[a.app]} (${new URL(a.url).host})` : names[a.app],
  }))
}

/** The person's other apps of the family, as icons at the foot of the sidebar, or stacked in its strip: ordinary links,
 * in the same tab. As OpenTodo's (its app/YourApps.tsx); nothing without another app. */
export function YourApps({ apps, words, strip = false }: { apps: FamilyApp[]; words: Words; strip?: boolean }) {
  const shown = named(apps)
  if (!shown.length) return null
  return (
    <nav aria-label={words.yourApps} className={`flex gap-0.5 pb-1 ${strip ? 'flex-col items-center' : 'flex-wrap'}`}>
      {shown.map((a) => (
        <a
          key={a.url}
          href={a.url}
          referrerPolicy="no-referrer"
          aria-label={a.name}
          data-tip-side={strip ? 'right' : undefined}
          className="flex h-8 w-9 items-center justify-center rounded-control text-default hover:bg-hover max-lg:size-11"
        >
          <AppMark app={a.app} />
        </a>
      ))}
    </nav>
  )
}
