import { useEffect, useState } from 'react'
import { api, type Mute } from '../api'
import { MuteDialog } from '../reader/MuteDialog'
import { shortDay } from '../reader/place'
import { Button, SettingRow, SettingsSection } from '../ui'
import type { PageProps } from './page'

/** What is muted: each subject with when it ends, how many articles it hides, and a way to end it now. */
export function Muted({ words, onNote, onFail }: Pick<PageProps, 'words' | 'onNote' | 'onFail'>) {
  const lang = document.documentElement.lang || 'en'
  const [mutes, setMutes] = useState<Mute[]>()
  const [adding, setAdding] = useState(false)

  const load = () => api.mutes().then((r) => setMutes(r.mutes), onFail)
  useEffect(() => {
    void load()
    // Once, when the page opens: onFail is a new function on every render of the settings.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  function ends(m: Mute): string {
    return m.until ? words.mutedUntil(shortDay(new Date(m.until), lang)) : words.muteTimes.always
  }

  function end(m: Mute) {
    api.endMute(m.id).then(({ back }) => {
      setMutes((all) => all?.filter((x) => x.id !== m.id))
      onNote(words.muteEnded(back))
    }, onFail)
  }

  return (
    <SettingsSection title={words.muted} description={words.mutedLine}>
      {mutes?.map((m) => (
        <SettingRow
          key={m.id}
          label={m.words}
          description={`${ends(m)} · ${words.mutedHidden(m.hidden)}`}
          control={
            <Button size="sm" aria-label={words.endMuteOf(m.words)} onClick={() => end(m)}>
              {words.endMute}
            </Button>
          }
          inline
        />
      ))}
      <div className="py-3">
        <Button size="sm" onClick={() => setAdding(true)}>
          {words.muteSubject}
        </Button>
      </div>
      {adding && (
        <MuteDialog
          words={words}
          onClose={() => setAdding(false)}
          onMuted={(m) => {
            setAdding(false)
            onNote(words.mutedNow(m.hidden))
            void load()
          }}
        />
      )}
    </SettingsSection>
  )
}
