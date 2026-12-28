import { Read, originOf } from './read.js'
import { seen } from './seen.js'
import { allowedSites } from './sites.js'

/** Runs opened.js on the sites the person chose and the browser lets, and on no other. */
async function watch() {
  const matches = (await allowedSites()).map((site) => `${site}/*`)
  await chrome.scripting.unregisterContentScripts({ ids: ['opened'] }).catch(() => {}) // the first time there is none
  if (matches.length) await chrome.scripting.registerContentScripts([{ id: 'opened', matches, js: ['opened.js'], runAt: 'document_idle' }])
}

// One at a time: a site chosen and its permission come together.
let last = Promise.resolve()
const again = () => (last = last.then(watch, watch))
chrome.runtime.onInstalled.addListener(again)
chrome.runtime.onStartup.addListener(again)
chrome.permissions.onAdded.addListener(again)
chrome.permissions.onRemoved.addListener(again)
chrome.storage.onChanged.addListener((changed) => changed.sites && again())

/** Gives the person's Read the page they opened. A mark on the button says it has it, or that it could not. */
async function hand(tab, from) {
  const { address, token } = await chrome.storage.local.get(['address', 'token'])
  if (!address || !(await allowedSites()).includes(originOf(from))) return
  let mark = ''
  try {
    const [{ result }] = await chrome.scripting.executeScript({ target: { tabId: tab }, func: seen })
    if (await new Read(address, token).fill(result)) mark = '✓'
  } catch {
    mark = '!'
  }
  await chrome.action.setBadgeText({ tabId: tab, text: mark }).catch(() => {}) // the tab may be closed by now
}

chrome.runtime.onMessage.addListener((message, sender) => {
  if (message === 'opened' && sender.tab && sender.url) void hand(sender.tab.id, sender.url)
})
