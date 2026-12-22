import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { App } from './App'
import { languageFor, wordsFor } from './i18n/words'
import { preferredLanguages } from './i18n/language'
import './index.css'

const languages = preferredLanguages(navigator.languages)
const words = wordsFor(languages)
document.documentElement.lang = languageFor(languages)
document.title = words.name
createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <App words={words} />
  </StrictMode>,
)

// Offline reading and the share target need the service worker; the dev server runs without it.
if (import.meta.env.PROD && 'serviceWorker' in navigator) void navigator.serviceWorker.register('/sw.js')
