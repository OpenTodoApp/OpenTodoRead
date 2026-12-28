// Runs only on the sites the person chose (background.js). It says that they opened a page, a moment later, once its text
// is there, and again when the site changes page without loading one. It reads nothing itself.
{
  let wait, last
  const opened = () => {
    clearTimeout(wait)
    if (location.pathname === last || location.pathname === '/') return
    wait = setTimeout(() => {
      last = location.pathname
      chrome.runtime.sendMessage('opened')
    }, 2000)
  }
  opened()
  globalThis.navigation?.addEventListener('navigatesuccess', opened)
}
