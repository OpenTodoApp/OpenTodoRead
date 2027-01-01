import { useCallback, useEffect, useRef, useState } from 'react'
import { api, type Appearance as Looks, type Mode, type Side, type Theme } from '../api'
import type { Words } from '../i18n/words'
import { LINKS } from '../links'
import { Accents } from '../theme/Accents'
import { AddTheme } from '../theme/AddTheme'
import { andShow, changeAppearance, documentOf, isDefault, useAppearance } from '../theme/appearance'
import { findThemes, saveTheme } from '../theme/files'
import type { ThemeDocument } from '../theme/kit/theme-kit.js'
import { takeThemeLink } from '../theme/link'
import { PasteTheme } from '../theme/PasteTheme'
import { entryOf, ThemeCards } from '../theme/ThemeCards'
import { setZoom, useZoom } from '../theme/zoom'
import { Button, Icon, Notice, SegmentedControl, SettingRow, SettingsSection, Switch } from '../ui'
import type { PageProps } from './page'
import { useWide } from './route'

/** The server keeps as many of the person's own (internal/store, MaxThemes). */
const MAX = 20

/** Settings › Appearance, as OpenTodo's: the mode, a theme for each side, what the sidebar shows, and themes
 * made elsewhere. */
export function Appearance({ words, onNote, onFail }: PageProps) {
  const looks = useAppearance()
  const night = useWide('(prefers-color-scheme: dark)')
  const touch = useWide('(pointer: coarse)')
  const zoom = useZoom()
  const [picked, setPicked] = useState<Side>()
  if (!looks) return null
  const side = looks.mode === 'system' ? (picked ?? (night ? 'dark' : 'light')) : looks.mode
  const change = (c: Parameters<typeof changeAppearance>[0]) => void changeAppearance(c).catch(onFail)
  return (
    <>
      <SettingsSection title={words.appearance} bare>
        <SettingRow
          label={words.mode}
          control={
            <SegmentedControl<Mode>
              label={words.mode}
              options={[
                { id: 'system', label: words.modeSystem, icon: 'monitor' },
                { id: 'light', label: words.modeLight, icon: 'sun' },
                { id: 'dark', label: words.modeDark, icon: 'moon' },
              ]}
              value={looks.mode}
              onChange={(mode) => change({ mode })}
            />
          }
        />
        <div className="space-y-3 py-4">
          <div className="flex min-h-8 items-center justify-between gap-3">
            <h3 className="text-body font-medium text-strong">{words.theme}</h3>
            {looks.mode === 'system' && (
              <SegmentedControl<Side>
                label={words.themeFor}
                options={[
                  { id: 'light', label: words.byDay },
                  { id: 'dark', label: words.byNight },
                ]}
                value={side}
                onChange={setPicked}
              />
            )}
          </div>
          <ThemeCards
            words={words}
            label={words.theme}
            themes={looks.themes.filter((t) => t.kind === side)}
            value={looks[side]}
            onChange={(id) => change({ [side]: id })}
          />
          <Chosen words={words} looks={looks} side={side} change={change} onFail={onFail} />
          <Accents words={words} value={looks.accent} onChange={(accent) => change({ accent })} />
        </div>
      </SettingsSection>
      <MoreThemes
        words={words}
        looks={looks}
        onFail={onFail}
        onAdded={(docs, used) => {
          setPicked(docs[0].kind)
          // A theme in use is seen.
          if (!used) onNote(words.themeAdded(docs.map((d) => d.name).join(', ')))
        }}
      />
      <SettingsSection title={words.sidebar}>
        <SettingRow
          label={words.sidebarFolders}
          control={
            <Switch
              checked={!!looks.sidebarFolders}
              onChange={(sidebarFolders) => change({ sidebarFolders })}
              label={words.sidebarFolders}
              hideLabel
            />
          }
          inline
        />
      </SettingsSection>
      <SettingsSection title={words.lists}>
        <SettingRow
          label={words.fiveFirst}
          description={words.fiveFirstLine}
          control={
            <Switch
              checked={looks.fiveFirst !== false}
              onChange={(fiveFirst) => change({ fiveFirst })}
              label={words.fiveFirst}
              hideLabel
            />
          }
          inline
        />
        <SettingRow
          label={words.welcomeBackSetting}
          control={
            <Switch
              checked={looks.welcomeBack !== false}
              onChange={(welcomeBack) => change({ welcomeBack })}
              label={words.welcomeBackSetting}
              hideLabel
            />
          }
          inline
        />
        <SettingRow
          label={words.fiveAtATime}
          control={
            <Switch
              checked={looks.fiveAtATime !== false}
              onChange={(fiveAtATime) => change({ fiveAtATime })}
              label={words.fiveAtATime}
              hideLabel
            />
          }
          inline
        />
        <SettingRow
          label={words.newsOnce}
          control={
            <Switch
              checked={looks.newsOnce !== false}
              onChange={(newsOnce) => change({ newsOnce })}
              label={words.newsOnce}
              hideLabel
            />
          }
          inline
        />
        <SettingRow
          label={words.suggestions}
          control={
            <Switch
              checked={looks.suggestions !== false}
              onChange={(suggestions) => change({ suggestions })}
              label={words.suggestions}
              hideLabel
            />
          }
          inline
        />
        <SettingRow
          label={words.readAtEnd}
          control={
            <Switch
              checked={looks.readAtEnd !== false}
              onChange={(readAtEnd) => change({ readAtEnd })}
              label={words.readAtEnd}
              hideLabel
            />
          }
          inline
        />
        <SettingRow
          label={words.advance}
          control={
            <Switch
              checked={looks.advance !== false}
              onChange={(advance) => change({ advance })}
              label={words.advance}
              hideLabel
            />
          }
          inline
        />
        <SettingRow
          label={words.readOnNext}
          control={
            <Switch
              checked={looks.readOnNext === true}
              onChange={(readOnNext) => change({ readOnNext })}
              label={words.readOnNext}
              hideLabel
            />
          }
          inline
        />
      </SettingsSection>
      {touch && (
        <SettingsSection title={words.thisDevice}>
          <SettingRow
            label={words.pinchZoom}
            htmlFor="pinch-zoom"
            control={<Switch id="pinch-zoom" checked={zoom} onChange={setZoom} label={words.pinchZoom} hideLabel />}
            inline
          />
        </SettingsSection>
      )}
    </>
  )
}

/** Under the cards: the chosen theme's pair for the other side, whose it is, and its file. */
function Chosen({
  words,
  looks,
  side,
  change,
  onFail,
}: {
  words: Words
  looks: Looks
  side: Side
  change: (c: Parameters<typeof changeAppearance>[0]) => void
  onFail: (e: unknown) => void
}) {
  // A theme just removed, to put back.
  const [gone, setGone] = useState<Theme>()
  const theme = looks.themes.find((t) => t.id === looks[side])
  if (!theme) return null
  const entry = entryOf(theme.id)
  const other: Side = side === 'light' ? 'dark' : 'light'
  const pair = looks.themes.find((t) => t.id === `builtin:${entry?.counterpart}`)
  const offer = looks.mode === 'system' && pair && entryOf(looks[other])?.family !== entry?.family

  const save = () =>
    documentOf(theme.id, looks.themes)
      .then((doc) => doc && saveTheme(doc))
      .catch(onFail)
  const remove = () =>
    andShow(api.removeTheme(theme.id))
      .then(() => setGone(theme))
      .catch(onFail)
  const putBack = (doc: ThemeDocument) =>
    andShow(api.addTheme(doc, true))
      .then(() => setGone(undefined))
      .catch(onFail)

  return (
    <>
      <div className="flex min-h-8 flex-wrap items-center gap-x-4 gap-y-2">
        {offer && (
          <Button size="sm" onClick={() => change({ [other]: pair.id })}>
            {words.themeAlso(pair.name, other === 'dark')}
          </Button>
        )}
        <div className="-me-2 ms-auto flex items-center gap-1">
          {entry && (
            <a
              className="ui-btn ui-btn--ghost ui-btn--sm"
              href="/theme-credits.txt"
              target="_blank"
              rel="noopener noreferrer"
            >
              {words.themeCredits}
            </a>
          )}
          <Button size="sm" variant="ghost" onClick={() => void save()}>
            <Icon name="download" /> {words.themeExport}
          </Button>
          {theme.theme && (
            <Button size="sm" variant="ghost" onClick={() => void remove()}>
              <Icon name="trash-2" /> {words.remove}
            </Button>
          )}
        </div>
      </div>
      {gone?.theme && isDefault(looks[gone.kind]) && (
        <Notice
          action={
            <Button size="sm" variant="ghost" onClick={() => void putBack(gone.theme!)}>
              {words.undo}
            </Button>
          }
        >
          {words.themeRemoved(gone.name)}
        </Notice>
      )}
    </>
  )
}

/** Themes made elsewhere: the library, a paste, a file, or a link that opened Read. */
function MoreThemes({
  words,
  looks,
  onAdded,
  onFail,
}: {
  words: Words
  looks: Looks
  onAdded: (docs: ThemeDocument[], used: boolean) => void
  onFail: (e: unknown) => void
}) {
  const file = useRef<HTMLInputElement>(null)
  const [found, setFound] = useState<ThemeDocument[]>()
  const [pasting, setPasting] = useState(false)
  const [problem, setProblem] = useState('')

  const show = useCallback(
    (found: ReturnType<typeof findThemes>) =>
      found.then(
        (r) => ('docs' in r ? setFound(r.docs) : setProblem(words.themeProblem(r.problem.code, r.problem.key))),
        () => setProblem(words.offline),
      ),
    [words],
  )
  const look = useCallback(
    (text: string) => {
      setProblem('')
      setPasting(false)
      return show(findThemes({ text }))
    },
    [show],
  )
  useEffect(() => {
    const payload = takeThemeLink()
    if (payload) void show(findThemes({ payload }))
  }, [show])
  // Ctrl or Cmd+V anywhere on the page, when what is pasted is a theme.
  useEffect(() => {
    const on = (e: ClipboardEvent) => {
      const at = e.target instanceof Element ? e.target : document.body
      const text = e.clipboardData?.getData('text/plain') ?? ''
      if (at.closest('input, textarea, dialog') || !/"opentodoTheme"|#(.*&)?t=/.test(text)) return
      e.preventDefault()
      void look(text)
    }
    document.addEventListener('paste', on)
    return () => document.removeEventListener('paste', on)
  }, [look])

  async function paste() {
    const text = await navigator.clipboard?.readText?.().catch(() => undefined)
    if (text === undefined) setPasting(true)
    else await look(text)
  }

  async function add(docs: ThemeDocument[], use: boolean) {
    try {
      for (const doc of docs) await andShow(api.addTheme(doc, use))
      // To use a dark theme is to see it, also when the mode was light.
      if (use && docs.length === 1 && looks.mode !== 'system' && looks.mode !== docs[0].kind)
        await changeAppearance({ mode: docs[0].kind })
      onAdded(docs, use)
    } catch (e) {
      onFail(e)
    }
    setFound(undefined)
  }

  return (
    <>
      <SettingsSection title={words.moreThemes}>
        <div className="space-y-3 py-4">
          <div className="flex flex-wrap gap-2">
            <a
              className="ui-btn ui-btn--secondary ui-btn--sm"
              href={`${LINKS.themes}#from=${encodeURIComponent(location.origin)}`}
              target="_blank"
              rel="noopener noreferrer"
            >
              <Icon name="palette" /> {words.browseThemes} <Icon name="external-link" size="xs" />
            </a>
            <Button size="sm" onClick={() => void paste()}>
              <Icon name="clipboard-paste" /> {words.pasteTheme}
            </Button>
            <Button size="sm" onClick={() => file.current?.click()}>
              <Icon name="upload" /> {words.importTheme}
            </Button>
            <input
              ref={file}
              type="file"
              accept=".json,.jsonc,application/json"
              hidden
              aria-label={words.importTheme}
              onChange={(e) => {
                const f = e.target.files?.[0]
                e.target.value = ''
                if (f)
                  void f.text().then(
                    (text) => look(text),
                    () => setProblem(words.themeProblem('json', '')),
                  )
              }}
            />
          </div>
          {problem && <Notice tone="danger">{problem}</Notice>}
        </div>
      </SettingsSection>
      {pasting && <PasteTheme words={words} onText={(text) => void look(text)} onClose={() => setPasting(false)} />}
      {found && (
        <AddTheme
          words={words}
          docs={found}
          full={looks.themes.filter((t) => t.theme).length + found.length > MAX}
          onAdd={(use) => add(found, use)}
          onClose={() => setFound(undefined)}
        />
      )}
    </>
  )
}
