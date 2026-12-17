import { action } from './api.js'

const $ = id => document.getElementById(id)
const set = (id, text) => { if ($(id).textContent !== text) $(id).textContent = text }

function privateIP(value) {
  if (!/^\d{1,3}(\.\d{1,3}){3}$/.test(value)) return false
  const parts = value.split('.').map(Number)
  const [a, b] = parts
  return parts.join('.') === value && parts.every(n => n <= 255) &&
    (a === 10 || (a === 172 && b >= 16 && b <= 31) || (a === 192 && b === 168))
}

function addresses(s) {
  const all = [...new Set((s.Addr || '').split(/\s+/).filter(privateIP))]
  const shared = /^http:\/\/([\d.]+):8787\/(?:Glidepair\.exe)?$/.exec(s.DownloadURL || s.Download || '')?.[1]
  if (all.includes(shared)) return [shared, ...all.filter(ip => ip !== shared)]
  return all
}

const copyIcon = '<svg viewBox="0 0 20 20" width="16" height="16" stroke="currentColor" stroke-width="1.6" fill="none" aria-hidden="true"><rect x="7" y="7" width="10" height="10" rx="2"/><path d="M12 5V4a2 2 0 0 0-2-2H4a2 2 0 0 0-2 2v6a2 2 0 0 0 2 2h1"/></svg>'

function ipButton(ip, primary, report) {
  const b = document.createElement('button')
  b.type = 'button'
  b.className = 'ip-copy'
  if (primary) b.id = 'copyIP'
  b.title = 'Copy Mac IP address'
  b.setAttribute('aria-label', 'Copy Mac IP address ' + ip)
  b.innerHTML = '<code></code>' + copyIcon
  const code = b.querySelector('code')
  if (primary) code.id = 'ip'
  code.textContent = ip
  let timer
  b.onclick = async () => {
    try {
      await navigator.clipboard.writeText(ip)
      clearTimeout(timer)
      b.classList.add('copied')
      set('copyFeedback', 'Copied ' + ip)
      timer = setTimeout(() => { b.classList.remove('copied'); set('copyFeedback', '') }, 1800)
    } catch {
      const range = document.createRange()
      range.selectNodeContents(code)
      const selection = window.getSelection()
      selection.removeAllRanges()
      selection.addRange(range)
      report(new Error('Press ⌘C to copy the selected IP address.'))
    }
  }
  return b
}

function paintAddress(s, report) {
  $('address').hidden = !s.Mac
  if (!s.Mac) return
  const [ip, ...others] = addresses(s)
  const key = JSON.stringify([ip, ...others])
  if ($('address').dataset.key === key) return
  $('address').dataset.key = key
  $('primaryIP').replaceChildren(ip ? ipButton(ip, true, report) : 'Check Wi-Fi or Ethernet')
  $('otherIPs').hidden = !others.length
  $('otherIPs').open = false
  set('otherCount', '+' + others.length + ' more')
  $('otherList').replaceChildren(...others.map(addr => ipButton(addr, false, report)))
}

function status(u) {
  const version = u.Latest ? ' ' + u.Latest : ''
  const checked = u.Checked > 0 ? ' · Last checked ' + new Date(u.Checked * 1000).toLocaleString(
    undefined, { month:'short', day:'numeric', hour:'numeric', minute:'2-digit' }) : ''
  switch (u.Phase) {
    case 'checking': return 'Checking for updates…'
    case 'downloading': return 'Downloading Glidepair' + version +
      (u.Total > 0 ? ' · ' + Math.min(100, Math.floor(100 * (u.Done || 0) / u.Total)) + '%' : '…')
    case 'ready': return 'Glidepair' + version + ' is ready.' +
      (u.Automatic ? ' It will install when you quit.' : ' Restart to install.')
    case 'current': return 'Up to date' + checked
    case 'error': return u.Note || 'Update failed. Check your connection and try again.'
    default: return u.Note || checked.slice(3)
  }
}

// One toolbar per window. The owner supplies the refresh and error handlers.
export function connectionTools(refresh, report) {
  const root = $('connectionTools')
  root.innerHTML = `
    <div id="address" hidden>
      <span>Mac IP</span><div id="primaryIP"></div>
      <details id="otherIPs" hidden>
        <summary id="otherCount"></summary>
        <div class="ip-options"><strong>Other Mac addresses</strong><div id="otherList"></div></div>
      </details>
      <span id="copyFeedback" role="status"></span>
    </div>
    <div id="updateControls" hidden>
      <span id="updateVersion"></span>
      <label title="Download updates automatically and install when you quit">
        <input type="checkbox" role="switch" id="updateAutomatic" checked> Auto updates
      </label>
      <button id="updateCheck">
        <svg width="16" height="16" viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
          <path d="M17 8a7 7 0 1 0-.8 5.5 M17 3v5h-5"/>
        </svg>
        Check for updates
      </button>
    </div>
    <div id="updateState" hidden>
      <span id="updateStatus" role="status"></span>
      <progress id="updateProgress" aria-label="Update download" hidden></progress>
      <button id="updateInstall" class="primary" hidden>Install &amp; Restart</button>
    </div>`
  let busy = '', restarting = false
  function closeIPs() { $('otherIPs').open = false }
  document.addEventListener('pointerdown', e => { if (!$('otherIPs').contains(e.target)) closeIPs() })
  window.addEventListener('keydown', e => {
    if (e.key === 'Escape' && $('otherIPs').open) {
      closeIPs()
      $('otherCount').focus()
    }
  })

  function paint(s) {
    root.hidden = !s || (!s.Mac && !s.Update)
    if (!s) return
    paintAddress(s, report)
    const u = s.Update
    $('updateControls').hidden = !u
    if (!u) { $('updateState').hidden = true; return }
    set('updateVersion', 'v' + (u.Current || '0.6.0'))
    const automatic = $('updateAutomatic')
    if (busy !== 'update-auto') automatic.checked = u.Automatic !== false
    const downloading = u.Phase === 'downloading'
    const ready = u.Phase === 'ready'
    const locked = Boolean(busy || restarting)
    automatic.disabled = locked
    $('updateCheck').disabled = locked || ready || downloading || u.Phase === 'checking'
    $('updateCheck').title = ready ? 'Install the downloaded update first' : ''
    $('updateInstall').hidden = !ready || restarting
    $('updateInstall').disabled = locked
    const note = restarting ? 'Restarting Glidepair…' : status(u)
    set('updateStatus', note)
    $('updateState').hidden = !note
    $('updateState').dataset.phase = u.Phase
    const progress = $('updateProgress')
    progress.hidden = !downloading
    if (downloading && u.Total > 0) {
      progress.max = u.Total
      progress.value = u.Done || 0
    } else progress.removeAttribute('value')
  }

  async function submit(op, value) {
    if (busy || restarting) return
    busy = op
    for (const el of root.querySelectorAll('#updateControls button, input, #updateInstall')) el.disabled = true
    try {
      await action(op, value)
      restarting = op === 'update-install'
      if (restarting) set('updateStatus', 'Restarting Glidepair…')
    } catch (err) {
      if (op === 'update-auto') $('updateAutomatic').checked = !$('updateAutomatic').checked
      report(err)
    } finally {
      busy = ''
      refresh()
    }
  }
  $('updateCheck').onclick = () => submit('update-check')
  $('updateAutomatic').onchange = e => submit('update-auto', e.target.checked ? 'on' : 'off')
  $('updateInstall').onclick = () => submit('update-install')
  return { paint, get restarting() { return restarting } }
}
