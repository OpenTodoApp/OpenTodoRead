import { Read, originOf } from './read.js'
import { seen } from './seen.js'
import { allowedSites, chooseSite, leaveSite } from './sites.js'
import { isVideo, video } from './video.js'

const $ = (id) => document.getElementById(id)
const say = (key) => chrome.i18n.getMessage(key) || key
document.documentElement.lang = chrome.i18n.getUILanguage()
for (const e of document.querySelectorAll('[data-text]')) e.textContent = say(e.dataset.text)

let read, page, item

async function start() {
  const kept = await chrome.storage.local.get(['address', 'token'])
  if (!kept.address) return connect()
  read = new Read(kept.address, kept.token)
  await save()
}

/** Opening the popup saves: there is nothing to confirm, and Later is a place to let go from. */
async function save() {
  $('connect').hidden = true
  $('page').hidden = false
  $('next').hidden = $('again').hidden = $('whole').hidden = true
  $('state').textContent = say('saving')
  try {
    page = await look()
    $('title').textContent = page.title
    item = await read.later(page)
  } catch (e) {
    $('state').textContent = say(e.message)
    $('again').hidden = e.message === 'noPage'
    return
  }
  $('title').textContent = item.title
  $('state').textContent = page.transcript === '' ? say('noWords') : say('saved')
  $('highlight').hidden = !page.selected
  $('open').href = `${read.address}/?item=${item.id}`
  $('next').hidden = false
  $('whole').hidden = isVideo(page.url) || originOf(page.url) === read.address
  $('always').checked = (await allowedSites()).includes(originOf(page.url))
}

async function look() {
  const [tab] = await chrome.tabs.query({ active: true, currentWindow: true })
  try {
    const [{ result }] = await chrome.scripting.executeScript({ target: { tabId: tab.id }, func: isVideo(tab.url) ? video : seen })
    if (/^https?:/.test(result.url)) return result
  } catch {
    // the browser's own pages and its store let no extension in
  }
  throw new Error('noPage')
}

/** Does one thing more with the page saved; its button leaves once done. */
async function then(button, work, done) {
  button.disabled = true
  try {
    await work()
    button.hidden = true
    $('keep').hidden = true
    $('state').textContent = say(done)
  } catch (e) {
    $('state').textContent = say(e.message)
  }
  button.disabled = false
}

async function connect() {
  $('page').hidden = true
  $('connect').hidden = false
  $('address').value = (await chrome.storage.local.get('address')).address ?? ''
  $('address').focus()
}

$('connect').addEventListener('submit', async (e) => {
  e.preventDefault()
  const address = originOf($('address').value)
  const token = $('token').value.trim()
  $('problem').textContent = ''
  try {
    // The one site this extension may talk to: asked here, in answer to the press, as browsers want.
    if (!address) throw new Error('unreachable')
    if (!(await chrome.permissions.request({ origins: [`${address}/*`] }))) throw new Error('denied')
    const found = new Read(address, token)
    await found.check()
    // On this computer only, never in the browser's synced storage.
    await chrome.storage.local.set({ address, token })
    read = found
  } catch (err) {
    $('problem').textContent = say(err.message)
    return
  }
  $('token').value = ''
  await save()
})
$('always').addEventListener('change', async ({ target }) => {
  const site = originOf(page.url)
  target.checked = target.checked ? await chooseSite(site) : (await leaveSite(site), false)
})
$('again').addEventListener('click', save)
$('change').addEventListener('click', connect)
$('keep').addEventListener('click', () => then($('keep'), () => read.keep(item.id), 'kept'))
$('highlight').addEventListener('click', () => then($('highlight'), () => read.highlight(item.id, page.selected), 'highlighted'))

await start()
