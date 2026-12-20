import type { Meta, StoryObj } from '@storybook/react-vite'
import { Button, Chip, Field, Icon, Kbd, Notice, Problem, SaveBar } from '.'

const meta: Meta = { title: 'Primitives/All' }
export default meta

export const Buttons: StoryObj = {
  render: () => (
    <div className="flex flex-wrap items-center gap-2">
      <Button variant="primary">Salva · Prova</Button>
      <Button>Segna da leggere</Button>
      <Button variant="ghost" aria-label="Cerca">
        <Icon name="search" />
      </Button>
      <Button variant="ghost" aria-pressed="true">
        <Icon name="star" /> Salvato
      </Button>
      <Button variant="link">Apri l’originale</Button>
      <Button variant="danger">Rimuovi</Button>
      <Button variant="primary" disabled>
        Disattivato
      </Button>
    </div>
  ),
}

export const Fields: StoryObj = {
  render: () => (
    <div className="flex max-w-sm flex-col gap-4">
      <Field label="Indirizzo" placeholder="https://…" />
      <Field label="Chiave" type="password" hint="Salvata. Lasciala vuota per tenerla." />
      <Problem>Il server non risponde.</Problem>
    </div>
  ),
}

export const Chips: StoryObj = {
  render: () => (
    <div className="flex flex-wrap gap-1.5">
      {(['teal', 'blue', 'violet', 'orange', 'green', 'pink', 'slate'] as const).map((h) => (
        <Chip key={h} hue={h}>
          {h}
        </Chip>
      ))}
      <Kbd>j</Kbd>
      <Kbd>/</Kbd>
    </div>
  ),
}

export const Notices: StoryObj = {
  render: () => (
    <div className="flex max-w-lg flex-col gap-3">
      <Notice tone="success">claude-opus-5-5 risponde. Salva per usare queste impostazioni.</Notice>
      <Notice tone="danger">401 Unauthorized: la chiave non è valida.</Notice>
      <Notice>Provo…</Notice>
      <SaveBar
        dirty
        words={{ unsaved: 'Modifiche non salvate', discard: 'Annulla le modifiche', save: 'Salva' }}
        onSave={() => {}}
        onDiscard={() => {}}
      />
    </div>
  ),
}
