import { connectionTools } from './updates.js'
import { inputGuide, inputStep } from './input-guide.js'
import * as api from './api.js'
import { diagram } from './diagram.js'
import { viewer } from './viewer.js'

const $ = id => document.getElementById(id)
const show = (id, on) => { $(id).hidden = !on }
function text(id, value = '') {
  if ($(id).textContent !== value) $(id).textContent = value
}
let current, screen = 'desk', connected = false, closed = false
let timer, revision = 0, dismiss, dirty = false, selected, hiddenText
const home = s => s.Mac ? 'Mac' : 'Windows PC'
const other = s => s.Mac ? 'Windows PC' : 'Mac'
const pages = ['desk','screen','send','details']
const tabs = [...document.querySelectorAll('[data-page]')]
const display = viewer($('frame'), $('frameStatus'), error => {
  api.action('stop').catch(() => {})
  report(error)
})

function report(error) {
  clearTimeout(dismiss)
  text('error',error.message || 'Check the local connection.')
  show('error',true)
  dismiss = setTimeout(() => show('error',false),8500)
}

const tools = connectionTools(poll, report)

async function poll() {
  clearTimeout(timer)
  const id = ++revision
  if (closed) return
  try {
    const s = await api.state()
    if (id !== revision) return
    current = s
    show('offline',false)
    show('workspace',true)
    $('quit').disabled = false
    paint(s)
  } catch (e) {
    if (id !== revision) return
    unavailable(e.message.startsWith('Open Glidepair') ? e.message :
      'The local panel lost its connection. Reopen Glidepair if the app has stopped.')
  }
  if (id === revision) timer = setTimeout(poll,document.hidden ? 1800 : 450)
}

function unavailable(note) {
  $('messages').disabled = true
  display(false,false,'')
  current = null
  tools.paint(null)
  show('workspace',false)
  show('offline',true)
  text('offline', tools.restarting ? 'Glidepair is restarting. Use the new panel when it opens.' : note)
  text('link',closed ? 'Closed' : 'Offline')
  $('link').classList.remove('online')
}

async function submit(button, fn, after) {
  if (button?.disabled) return
  if (button) button.disabled = true
  show('error',false)
  try { await fn(); after?.() }
  catch (e) { report(e) }
  finally {
    if (button) button.disabled = false
    poll()
  }
}
const send = (button, op, value, after) => submit(button, () => api.action(op,value), after)
function openPage(page) {
  screen = page
  if (current) paint(current)
  window.scrollTo(0,0)
}
for (const tab of tabs) tab.onclick = () => openPage(tab.dataset.page)
$('help').onclick = () => openPage('details')
$('messages').onclick = $('sendLarge').onclick = e => send(e.currentTarget, 'messages')
$('back').onclick = () => openPage('desk')
document.addEventListener('visibilitychange', () => {
  if (document.hidden) display(false,false,'')
  else poll()
})
document.addEventListener('keydown', e => {
  if (e.key !== 'Escape' || e.repeat || $('confirm').open || $('stop').disabled) return
  e.preventDefault()
  $('stop').click()
})

function step(s) {
  const peer = other(s)
  const side = s.Mac === s.Left ? 'right' : 'left'
  if (!connected) {
    if (s.Code) return s.Mine ?
      [`Confirm on the ${peer}`, 'Keep both panels open. The other computer must accept this code too.'] :
      ['Compare the pairing codes', 'Check every group on both screens. Confirm on each computer only if the codes match.']
    return [s.Paired ? `Waiting for the ${peer}` : `Open Glidepair on the ${peer}`,
      s.Mac ? 'Use the same private network. The PC will look for this Mac automatically.' :
      'Use the same private network. If the Mac stays out of reach, enter its address below.']
  }
  if (!s.Ready) return inputStep(s)
  if (!s.Armed) return ['Allow mouse and keyboard control',
    'Click Allow control here.' + (s.OtherArmed ? ' The ' + peer + ' is ready.' : ' Click Allow control on the ' + peer + ' too.') +
    ' This lets the other computer operate this desktop. Press Esc to stop.', 'Allow control','arm']
  if (!s.OtherArmed) return [`Allow control on the ${peer}`,
    'This computer is ready. Select Allow control in the other panel.']
  if (s.Mode === 'sending') return [`Controlling the ${peer}`,
    `Move back through its ${side === 'right' ? 'left' : 'right'} edge to return here.`]
  if (s.Mode === 'receiving') return [`The ${peer} has control`, 'Press Esc locally to take back control.']
  return [`Move through the ${side} edge`,
    'Release every key and mouse button. Move through the middle of the ' + side + ' edge. Return through the ' +
    (side === 'right' ? 'left' : 'right') + ' edge of the ' + peer + '.']
}

function paint(s) {
  const peer = other(s), local = home(s)
  connected = Boolean(s.Online && s.Paired)
  $('messages').disabled = false
  text('unread',String(s.Unread || 0))
  show('unread',s.Unread > 0)
  if (!connected && !['desk','details'].includes(screen)) screen = 'desk'
  if (!connected && selected) choose(null)
  text('link',connected ? `Linked to ${peer}` : s.Code ? 'Pairing' : 'Searching')
  $('link').classList.toggle('online',connected)
  $('stop').disabled = !(s.Armed || s.Sharing || s.Viewing || s.Mode === 'receiving' || s.Mode === 'sending')
  text('notice',s.Notice)
  show('notice',s.Notice)
  show('nav',connected)
  for (const id of pages) show(id,screen === id)
  for (const tab of tabs) {
    if (tab.dataset.page === screen) tab.setAttribute('aria-current','page')
    else tab.removeAttribute('aria-current')
    tab.toggleAttribute('data-live',tab.dataset.page === 'screen' && (s.Sharing || s.Viewing))
  }
  text('latency',s.Latency > 0 ? `${Math.round(s.Latency)} ms round trip` : '')
  show('activity',s.Armed || s.Sharing)
  text('usage',s.Mode === 'receiving' ? `Controlled by ${peer}` : s.Mode === 'sending' ?
    `Controlling ${peer}` : s.Armed ? 'Control allowed here' : 'View only')
  text('broadcast',s.Sharing ? `Sharing the ${local} screen` : '')
  diagram(s,connected)
  show('flip',connected && s.Mac)
  const [title,guide,button,op] = step(s)
  inputGuide(s,op,connected)
  text('title',title)
  text('guide',guide)
  text('next',button)
  show('next',button)
  $('next').dataset.op = op || ''
  show('verify',s.Code && !connected)
  text('code',s.Code)
  show('pair',!s.Mine)
  show('setup',!connected)
  tools.paint(s)
  download(s)
  show('dial',!s.Mac && !s.Code)
  text('pcAddress',s.Addr ? 'This PC · ' + s.Addr : 'No private IPv4 address. Check Wi-Fi or Ethernet.')
  if (connected || s.Code) show('dialIssue',false)
  clipboard(s)
  show('label',connected)
  if (!dirty && document.activeElement !== $('task')) $('task').value = s.Label || ''
  text('share',s.Sharing ? 'Stop sharing' : 'Share screen')
  text('shareNote',s.Sharing ? `The ${peer} can see your primary screen.` :
    `Share the primary screen of this ${local} with the ${peer}. Close private windows first.`)
  display(screen === 'screen' && s.Viewing && connected, s.Armed && s.OtherArmed && s.Mode === 'local', peer)
  text('sendTo',`Send to the ${peer}`)
  text('actionTarget',`Ask the ${peer} to open Glidepair or its inbox.`)
  show('back',!connected)
  text('self',`${local} · This computer`)
  text('localAddr',s.Addr)
  text('remote',peer)
  text('peer',s.Peer || 'No active connection')
  text('status',s.Status)
  screenList('mine',s.Displays)
  screenList('theirs',s.Other)
  show('forget',s.Paired || s.Code)
  show('voice',s.Mac)
  received(s)
}

let changingClipboard = false
function clipboard(s) {
  show('clipboardPanel',s.Paired)
  if (!s.Paired) return
  const toggle = $('clipboard')
  if (!changingClipboard) toggle.checked = Boolean(s.Clipboard)
  toggle.disabled = changingClipboard || (!s.Clipboard && !(s.Online && s.CanClipboard))
  text('clipboardLabel',s.Mac ? 'Allow on this Mac' : 'Allow on this PC')
  text('clipboardState',!s.Online ? 'Disconnected. Clipboard sharing is paused.' :
    !s.CanClipboard ? 'Update Glidepair on both computers for two-way clipboard sharing.' :
    s.Clipboard && s.OtherClipboard ? 'On both ways. Mac ⌘C → Windows Ctrl+V. Windows Ctrl+C → Mac ⌘V.' :
    s.Clipboard ? 'Allow clipboard sharing on the ' + other(s) + ' too.' :
    s.OtherClipboard ? 'The other computer is ready. Allow sharing here to start.' :
    'Off on both computers.')
  mediaClipboard(s)
}
$('clipboard').onchange = async e => {
  const toggle = e.currentTarget
  changingClipboard = toggle.disabled = true
  try { await api.action('clipboard',toggle.checked ? 'on' : 'off') }
  catch (err) { toggle.checked = !toggle.checked; report(err) }
  finally { changingClipboard = false; poll() }
}

let changingMedia = false
function mediaClipboard(s) {
  const toggle = $('mediaSwitch')
  if (!changingMedia) toggle.checked = Boolean(s.ShareMedia)
  toggle.disabled = changingMedia || (!s.ShareMedia && !(s.Clipboard && s.Online && s.CanMedia))
  const active = s.Online && s.CanMedia && s.Clipboard && s.OtherClipboard && s.ShareMedia && s.OtherMedia
  text('mediaState',!s.Clipboard ? 'Allow the clipboard above first.' :
    !s.Online ? 'Paused until you reconnect.' :
    !s.CanMedia ? 'Update both computers to Glidepair 0.4.0 or later.' :
    !s.ShareMedia ? 'Off on this computer.' :
    !active ? 'Turn on both clipboard switches on the ' + other(s) + ' and keep it unlocked.' :
    s.MediaStatus || 'Ready to copy both ways.')
  show('mediaJob',active && s.MediaID)
  if (!active || !s.MediaID) return
  const done = Math.min(s.MediaDone || 0,s.MediaTotal || 0)
  $('mediaProgress').max = Math.max(1,s.MediaTotal || 0)
  $('mediaProgress').value = done
  text('mediaPercent',s.MediaTotal ? Math.floor(100*done/s.MediaTotal) + '%' : 'Preparing')
  $('mediaCancel').dataset.id = s.MediaID
}
$('mediaSwitch').onchange = async e => {
  const toggle = e.currentTarget
  changingMedia = toggle.disabled = true
  try { await api.action('clipboard-media',toggle.checked ? 'on' : 'off') }
  catch (err) { toggle.checked = !toggle.checked; report(err) }
  finally { changingMedia = false; poll() }
}
$('mediaCancel').onclick = e => send(e.currentTarget,'media-cancel',e.currentTarget.dataset.id)

function download(s) {
  const available = s.Mac && s.DownloadAvailable
  const section = $('download'), link = $('downloadLink')
  const slot = $(screen === 'details' ? 'downloadDetails' : 'downloadSetup')
  if (section.parentNode !== slot) slot.append(section)
  show('download',available)
  // The link comes from the Mac. Never send the panel token to the download server.
  const url = available && /^http:\/\/[\d.]+:\d+\/$/.test(s.DownloadURL) ? s.DownloadURL : ''
  if (url && link.getAttribute('href') !== url) link.href = url
  if (!url) link.removeAttribute('href')
  text('downloadLink',url)
  show('downloadLink',url)
  show('copyLink',url)
  text('downloadTitle',url ? 'Open this link on your Windows PC' : 'Get Glidepair for Windows')
  text('toggleLink',url ? 'Stop link' : 'Start download link')
  $('toggleLink').classList.toggle('primary',!url)
  const hash = available && /^[a-f0-9]{64}$/i.test(s.DownloadHash) ? s.DownloadHash : ''
  text('downloadHash',hash)
  show('checksum',hash)
}

$('toggleLink').onclick = () => send($('toggleLink'),'download',current?.DownloadURL ? 'stop' : 'start')
$('copyLink').onclick = () => submit($('copyLink'),() => navigator.clipboard.writeText($('downloadLink').textContent),
  () => { text('copyLink','Copied'); setTimeout(() => text('copyLink','Copy link'),1800) })

function screenList(id, list) {
  const items = (list || []).map(d => `${d.Primary ? 'Primary' : 'Display'} · ${d.W} × ${d.H} · ${d.Scale}% · (${d.X}, ${d.Y})`)
  if ($(id).textContent !== items.join('')) $(id).replaceChildren(...items.map(item => {
    const li = document.createElement('li')
    li.textContent = item
    return li
  }))
}

function received(s) {
  const o = connected && s.Offer
  show('incoming',o)
  if (o) {
    text('from',`From the ${other(s)} · ${o.Kind}`)
    text('item',o.Name?.replace(/[\u202a-\u202e\u2066-\u2069]/g,''))
    text('size',o.Kind === 'action' ? 'Run this action here?' : `${o.Size.toLocaleString()} bytes`)
    $('accept').value = $('reject').value = o.ID
  }
  show('received',s.Text && hiddenText !== s.Text)
  text('message',s.Text)
}

$('next').onclick = e => {
  const op = e.currentTarget.dataset.op
  if (op === 'accessibility' || op === 'monitoring') send(e.currentTarget,'input-help',op)
  else if (op) send(e.currentTarget,op)
}
$('revealApp').onclick = e => send(e.currentTarget,'input-help','reveal')
$('askInput').onclick = e => send(e.currentTarget,'permission')
$('pair').onclick = () => send($('pair'),'pair',$('code').textContent)
for (const op of ['flip','stop','share']) $(op).onclick = () => send($(op),op)
$('ipv4').oninput = () => show('dialIssue',false)
$('dial').onsubmit = e => {
  e.preventDefault()
  const address = $('ipv4').value.trim()
  show('dialIssue',false)
  submit(e.submitter,async () => {
    try { await api.action('dial',address) }
    catch (err) {
      if ($('ipv4').value.trim() !== address) return
      text('dialIssue',err.message)
      show('dialIssue',true)
    }
  })
}
$('task').oninput = () => { dirty = true }
$('label').onsubmit = e => {
  e.preventDefault()
  send(e.submitter,'label',$('task').value.trim(),() => { dirty = false })
}

function confirmAction(op) {
  const quit = op === 'quit'
  const dialog = $('confirm')
  text('question',quit ? 'Quit Glidepair?' : 'Forget the other computer?')
  const update = current?.Update
  const install = update?.Automatic && update.Phase === 'ready'
  text('consequence',quit ? 'This ends control and screen sharing. Both Codex jobs can keep running.' +
    (install ? ' Glidepair will install the downloaded update before closing.' : '') :
    'This disconnects the pair and stops pending messages and file transfers. Compare new codes before you connect again.')
  text('yes',quit ? (install ? 'Install & Quit' : 'Quit Glidepair') : 'Forget computer')
  dialog.returnValue = ''
  dialog.onclose = () => {
    if (dialog.returnValue !== 'ok') return
    send($(op),op,'',() => {
      if (!quit) return openPage('desk')
      closed = true
      sessionStorage.removeItem('glidepair')
      $('stop').disabled = true
      unavailable('Glidepair has closed. You can close this tab.')
    })
  }
  dialog.showModal()
}
$('quit').onclick = () => confirmAction('quit')
$('forget').onclick = () => confirmAction('forget')
for (const btn of document.querySelectorAll('[data-action]'))
  btn.onclick = () => send(btn,'action',btn.dataset.action)
for (const op of ['accept','reject'])
  $(op).onclick = () => send($(op),op,$(op).value,() => {
    if (op === 'accept' && current?.Offer?.Kind === 'text') hiddenText = null
  })
$('hideText').onclick = () => { hiddenText = current.Text; show('received',false) }
$('copy').onclick = () => submit($('copy'),() => navigator.clipboard.writeText($('message').textContent),
  () => { text('copy','Copied'); setTimeout(() => text('copy','Copy text'),1800) })
$('sendText').onsubmit = e => {
  e.preventDefault()
  const value = $('text').value
  if (new TextEncoder().encode(value).length > 16384) return report(new Error('Send up to 16 KiB of text.'))
  send(e.submitter,'text',value)
}

function choose(file) {
  selected = null
  show('chosen',false)
  if (!file) return
  if (file.size > 32*1024*1024) return report(new Error('Choose a file up to 32 MiB.'))
  selected = file
  text('filename',file.name)
  show('chosen',true)
}
$('pick').onclick = () => $('file').click()
$('file').onchange = () => { choose($('file').files[0]); $('file').value = '' }
$('drop').ondragover = e => { e.preventDefault(); $('drop').classList.add('drag') }
$('drop').ondragleave = () => $('drop').classList.remove('drag')
$('drop').ondrop = e => {
  e.preventDefault()
  $('drop').classList.remove('drag')
  if (e.dataTransfer.files.length !== 1) return report(new Error('Drop one file at a time.'))
  choose(e.dataTransfer.files[0])
}
$('upload').onclick = () => {
  const file = selected
  if (file) submit($('upload'),() => api.upload(file),() => { if (file === selected) choose(null) })
}
poll()
