import { Fragment, useEffect, useState } from 'react'
import { ARROWS, give, holder, sectionsFrom, type OwnKeys, type ShortcutId } from '../keys/shortcuts'
import { keyOf } from '../keys/press'
import { cap } from '../keys/ShortcutKeys'
import { useShortcuts } from '../keys/useKeys'
import { changeAppearance, useAppearance } from '../theme/appearance'
import { Button, Icon, Kbd, SettingRow, SettingsSection } from '../ui'
import type { PageProps } from './page'

/** At most this many keys for one shortcut. The server takes 6. */
const MOST = 4
/** How long g waits for the letter after it, as when it is used. */
const WAIT = 800

/** Settings › Keyboard: every shortcut, with the keys that do it. A key is added by pressing it and taken away by
 * pressing its cap; each means one thing where it works. */
export function Keyboard({ words, onNote, onFail }: PageProps) {
  const own: OwnKeys = useAppearance()?.keys ?? {}
  const shortcuts = useShortcuts()
  /** The shortcut that waits for its new key. */
  const [asking, setAsking] = useState<ShortcutId>()
  const change = (keys: OwnKeys) => void changeAppearance({ keys: keys as Record<string, string[]> }).catch(onFail)

  function add(id: ShortcutId, key: string) {
    setAsking(undefined)
    const now = shortcuts.find((s) => s.id === id)!.keys
    if (now.includes(key)) return
    const had = holder(own, id, key)
    if (had?.id === 'commands') return
    change(give(own, id, [...now, key]))
    if (had) onNote(words.keyMoved(cap(key, words), words.shortcuts[had.id]))
  }

  return (
    <>
      <SettingsSection title={words.keySchemes}>
        <SettingRow
          label={words.keyArrows}
          description={words.keyArrowsLine}
          control={
            <Button size="sm" onClick={() => change({ ...own, ...ARROWS })}>
              {words.keyArrowsUse}
            </Button>
          }
          inline
        />
        {Object.keys(own).length > 0 && (
          <SettingRow
            label={words.keyFirst}
            control={
              <Button size="sm" onClick={() => change({})}>
                {words.keyReset}
              </Button>
            }
            inline
          />
        )}
      </SettingsSection>
      {sectionsFrom().map((section) => (
        <SettingsSection key={section} title={words.shortcutSections[section]}>
          {shortcuts
            .filter((s) => s.section === section)
            .map((s) => {
              const name = words.shortcuts[s.id]
              const fixed = s.id === 'commands'
              return (
                <SettingRow
                  key={s.id}
                  label={name}
                  control={
                    <span className="flex flex-wrap items-center justify-end gap-1.5">
                      {asking === s.id ? (
                        <Press words={words} onKey={(key) => add(s.id, key)} onStop={() => setAsking(undefined)} />
                      ) : (
                        <>
                          {s.keys.length === 0 && <span className="text-meta text-muted">{words.keyNone}</span>}
                          {s.keys.map((k) => {
                            const said = k.split(' ').map((x) => cap(x, words))
                            return fixed ? (
                              <Kbd key={k}>{said}</Kbd>
                            ) : (
                              <button
                                key={k}
                                type="button"
                                aria-label={words.keyRemove(said.join(' '), name)}
                                onClick={() =>
                                  change(
                                    give(
                                      own,
                                      s.id,
                                      s.keys.filter((x) => x !== k),
                                    ),
                                  )
                                }
                                className="group inline-flex min-h-6 cursor-pointer items-center gap-1 rounded-chip px-0.5 hover:bg-hover pointer-coarse:min-h-11 pointer-coarse:px-1.5"
                              >
                                {said.map((x) => (
                                  <Fragment key={x}>
                                    <Kbd>{x}</Kbd>{' '}
                                  </Fragment>
                                ))}
                                <Icon name="x" size="xs" className="text-quiet group-hover:text-strong" />
                              </button>
                            )
                          })}
                          {!fixed && s.keys.length < MOST && (
                            <Button
                              variant="ghost"
                              size="sm"
                              className="ui-btn--icon"
                              aria-label={words.keyAdd(name)}
                              onClick={() => setAsking(s.id)}
                            >
                              <Icon name="plus" />
                            </Button>
                          )}
                        </>
                      )}
                    </span>
                  }
                  inline
                />
              )
            })}
        </SettingsSection>
      ))}
    </>
  )
}

/** Waits for a key. Escape, Tab or a press elsewhere leaves it. g waits a moment for the letter after it, and means
 * nothing alone. */
function Press({
  words,
  onKey,
  onStop,
}: {
  words: PageProps['words']
  onKey: (key: string) => void
  onStop: () => void
}) {
  const [g, setG] = useState(false)
  useEffect(() => {
    const t = g ? setTimeout(() => setG(false), WAIT) : undefined
    const down = (e: KeyboardEvent) => {
      if (e.key === 'Tab') return onStop()
      const key = keyOf(e)
      if (!key) return
      e.preventDefault()
      e.stopImmediatePropagation()
      if (key === 'Esc') onStop()
      else if (g) onKey(`g ${key}`)
      else if (key === 'g') setG(true)
      else onKey(key)
    }
    addEventListener('keydown', down, true)
    addEventListener('pointerdown', onStop)
    return () => {
      clearTimeout(t)
      removeEventListener('keydown', down, true)
      removeEventListener('pointerdown', onStop)
    }
  }, [g, onKey, onStop])
  return (
    <span role="status" className="flex min-h-8 items-center gap-1.5 text-meta text-accent">
      {g ? (
        <>
          <Kbd>g</Kbd> {words.keyThen}…
        </>
      ) : (
        words.keyPress
      )}
    </span>
  )
}
