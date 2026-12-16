import { connectionTools } from './updates.js'
import * as api from './api.js'
import {Threads, id} from './message-threads.js'
import {$, element, button, sidebar, timeline, summary, size} from './message-view.js'

let version = '', pollTimer, serial = 0, data, threads, toast, searchDelay, readDelay, reading = false
let local, peer, picked
const busy = new Set()
const log = $('log'), draft = $('draft')
let paintLog = timeline()

function note(text) {
  clearTimeout(toast)
  $('error').textContent = text
  $('error').hidden = !text
  if (text) toast = setTimeout(() => note(''), 6000)
}
const report = e => note(e.message || 'Check the local Glidepair app.')

// The thread revision does not change when the network address or update changes.
const tools = connectionTools(refreshTools, report)
let toolTimer, requestID = 0
async function refreshTools() {
  clearTimeout(toolTimer)
  const id = ++requestID
  let delay = 3500
  try {
    const s = await api.state()
    if (id !== requestID) return
    tools.paint(s)
    if (['checking', 'downloading'].includes(s.Update?.Phase)) delay = 650
  } catch {
    if (id === requestID) tools.paint(null)
  } finally {
    if (id === requestID) toolTimer = setTimeout(refreshTools, document.hidden ? 12000 : delay)
  }
}
document.addEventListener('visibilitychange', () => { if (!document.hidden) refreshTools() })
refreshTools()

async function poll() {
  clearTimeout(pollTimer)
  const current = ++serial
  try {
    const next = await api.messages(version)
    if (current !== serial) return
    if (next) {
      const changed = threads?.generation !== next.Generation
      local = next.Mac ? 'Mac' : 'Windows'
      peer = next.Mac ? 'Windows' : 'Mac'
      if (changed) {
        const old = threads
        paintLog = timeline()
        threads = new Threads(next.Generation, local)
        if (old && !old.generation) {
          // Before first pairing only local drafts exist. Carry them into the new pair unsent.
          threads.drafts = old.drafts
          threads.select(old.selected)
          threads.save()
        }
        old?.forget()
        busy.clear()
        $('search').value = ''
        $('naming').close()
        picked = null
      }
      data = next
      $('shell').hidden = false
      $('online').classList.toggle('connected', next.Online && next.Ready)
      $('online').textContent = next.Online && next.Ready ? 'Connected' : next.Ready ? 'Offline' : 'Waiting'
      const notice = next.Notice || (!next.Ready ? 'Open Glidepair on both computers to enable Messages.' : '')
      $('notice').hidden = !notice
      $('notice').textContent = notice
      $('pair').textContent = 'This ' + local + '  ↔  ' + peer
      $('stop').disabled = false
      render(changed)
      version = next.Revision || ''
    }
  } catch (e) {
    if (current !== serial) return
    version = ''
    $('notice').textContent = 'Reopen Messages from Glidepair. ' + e.message
    $('notice').hidden = false
    $('shell').hidden = true
    $('stop').disabled = true
    $('online').textContent = 'Unavailable'
    $('online').classList.remove('connected')
  } finally {
    if (current === serial) pollTimer = setTimeout(poll, document.hidden ? 2400 : 550)
  }
}

function list() {
  sidebar(threads.items, threads.selected, select)
}
function render(reset = false) {
  threads.index(data.Posts || [])
  list()
  const t = threads.current
  $('title').textContent = $('title').title = t.title
  $('subtitle').textContent = t.tag || (!data.Ready ? 'Draft only' : data.Online ?
    local + ' ↔ ' + peer : peer + ' offline · Messages will queue')
  if (reset) {
    draft.value = t.draft.text
    fit()
  }
  compose()
  paintLog(t, {local, peer, reply, busy, note, fileAction, online:data.Online}, reset)
  scrolled()
}

function select(key) {
  threads.select(key)
  $('shell').classList.remove('browse')
  render(true)
  draft.focus({preventScroll:true})
}

function scrolled() {
  const atEnd = log.scrollHeight - log.clientHeight - log.scrollTop < 48
  $('latest').hidden = atEnd
  clearTimeout(readDelay)
  readDelay = setTimeout(markVisible, 180)
}
async function markVisible() {
  if (reading || !threads?.current?.unread || document.hidden || !document.hasFocus() ||
      $('naming').open || !log.clientHeight || !data.Ready) return
  const t = threads.current
  const bounds = log.getBoundingClientRect()
  const visible = t.items.findLast(m => {
    if (m.Read || m.Author === local) return false
    const rect = $('m' + m.ID)?.getBoundingClientRect()
    return rect && rect.bottom > bounds.top + 8 && rect.top < bounds.bottom - 8
  })
  if (!visible) return
  reading = true
  try {
    await api.post({Action:'read', Generation:data.Generation, Thread:t.id, ID:visible.ID})
    poll()
  } catch (e) { report(e) }
  finally { reading = false }
}

function fit() {
  draft.style.height = 'auto'
  draft.style.height = draft.scrollHeight + 'px'
}
function canSend(d) {
  return !!(data.Ready && data.Generation && !d.job && (d.text.trim() || d.file))
}
function compose() {
  const t = threads.current, d = t.draft
  const parent = t.items.find(m => m.ID === d.reply)
  const chips = $('chips')
  const focus = chips.contains(document.activeElement) ? document.activeElement.textContent : null
  function chip(text, label, action) {
    const n = element('div', 'chip')
    const b = button(label, action)
    b.disabled = !!d.job && !d.job.preparing
    n.append(element('span', 'clip', text), b)
    chips.append(n)
  }
  chips.replaceChildren()
  if (d.job) {
    chip(d.job.label, 'Cancel', () => { d.job.canceled = true; d.job.label = 'Canceling…'; compose() })
  } else {
    if (parent) chip('Reply to “' + summary(parent) + '”', 'Remove reply', () => { d.reply = ''; edit() })
    if (d.file) chip(d.file.name + ' · ' + size(d.file.size), 'Remove file', () => { d.file = null; edit() })
  }
  if (focus) [...chips.querySelectorAll('button')].find(b => b.textContent === focus)?.focus({preventScroll:true})
  draft.readOnly = !!d.job
  $('attach').disabled = !!d.job || !!d.file
  $('send').disabled = !canSend(d)
  $('note').textContent = d.job?.label || (d.file ? 'Send this file to “' + t.title + '”.' :
    'Attach or drop one file up to 8 GiB.')
}
function edit() {
  const d = threads.current.draft
  d.id = ''
  d.retry = false
  threads.save()
  compose()
  clearTimeout(searchDelay)
  searchDelay = setTimeout(list, 180)
}
function reply(ID) {
  if (threads.current.draft.job) return
  threads.current.draft.reply = ID
  edit()
  draft.focus()
}

function choose(files, thread) {
  if (!thread || !files.length || thread !== threads.current?.id) return
  const d = threads.current.draft
  if (files.length !== 1 || d.file || d.job) return note('Attach one file at a time.')
  if (files[0].size > 8 * 1024**3) return note('Choose a file up to 8 GiB.')
  d.file = files[0]
  edit()
  draft.focus()
}

async function send() {
  const pair = threads, t = pair.current, d = t.draft
  if (!canSend(d)) return
  if (new TextEncoder().encode(d.text).length > 8192) return note('Send up to 8 KiB of text.')
  const ID = d.id ||= id()
  const Generation = pair.generation
  const command = {Action:'send', ID, Generation, Thread:t.id, Title:t.title, Text:d.text, Reply:d.reply || '', Attach:!!d.file}
  const job = d.job = {
    preparing:!!d.file, label:d.file ? 'Preparing file…' : 'Sending…',
    progress(bytes) {
      if (this.canceled) return
      this.label = 'Preparing · ' + size(bytes) + ' of ' + size(d.file.size)
      if (d === threads.current.draft) compose()
    }
  }
  note('')
  compose()
  list()
  try {
    let recorded = false
    if (d.file && d.retry) {
      // A lost HTTP reply can leave a committed post. Retry its immutable ID first.
      try { await api.post(command); recorded = true }
      catch (error) { if (!error.message.includes('finish preparing the attachment')) throw error }
    }
    if (d.file && !recorded) await api.prepare(d.file, Generation, ID, job)
    if (job.canceled || pair !== threads) return
    job.preparing = false
    job.label = 'Sending…'
    if (d === threads.current.draft) compose()
    if (!recorded) {
      d.retry = true
      await api.post(command)
    }
    d.retry = false
    if (pair !== threads) return
    d.text = d.id = d.reply = ''
    d.file = null
    pair.save()
    if (d === threads.current.draft) {
      draft.value = ''
      fit()
      log.scrollTop = log.scrollHeight
      draft.focus({preventScroll:true})
    }
  } catch (e) {
    if (!job.canceled && pair === threads) report(e)
  } finally {
    if (d.file) await api.post({Action:'discard', Generation, ID}).catch(() => {})
    d.job = null
    if (pair === threads) {
      if (d === threads.current.draft) compose()
      list()
      poll()
    }
  }
}

async function fileAction(ID, Action) {
  if (busy.has(ID)) return
  const Generation = threads.generation
  busy.add(ID)
  render()
  try {
    await api.post({Action, Generation, ID})
  } catch (e) { report(e) }
  finally { busy.delete(ID); render(); poll() }
}

$('search').oninput = list
$('new').onclick = $('addnew').onclick = () => {
  $('name').value = ''
  $('naming').showModal()
}
$('cancel').onclick = () => $('naming').close()
$('create').onsubmit = e => {
  const name = $('name').value.trim()
  if (!name) return e.preventDefault()
  $('search').value = ''
  select(threads.create(name))
}
$('naming').onclose = () => { draft.focus({preventScroll:true}); scrolled() }
$('back').onclick = () => { paintLog.remember(); $('shell').classList.add('browse'); $('search').focus() }
$('composer').onsubmit = e => { e.preventDefault(); send() }
draft.oninput = () => { threads.current.draft.text = draft.value; fit(); edit() }
draft.onkeydown = e => {
  if (e.key === 'Enter' && !e.shiftKey && !e.isComposing) {
    e.preventDefault()
    if (!e.repeat) send()
  }
}
$('attach').onclick = () => { picked = threads.selected; $('file').click() }
$('file').onchange = () => { choose($('file').files, picked); $('file').value = ''; picked = null }
document.addEventListener('dragover', e => e.preventDefault())
document.addEventListener('drop', e => e.preventDefault())
$('chat').ondragover = e => {
  if (e.dataTransfer.types.includes('Files')) $('chat').classList.add('drag')
}
$('chat').ondragleave = e => {
  if (!$('chat').contains(e.relatedTarget)) $('chat').classList.remove('drag')
}
$('chat').ondrop = e => {
  e.preventDefault()
  $('chat').classList.remove('drag')
  choose(e.dataTransfer.files, threads.selected)
}
draft.onpaste = e => {
  if (!e.clipboardData?.files.length) return
  e.preventDefault()
  choose(e.clipboardData.files, threads.selected)
}
$('stop').onclick = () => api.action('stop').then(() => note('Control and screen sharing stopped.')).catch(report)
$('latest').onclick = () => { log.scrollTop = log.scrollHeight }
log.onscroll = scrolled
addEventListener('focus', scrolled)
addEventListener('resize', scrolled)
document.addEventListener('visibilitychange', () => { if (!document.hidden) { poll(); scrolled() } })
addEventListener('keydown', e => {
  if (e.key === 'Escape' && !e.isComposing && !e.repeat && !$('naming').open) $('stop').click()
})
addEventListener('beforeunload', e => {
  if (threads && [...threads.drafts.values()].some(d => d.job)) {
    e.preventDefault()
    e.returnValue = true
  }
})
poll()
