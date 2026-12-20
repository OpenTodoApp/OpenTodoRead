import { useEffect, useState } from 'react'
import { api, type Person } from '../api'
import { Button, SettingRow, SettingsSection } from '../ui'
import type { PageProps } from './page'

export function People({ words, onFail }: PageProps) {
  const [people, setPeople] = useState<Person[]>([])
  const [link, setLink] = useState('')
  useEffect(() => {
    api.people().then(
      (r) => setPeople(r.people),
      () => {},
    )
  }, [])
  return (
    <>
      <SettingsSection title={words.members} description={words.peopleBody}>
        {people.map((p) => (
          <SettingRow
            key={p.id}
            label={p.name}
            description={p.email}
            control={
              p.role === 'owner' ? (
                <span className="text-meta text-muted">{words.owner}</span>
              ) : (
                <Button
                  size="sm"
                  onClick={() =>
                    api.removePerson(p.id).then(() => setPeople((list) => list.filter((x) => x.id !== p.id)), onFail)
                  }
                >
                  {words.remove}
                </Button>
              )
            }
            inline
          />
        ))}
      </SettingsSection>
      <SettingsSection title={words.invite}>
        <SettingRow
          label={words.invite}
          description={link ? words.copied : words.peopleBody}
          control={
            link ? (
              <input
                readOnly
                value={link}
                aria-label={words.invite}
                className="ui-input font-mono text-meta"
                onFocus={(e) => e.target.select()}
              />
            ) : (
              <Button size="sm" onClick={() => api.invite().then((r) => setLink(r.link), onFail)}>
                {words.invite}
              </Button>
            )
          }
        />
      </SettingsSection>
    </>
  )
}
