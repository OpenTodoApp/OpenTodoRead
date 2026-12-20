import { SettingRow, SettingsSection } from '../ui'
import type { PageProps } from './page'

export function About({ words, version }: PageProps & { version: string }) {
  return (
    <SettingsSection title={words.name}>
      <SettingRow
        label={words.version}
        control={<span className="text-body text-default tabular-nums">{version}</span>}
        inline
      />
      <SettingRow
        label={words.licence}
        description={words.licenceLine}
        control={<span className="text-body text-default">AGPL-3.0</span>}
        inline
      />
      <SettingRow
        label={words.sourceCode}
        control={
          <a
            className="ui-btn ui-btn--secondary ui-btn--sm"
            href="https://github.com/OpenTodoApp/OpenTodoRead"
            target="_blank"
            rel="noopener noreferrer"
          >
            GitHub
          </a>
        }
        inline
      />
    </SettingsSection>
  )
}
