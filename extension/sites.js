/** The sites whose articles go to the person's Read as they open them: chosen in the popup, one by one, and still allowed
 * by the browser, where the person can take the permission back. */
export async function allowedSites() {
  const { sites = [] } = await chrome.storage.local.get('sites')
  const allowed = await Promise.all(sites.map((site) => chrome.permissions.contains({ origins: [`${site}/*`] })))
  return sites.filter((_, i) => allowed[i])
}

/** Chooses a site. Call it in answer to a press: the browser asks the person, and false is their no. */
export async function chooseSite(site) {
  // Asked first and noted meanwhile: a browser may close the popup while it asks.
  const answer = chrome.permissions.request({ origins: [`${site}/*`] })
  await note(site, true)
  const yes = await answer
  if (!yes) await note(site, false)
  return yes
}

export async function leaveSite(site) {
  await note(site, false)
  await chrome.permissions.remove({ origins: [`${site}/*`] })
}

async function note(site, chosen) {
  const { sites = [] } = await chrome.storage.local.get('sites')
  await chrome.storage.local.set({ sites: [...sites.filter((s) => s !== site), ...(chosen ? [site] : [])] })
}
