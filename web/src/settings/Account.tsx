import { useId, useState, type FormEvent } from 'react'
import { api } from '../api'
import { languagePreference, saveLanguagePreference, type LanguagePreference } from '../i18n/language'
import { Button, Select, SettingRow, SettingsSection } from '../ui'
import type { PageProps } from './page'

export function Account({ words, me, demo, onNote, onFail, onOut }: PageProps & { onOut: () => void }) {
  const [changing, setChanging] = useState(false)
  const [old, setOld] = useState('')
  const [fresh, setFresh] = useState('')
  const oldId = useId()
  const freshId = useId()
  const languageId = useId()

  async function change(e: FormEvent) {
    e.preventDefault()
    try {
      await api.password(old, fresh)
      setOld('')
      setFresh('')
      setChanging(false)
      onNote(words.passwordChanged)
    } catch (err) {
      onFail(err)
    }
  }

  return (
    <>
      <SettingsSection title={words.profile}>
        <SettingRow
          label={words.nameLabel}
          control={<span className="text-body text-default">{me.name}</span>}
          inline
        />
        {!me.demo && (
          <SettingRow label={words.email} control={<span className="text-body text-default">{me.email}</span>} inline />
        )}
        <SettingRow
          label={words.interfaceLanguage}
          htmlFor={languageId}
          control={
            <Select
              id={languageId}
              value={languagePreference()}
              onChange={(e) => {
                try {
                  saveLanguagePreference(e.target.value as LanguagePreference)
                  location.reload()
                } catch (err) {
                  onFail(err)
                }
              }}
            >
              <option value="device">{words.deviceLanguage}</option>
              <option value="en">English</option>
              <option value="it">Italiano</option>
              <option value="uk">Українська</option>
            </Select>
          }
        />
      </SettingsSection>
      {!demo && (
        <SettingsSection title={words.password} description={words.passwordLine}>
          {changing ? (
            <form className="flex flex-col gap-0 divide-y divide-soft" onSubmit={change}>
              <SettingRow
                label={words.oldPassword}
                htmlFor={oldId}
                control={
                  <input
                    id={oldId}
                    className="ui-input"
                    type="password"
                    value={old}
                    onChange={(e) => setOld(e.target.value)}
                    autoComplete="current-password"
                    required
                  />
                }
              />
              <SettingRow
                label={words.newPassword}
                description={words.passwordHint}
                htmlFor={freshId}
                control={
                  <input
                    id={freshId}
                    className="ui-input"
                    type="password"
                    value={fresh}
                    onChange={(e) => setFresh(e.target.value)}
                    autoComplete="new-password"
                    minLength={10}
                    required
                  />
                }
              />
              <div className="flex justify-end gap-2 py-4">
                <Button onClick={() => setChanging(false)}>{words.cancel}</Button>
                <Button variant="primary" type="submit">
                  {words.changePassword}
                </Button>
              </div>
            </form>
          ) : (
            <SettingRow
              label={words.changePassword}
              control={
                <Button size="sm" onClick={() => setChanging(true)}>
                  {words.change}
                </Button>
              }
              inline
            />
          )}
        </SettingsSection>
      )}
      <SettingsSection title={words.session}>
        <SettingRow
          label={words.signOut}
          description={words.signOutLine}
          control={
            <Button size="sm" onClick={() => void api.signOut().finally(onOut)}>
              {words.signOut}
            </Button>
          }
          inline
        />
      </SettingsSection>
    </>
  )
}
