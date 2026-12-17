// The panel token stays in this browser tab. Remove it from the address bar.
const token = location.hash.slice(1) || sessionStorage.getItem('glidepair')
if (location.hash) {
  sessionStorage.setItem('glidepair', token)
  history.replaceState(null, '', location.pathname)
}
addEventListener('hashchange', () => { if (location.hash) location.reload() })

async function request(url, body, timeout = 3500, json = false) {
  if (!token) throw new Error('Open Glidepair from the app to start a local session.')
  const controller = new AbortController()
  const timer = setTimeout(() => controller.abort(), timeout)
  const headers = { 'X-Edge': token }
  if (json) headers['Content-Type'] = 'application/json'
  try {
    const res = await fetch(url, {
      method:body === undefined ? 'GET' : 'POST', body, headers,
      cache:'no-store', credentials:'omit', redirect:'error', mode:'same-origin', signal:controller.signal
    })
    if (!res.ok) {
      const error = new Error((await res.text()).trim() || 'Glidepair declined this request.')
      error.status = res.status
      throw error
    }
    if (res.status === 204) return
    if (url === 'state' || url.startsWith('messages?')) return await res.json()
    if (url === 'frame') return { image: await res.blob(), id: res.headers.get('X-Glidepair-Frame') }
  } catch (err) {
    if (controller.signal.aborted) throw new Error('No reply. Check both computers before trying again.')
    throw err
  } finally { clearTimeout(timer) }
}

export const state = () => request('state')
export const action = (Op,Value = '') => request('action', JSON.stringify({Op,Value}), 12000, true)
export const upload = f => request('file?name=' + encodeURIComponent(f.name), f, 60000)
export const frame = () => request('frame')
export const point = p => request('point', JSON.stringify(p), 1100, true)
export const messages = revision => request('messages?revision=' + encodeURIComponent(revision), undefined, 12000)
export const post = command => request('messages', JSON.stringify(command), 20000, true)

// Hand a local copy to Glidepair. Only a later Save on the other computer can start the LAN transfer.
export async function prepare(file, generation, id, job) {
  const step = 4 * 1024 * 1024
  const query = new URLSearchParams({generation, id, size:file.size, name:file.name})
  for (let offset = 0; offset < file.size || offset === 0; offset += step) {
    if (job.canceled) return
    const end = Math.min(offset + step, file.size)
    query.set('offset', offset)
    await request('attachment?' + query, file.slice(offset, end), 25000)
    job.progress(end)
  }
}
