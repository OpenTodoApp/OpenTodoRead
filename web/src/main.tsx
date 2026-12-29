import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { App } from './App'
import { loadWords, preferredLanguages } from './i18n/language'
import { languageFor } from './i18n/words'
import './index.css'
import { catchThemeLink } from './theme/link'
import './theme/zoom'
import { Tips } from './ui'

catchThemeLink()
const language = languageFor(preferredLanguages(navigator.languages))
const words = await loadWords(language)
document.documentElement.lang = language
document.title = words.name
createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <App words={words} />
    <Tips />
  </StrictMode>,
)

// Offline reading and the share target need the service worker; the dev server runs without it.
if (import.meta.env.PROD && 'serviceWorker' in navigator) void navigator.serviceWorker.register('/sw.js')
