import { useId, useState, type FormEvent, type ReactNode } from 'react'
import { api, Refusal, type Person } from '../api'
import { languagePreference, saveLanguagePreference, type LanguagePreference } from '../i18n/language'
import type { Words } from '../i18n/words'
import { Dialog } from '../reader/Dialog'
import { Button, Face, Field, Problem, Select, SettingRow, SettingsSection } from '../ui'
import { canConnect, useEnded } from '../signin'
import { FaceDialog } from './FaceDialog'
import type { PageProps } from './page'

/** Why a change was refused, in the person's language. */
function why(e: unknown, words: Words): string {
  if (!(e instanceof Refusal) || !e.message) return words.offline
  if (e.code === 'wrong_password' || e.code === 'wrong_sign_in') return words.wrongPassword
  if (e.code === 'email') return words.notAnEmail
  return e.message
}

/** One thing to change: its fields, and what went wrong beside them. It closes only once the change is made. */
function Change({
  title,
  words,
  action = words.save,
  onSave,
  onClose,
  children,
}: {
  title: string
  words: Words
  /** What the button that makes the change says. */
  action?: string
  onSave: (values: Record<string, string>) => Promise<void>
  onClose: () => void
  children: ReactNode
}) {
  const [problem, setProblem] = useState('')
  const [busy, setBusy] = useState(false)
  async function save(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const values = Object.fromEntries([...new FormData(e.currentTarget)].map(([k, v]) => [k, String(v)]))
    setBusy(true)
    setProblem('')
    try {
      await onSave(values)
      onClose()
    } catch (err) {
      setProblem(why(err, words))
      setBusy(false)
    }
  }
  return (
    <Dialog title={title} words={words} onClose={onClose}>
      <form className="flex flex-col gap-4" onSubmit={(e) => void save(e)}>
        {children}
        <Problem>{problem}</Problem>
        <div className="flex justify-end gap-2">
          <Button onClick={onClose}>{words.cancel}</Button>
          <Button variant="primary" type="submit" disabled={busy}>
            {action}
          </Button>
        </div>
      </form>
    </Dialog>
  )
}

/** What a setting is now: a long name or address goes on the next line, whole. */
const Value = ({ children }: { children: string }) => <span className="break-words">{children}</span>

/** The language of the app on this device. The words are read when it opens, so choosing another opens it again. */
function Language({ words, onNote }: Pick<PageProps, 'words' | 'onNote'>) {
  const id = useId()
  function choose(to: LanguagePreference) {
    try {
      saveLanguagePreference(to)
      location.reload()
    } catch {
      onNote(words.languageNotKept)
    }
  }
  return (
    <SettingRow
      label={words.interfaceLanguage}
      htmlFor={id}
      control={
        <Select
          id={id}
          defaultValue={languagePreference()}
          onChange={(e) => choose(e.target.value as LanguagePreference)}
        >
          <option value="device">{words.deviceLanguage}</option>
          <option value="en">English</option>
          <option value="it">Italiano</option>
          <option value="uk">Українська</option>
          <option value="ru">Русский</option>
        </Select>
      }
    />
  )
}

export function Account({
  words,
  me,
  demo,
  onMe,
  onNote,
  onOut,
}: Omit<PageProps, 'onFail'> & { onMe: (me: Person) => void; onOut: () => void }) {
  const [changing, setChanging] = useState<'face' | 'name' | 'email' | 'password' | 'sso'>()
  const { sso } = me
  const ended = useEnded(words)
  const close = () => setChanging(undefined)
  const change = (what: typeof changing, label: string) => (
    <Button size="sm" aria-label={label} onClick={() => setChanging(what)}>
      {words.change}
    </Button>
  )
  const changed = (now: Person, note: string) => {
    onMe(now)
    onNote(note)
  }

  return (
    <>
      <SettingsSection title={words.profile}>
        <div className="flex items-center gap-4 py-4">
          <Face of={me} size="lg" />
          <span className="min-w-0 flex-1 text-body font-medium text-strong">{words.yourPicture}</span>
          {!demo && change('face', words.changePicture)}
        </div>
        <SettingRow
          label={words.nameLabel}
          description={<Value>{me.name}</Value>}
          control={!demo && change('name', words.changeName)}
          inline
        />
        {!demo && (
          <>
            <SettingRow
              label={words.email}
              description={<Value>{me.email}</Value>}
              control={change('email', words.changeEmail)}
              inline
            />
            <SettingRow
              label={words.password}
              description={sso?.connected && sso.only ? words.ssoOnly(sso.name) : words.passwordLine}
              control={change('password', words.changePassword)}
              inline
            />
            {sso && (
              <SettingRow
                label={words.signInWith(sso.name)}
                description={
                  <>
                    <Value>{sso.connected ? sso.as || words.ssoOn : words.ssoOff}</Value>
                    {ended && <Problem>{words.ssoEnded[ended]}</Problem>}
                  </>
                }
                control={
                  (sso.connected || canConnect()) && (
                    <Button
                      size="sm"
                      aria-label={(sso.connected ? words.disconnectSSO : words.connectSSO)(sso.name)}
                      onClick={() => setChanging('sso')}
                    >
                      {sso.connected ? words.ssoDisconnect : words.ssoConnect}
                    </Button>
                  )
                }
                inline
              />
            )}
          </>
        )}
        <Language words={words} onNote={onNote} />
      </SettingsSection>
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
      {changing === 'face' && (
        <FaceDialog
          words={words}
          me={me}
          onClose={close}
          onDone={(now) => {
            changed(now, words.pictureChanged)
            close()
          }}
        />
      )}
      {changing === 'name' && (
        <Change
          title={words.changeName}
          words={words}
          onClose={close}
          onSave={async (v) => changed((await api.rename(v.name)).me, words.nameChanged)}
        >
          <Field
            label={words.nameLabel}
            name="name"
            defaultValue={me.name}
            autoComplete="name"
            maxLength={60}
            required
            data-focus
          />
        </Change>
      )}
      {changing === 'email' && (
        <Change
          title={words.changeEmail}
          words={words}
          onClose={close}
          onSave={async (v) => {
            const { me: now } = await api.changeEmail(v.email, v.password)
            changed(now, words.emailChanged(now.email))
          }}
        >
          <Field label={words.newEmail} name="email" type="email" autoComplete="email" required data-focus />
          <Field
            label={words.yourPassword}
            hint={words.emailHint}
            name="password"
            type="password"
            autoComplete="current-password"
            required
          />
        </Change>
      )}
      {changing === 'sso' && sso && (
        <Change
          title={(sso.connected ? words.disconnectSSO : words.connectSSO)(sso.name)}
          words={words}
          action={sso.connected ? words.ssoDisconnect : words.continueWith(sso.name)}
          onClose={close}
          onSave={async (v) => {
            if (sso.connected) changed((await api.disconnectSSO(v.password)).me, words.ssoDisconnected)
            else location.assign((await api.connectSSO(v.password)).url)
          }}
        >
          <Field
            label={words.yourPassword}
            hint={sso.connected ? words.disconnectSSOHint : undefined}
            name="password"
            type="password"
            autoComplete="current-password"
            required
            data-focus
          />
        </Change>
      )}
      {changing === 'password' && (
        <Change
          title={words.changePassword}
          words={words}
          onClose={close}
          onSave={async (v) => {
            await api.password(v.old, v.fresh)
            onNote(words.passwordChanged)
          }}
        >
          <Field
            label={words.oldPassword}
            name="old"
            type="password"
            autoComplete="current-password"
            required
            data-focus
          />
          <Field
            label={words.newPassword}
            hint={words.passwordHint}
            name="fresh"
            type="password"
            autoComplete="new-password"
            minLength={10}
            required
          />
        </Change>
      )}
    </>
  )
}
