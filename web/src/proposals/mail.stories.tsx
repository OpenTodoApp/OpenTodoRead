import type { Meta, StoryObj } from '@storybook/react-vite'
import { useState, type ReactNode } from 'react'
import { Button, Field, Icon, Select, Switch } from '../ui'
import { SourceAvatar } from '../sources/parts'

// Proposals for mail as a source. Newsletters are a feed that arrives by mail; the maintainer asked that people can
// read them in Read through IMAP, as OpenTodo reads mail for "Email to task" (docs/email.md there). Each proposal is
// the "Posta" side of "Aggiungi una fonte" on the Sources page, and every followed newsletter becomes a source like the
// others (folder, health, the five, the memory). They differ in what Read may look at: A only the senders you pick from
// your mailbox, B only an address made for Read, C one folder you fill with your own mail rules. "La newsletter in Read"
// is shared by all: how a newsletter looks in the list and in the article. Shots: `make proposal-shots NAME=mail`.
const meta: Meta = { title: 'Proposals/mail', parameters: { layout: 'fullscreen' } }
export default meta

type Sender = {
  name: string
  address: string
  perWeek: string
  last: string
  following?: boolean
}

const senders: Sender[] = [
  {
    name: 'Stratechery',
    address: 'email@stratechery.com',
    perWeek: '4 a settimana',
    last: 'Il nuovo accordo tra Apple e Google',
  },
  {
    name: 'Il Post · Charlie',
    address: 'charlie@ilpost.it',
    perWeek: '1 a settimana',
    last: 'I giornali e l’intelligenza artificiale, un anno dopo',
  },
  {
    name: 'Pragmatic Engineer',
    address: 'pragmaticengineer@substack.com',
    perWeek: '2 a settimana',
    last: 'Come si lavora dentro un team di 5 persone',
  },
  {
    name: 'Morning Brew',
    address: 'crew@morningbrew.com',
    perWeek: '5 a settimana',
    last: 'Il mercato apre in rialzo',
  },
  {
    name: 'Golang Weekly',
    address: 'go@cooperpress.com',
    perWeek: '1 a settimana',
    last: 'Go 1.26 è uscito',
    following: true,
  },
]

/** The Add a source panel as it opens on the Sources page, with the Web and Posta tabs. */
function Panel({ children, step }: { children: ReactNode; step?: string }) {
  return (
    <div className="min-h-dvh bg-canvas">
      <div className="mx-auto flex max-w-[40rem] flex-col gap-5 px-4 pt-6 pb-16 lg:pt-12">
        <div className="flex flex-col gap-5 rounded-card border border-default bg-surface p-5 shadow-2 lg:p-6">
          <div className="flex items-center justify-between gap-3">
            <h1 className="text-h3 font-semibold text-strong">Aggiungi una fonte</h1>
            <Button variant="ghost" size="sm" className="ui-btn--icon" aria-label="Chiudi">
              <Icon name="x" />
            </Button>
          </div>
          <div role="tablist" className="flex gap-1 rounded-control bg-sunken p-1 text-meta">
            <span
              role="tab"
              aria-selected="false"
              className="flex flex-1 items-center justify-center gap-1.5 py-1.5 text-muted"
            >
              <Icon name="rss" size="xs" />
              Un sito
            </span>
            <span
              role="tab"
              aria-selected="true"
              className="flex flex-1 items-center justify-center gap-1.5 rounded-control bg-surface py-1.5 font-medium text-strong shadow-1"
            >
              <Icon name="mail" size="xs" />
              Newsletter
            </span>
          </div>
          {step && <p className="text-hint font-medium text-muted">{step}</p>}
          {children}
        </div>
      </div>
    </div>
  )
}

function Promise({ icon, children }: { icon: 'shield-check' | 'eye' | 'key-round' | 'inbox'; children: ReactNode }) {
  return (
    <p className="flex items-start gap-2 text-meta text-default">
      <Icon name={icon} size="sm" className="mt-0.5 shrink-0 text-muted" />
      <span>{children}</span>
    </p>
  )
}

/** Connecting a mailbox: an address, then the server guessed from it, and an app password. Shared by A and C. */
function Connect({ folder }: { folder?: boolean }) {
  return (
    <>
      <p className="text-body text-default">
        Le newsletter arrivano per posta. Read legge la tua casella con IMAP, come fa OpenTodo, e ogni newsletter
        diventa una fonte.
      </p>
      <Field label="Indirizzo" value="nome@fastmail.com" onChange={() => {}} />
      <div className="flex flex-col gap-1">
        <p className="flex items-center gap-2 text-meta text-default">
          <Icon name="check" size="sm" className="text-success" />
          Server trovato: <span className="font-medium text-strong">imap.fastmail.com</span>
          <button type="button" className="cursor-pointer text-accent hover:underline">
            Cambia
          </button>
        </p>
      </div>
      <Field
        label="Password per le app"
        hint="Non la password della posta: una creata apposta, che puoi revocare. Fastmail › Impostazioni › Password e sicurezza."
        value="••••••••••••••••"
        onChange={() => {}}
        type="password"
      />
      {folder && (
        <label className="flex flex-col gap-1.5 text-meta font-medium text-default">
          Cartella da leggere
          <Select value="Newsletter" onChange={() => {}}>
            <option>Newsletter</option>
            <option>INBOX</option>
            <option>Archivio</option>
          </Select>
        </label>
      )}
      <div className="flex flex-col gap-2 rounded-card bg-sunken p-3">
        <Promise icon="key-round">
          La password resta sul tuo server, fuori dal database, e nessuna API la restituisce.
        </Promise>
        <Promise icon="shield-check">Read non scrive, non invia e non cancella mai niente nella tua posta.</Promise>
      </div>
      <div className="flex justify-end gap-2">
        <Button>Annulla</Button>
        <Button variant="primary">Collega</Button>
      </div>
    </>
  )
}

function SenderRow({ s, picked, onPick }: { s: Sender; picked: boolean; onPick: () => void }) {
  return (
    <li>
      <label className="flex min-h-14 cursor-pointer items-center gap-3 rounded-control px-2 py-2 hover:bg-hover">
        <input
          type="checkbox"
          checked={picked || !!s.following}
          disabled={s.following}
          onChange={onPick}
          className="size-4 shrink-0 accent-[var(--ot-accent)]"
        />
        <SourceAvatar name={s.name} />
        <span className="flex min-w-0 flex-1 flex-col">
          <span className="flex min-w-0 items-baseline gap-2">
            <span className="truncate text-body font-medium text-strong">{s.name}</span>
            <span className="shrink-0 text-meta text-muted">{s.following ? 'già la segui' : s.perWeek}</span>
          </span>
          <span className="truncate text-meta text-muted">«{s.last}»</span>
        </span>
      </label>
    </li>
  )
}

/** A · Chi ti scrive (recommended): connect the mailbox you already use; Read finds the senders that look like
 * newsletters (they carry a List-Unsubscribe or List-Id header) in the last 30 days and you pick which to follow. Read
 * fetches only mail from the senders you picked; anything else is never downloaded. */
function SendersPage() {
  const [picked, setPicked] = useState<string[]>(['email@stratechery.com', 'charlie@ilpost.it'])
  const toggle = (a: string) => setPicked((p) => (p.includes(a) ? p.filter((x) => x !== a) : [...p, a]))
  return (
    <Panel step="2 di 2 · Scegli chi leggere qui">
      <p className="text-body text-default">
        Negli ultimi 30 giorni ti hanno scritto 5 newsletter. Scegli quelle da leggere in Read: le altre mail non le
        apriamo nemmeno.
      </p>
      <ul className="-mx-2 flex flex-col">
        {senders.map((s) => (
          <SenderRow key={s.address} s={s} picked={picked.includes(s.address)} onPick={() => toggle(s.address)} />
        ))}
      </ul>
      <div className="flex flex-col gap-2 rounded-card bg-sunken p-3">
        <Promise icon="eye">
          Read riconosce una newsletter dal link per disiscriversi. Le tue mail personali non compaiono qui.
        </Promise>
        <Promise icon="inbox">Le nuove newsletter che arrivano te le proponiamo in Fonti, una alla volta.</Promise>
      </div>
      <div className="flex items-center justify-between gap-2">
        <Field label="Cartella" value="Newsletter" onChange={() => {}} className="max-w-[12rem]" />
        <Button variant="primary">Segui {picked.length} newsletter</Button>
      </div>
    </Panel>
  )
}

export const A_ChiTiScrive: StoryObj = {
  name: 'A · Chi ti scrive (consigliata)',
  render: () => <SendersPage />,
}

export const A_Collega: StoryObj = {
  name: 'A · Collega la posta',
  render: () => (
    <Panel step="1 di 2 · Collega la posta">
      <Connect />
    </Panel>
  ),
}

/** B · Un indirizzo per Read: the server owner gives Read one mailbox, as OpenTodo does; each person gets a secret
 * address and uses it to subscribe. Read never sees the person's own mailbox. Every newsletter that arrives there
 * becomes a source on its own, or waits to be confirmed. */
function AddressPage() {
  const [auto, setAuto] = useState(true)
  return (
    <Panel>
      <p className="text-body text-default">
        Iscriviti alle newsletter con questo indirizzo: arrivano qui invece che nella tua posta.
      </p>
      <div className="flex items-center gap-2 rounded-card border border-default bg-sunken px-3 py-3">
        <Icon name="mail" size="sm" className="shrink-0 text-accent" />
        <span className="min-w-0 flex-1 truncate font-mono text-body text-strong">read+k3f9w2q7@example.com</span>
        <Button size="sm">Copia</Button>
      </div>
      <Switch
        checked={auto}
        onChange={setAuto}
        label="Segui da sola ogni nuova newsletter"
        description="Se la spegni, ogni nuova newsletter aspetta in Fonti che tu dica sì."
      />
      <div className="flex flex-col gap-1">
        <p className="text-meta font-medium text-default">Arrivate finora</p>
        <ul className="flex flex-col divide-y divide-soft">
          {senders.slice(0, 3).map((s) => (
            <li key={s.address} className="flex min-h-12 items-center gap-3 py-2">
              <SourceAvatar name={s.name} />
              <span className="flex min-w-0 flex-1 flex-col">
                <span className="truncate text-body text-strong">{s.name}</span>
                <span className="truncate text-meta text-muted">{s.perWeek}</span>
              </span>
              <span className="text-meta text-muted">in Newsletter</span>
            </li>
          ))}
        </ul>
      </div>
      <div className="flex flex-col gap-2 rounded-card bg-sunken p-3">
        <Promise icon="shield-check">
          L’indirizzo è segreto: chi non lo conosce non può scriverti qui. Puoi cambiarlo quando vuoi.
        </Promise>
        <Promise icon="key-round">Serve che chi gestisce il server abbia dato a Read una casella di posta.</Promise>
      </div>
      <div className="flex justify-between gap-2">
        <Button variant="ghost">Nuovo indirizzo</Button>
        <Button variant="primary">Fatto</Button>
      </div>
    </Panel>
  )
}

export const B_Indirizzo: StoryObj = {
  name: 'B · Un indirizzo per Read',
  render: () => <AddressPage />,
}

/** C · Una cartella: connect the mailbox and name one folder, filled by the person's own mail rules; Read reads all of
 * it, and each sender becomes a source on its own. */
function FolderPage() {
  const [after, setAfter] = useState('read')
  return (
    <Panel step="Collega la posta e scegli una cartella">
      <Connect folder />
      <div className="flex flex-col gap-2 border-t border-soft pt-4">
        <label className="flex flex-col gap-1.5 text-meta font-medium text-default">
          Dopo averle prese
          <Select value={after} onChange={(e) => setAfter(e.target.value)}>
            <option value="leave">Lasciale come sono</option>
            <option value="read">Segnale come lette</option>
            <option value="move">Spostale in Read/Lette</option>
          </Select>
        </label>
        <p className="text-meta text-muted">
          Nella cartella Newsletter ci sono 38 mail da 6 mittenti. Ognuno diventa una fonte.
        </p>
      </div>
    </Panel>
  )
}

export const C_Cartella: StoryObj = {
  name: 'C · Una cartella',
  render: () => <FolderPage />,
}

/** Shared: a newsletter in the list (the mail icon beside the source) and in the article: who wrote it, read it on the
 * web, unsubscribe, and the mail's images only once asked. */
function InRead() {
  return (
    <div className="min-h-dvh bg-canvas">
      <div className="mx-auto flex max-w-[44rem] flex-col gap-8 px-4 pt-6 pb-16 lg:pt-12">
        <ul className="flex flex-col divide-y divide-soft rounded-card border border-soft bg-surface">
          {[
            { s: senders[0], t: 'Il nuovo accordo tra Apple e Google', m: '9 min', mail: true },
            {
              s: { name: 'Quanta Magazine' },
              t: 'Una nuova dimostrazione del teorema dei quattro colori',
              m: '12 min',
            },
            { s: senders[1], t: 'I giornali e l’intelligenza artificiale, un anno dopo', m: '6 min', mail: true },
          ].map((r) => (
            <li key={r.t} className="flex flex-col gap-1 px-4 py-3">
              <span className="flex items-center gap-1.5 text-meta text-muted">
                {r.mail ? <Icon name="mail" size="xs" /> : <Icon name="rss" size="xs" />}
                {r.s.name} · oggi · {r.m}
              </span>
              <span className="font-serif text-[1.1875rem] text-strong">{r.t}</span>
            </li>
          ))}
        </ul>
        <article className="flex flex-col gap-4">
          <p className="flex items-center gap-1.5 text-meta text-muted">
            <Icon name="mail" size="xs" />
            Stratechery — email@stratechery.com · 21 dicembre 2026
          </p>
          <h1 className="font-serif text-[2rem] leading-tight text-strong">Il nuovo accordo tra Apple e Google</h1>
          <div className="flex flex-wrap items-center gap-2 text-meta">
            <a className="inline-flex items-center gap-1 text-accent hover:underline" href="#web">
              Leggi sul web <Icon name="external-link" size="xs" />
            </a>
            <span className="text-faint">·</span>
            <button type="button" className="cursor-pointer text-muted hover:text-strong">
              Disiscriviti
            </button>
            <span className="text-faint">·</span>
            <button type="button" className="cursor-pointer text-muted hover:text-strong">
              Mostra le immagini
            </button>
          </div>
          <p className="font-serif text-[1.1875rem] leading-[1.7] text-default">
            Il rinnovo dell’accordo sulla ricerca predefinita in Safari dice più di quanto sembri sul futuro dei due
            ecosistemi…
          </p>
        </article>
      </div>
    </div>
  )
}

export const InReadShared: StoryObj = {
  name: 'La newsletter in Read',
  render: () => <InRead />,
}
