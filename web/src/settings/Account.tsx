import { useState, type FormEvent, type ReactNode } from 'react'
import { api, Refusal, type Person } from '../api'
import type { Words } from '../i18n/words'
import { Dialog } from '../reader/Dialog'
import { Button, Face, Field, Problem, SettingRow, SettingsSection } from '../ui'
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
  onSave,
  onClose,
  children,
}: {
  title: string
  words: Words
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
            {words.save}
          </Button>
        </div>
      </form>
    </Dialog>
  )
}

/** What a setting is now: a long name or address goes on the next line, whole. */
const Value = ({ children }: { children: string }) => <span className="break-words">{children}</span>

export function Account({
  words,
  me,
  demo,
  onMe,
  onNote,
  onOut,
}: Omit<PageProps, 'onFail'> & { onMe: (me: Person) => void; onOut: () => void }) {
  const [changing, setChanging] = useState<'face' | 'name' | 'email' | 'password'>()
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
              description={words.passwordLine}
              control={change('password', words.changePassword)}
              inline
            />
          </>
        )}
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
