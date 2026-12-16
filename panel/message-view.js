// All peer data is text. No HTML or external previews.
export const $ = id => document.getElementById(id)
export function element(tag, cls, text) {
  const node = document.createElement(tag)
  node.className = cls
  if (text != null) node.textContent = text
  return node
}
export function button(name, action, cls = '') {
  const b = element('button', cls, name)
  b.type = 'button'
  b.onclick = action
  return b
}
export const summary = m => m?.File?.Name || m?.Text || 'New conversation'
export const size = n => {
  const units = ['B', 'KiB', 'MiB', 'GiB']
  const i = Math.max(0, Math.min(units.length - 1, Math.floor(Math.log2(n) / 10)))
  return Number((n / 1024**i).toFixed(2)) + ' ' + units[i]
}

function linkText(node, text) {
  for (const part of text.split(/(https?:\/\/[^\s<>"\u202a-\u202e\u2066-\u2069]+)/ig)) {
    if (/^https?:\/\//i.test(part)) {
      let url
      try { url = new URL(part) } catch {}
      if (url && !url.username && !url.password) {
        const a = element('a', '', part)
        a.target = '_blank'
        a.rel = 'noopener noreferrer'
        a.href = url.href
        node.append(a)
        continue
      }
    }
    node.append(part)
  }
}

async function copy(text, report) {
  try {
    await navigator.clipboard.writeText(text)
  } catch {
    const tmp = element('textarea', '', text)
    const focus = document.activeElement
    tmp.style.position = 'fixed'
    tmp.style.opacity = 0
    document.body.append(tmp)
    try {
      tmp.select()
      if (!document.execCommand('copy')) throw new Error()
    } catch {
      return report('Select the text and copy it manually.')
    } finally {
      tmp.remove()
      focus?.focus({preventScroll:true})
    }
  }
  report('Copied')
}

export function sidebar(threads, selected, select) {
  const query = $('search').value.trim().toLowerCase()
  const nodes = []
  for (const t of threads.values()) {
    if (!t.title.toLowerCase().includes(query)) continue
    const b = button('', () => select(t.id), 'item' + (t.id === selected ? ' active' : ''))
    b.title = t.title
    if (t.unread) b.append(element('b', 'badge', t.unread))
    b.append(element('span', 'clip', t.title))
    if (t.tag) b.append(element('small', 'clip', t.tag))
    b.append(element('small', 'clip', t.draft.job ? 'Preparing file…' :
      t.draft.file || t.draft.text ? 'Draft · ' + (t.draft.file?.name || t.draft.text) : summary(t.last)))
    if (t.id === selected) b.setAttribute('aria-current', 'true')
    b.dataset.thread = t.id
    nodes.push(b)
  }
  if (!nodes.length) nodes.push(element('p', 'muted', 'No matching thread.'))
  const previous = document.activeElement?.dataset?.thread
  $('list').replaceChildren(...nodes)
  if (previous) nodes.find(n => n.dataset.thread === previous)?.focus({preventScroll:true})
}

const labels = {
  offered:'No file data received', waiting:'Waiting for Save', queued:'Waiting to transfer',
  receiving:'Saving', sending:'Sending', paused:'Paused', checking:'Checking file',
  unavailable:'File unavailable', canceled:'Canceled', declined:'Declined', saved:'Saved', error:'Transfer stopped'
}
const terminal = new Set(['declined','saved','canceled','unavailable'])
function fileCard(m, out, ctx) {
  const box = element('div', 'file')
  const row = element('div', 'row')
  const name = element('div', 'name')
  const clean = m.File.Name.replace(/[\u202a-\u202e\u2066-\u2069]/g, '')
  const ext = clean.match(/\.([\da-z]{1,4})$/i)?.[1].toUpperCase() || 'FILE'
  name.append(element('bdi', 'filename', clean), element('small', '', size(m.File.Size) + ' · From ' + (out ? 'this ' : '') + m.Author))
  row.append(element('span', 'type', ext), name)
  const status = m.Status || {}
  const state = status.State || (out ? 'waiting' : 'offered')
  function action(label, op, cls) {
    const b = button(label, () => ctx.fileAction(m.ID, op), cls)
    b.disabled = ctx.busy.has(m.ID)
    b.dataset.action = op
    return b
  }
  if (!out) {
    if (state === 'offered') row.append(action('Save', 'save', 'primary'))
    if (state === 'receiving' || state === 'queued') row.append(action('Pause', 'pause'))
    if (state === 'paused') row.append(action('Resume', 'resume'))
    if (state === 'error') row.append(action('Retry', 'retry'))
  }
  const line = element('div', 'row between')
  box.append(row)
  let label = labels[state] || 'Waiting'
  if (state === 'saved') label = out ? 'Saved on ' + ctx.peer : 'Saved in Glidepair Inbox'
  if (state === 'waiting' && !m.Delivered) label = 'File offer queued'
  if (['queued', 'sending', 'receiving', 'paused'].includes(state)) {
    const progress = element('progress', '')
    progress.max = Math.max(1, m.File.Size)
    progress.value = status.Done || 0
    progress.setAttribute('aria-label', 'Transfer progress')
    box.append(progress)
    if (!ctx.online && state !== 'paused') label = 'Waiting for ' + ctx.peer
    label += ' · ' + Math.floor(progress.position * 100) + '%'
  }
  if (status.Error) label += ' · ' + status.Error
  line.append(element('span', 'muted', label))
  if (!out && state === 'saved') line.append(action('Open folder', 'folder'))
  if (!out && state === 'offered') line.append(action('Decline', 'decline'))
  else if (!terminal.has(state)) line.append(action('Cancel', 'cancel'))
  box.append(line)
  return box
}

function jump(id) {
  const entry = $('m' + id)
  if (!entry) return
  entry.scrollIntoView({block:'center'})
  entry.classList.add('flash')
  setTimeout(() => entry.classList.remove('flash'), 1200)
}

const clock = new Intl.DateTimeFormat(undefined, {hour:'numeric', minute:'2-digit'})
function message(m, parent, ctx) {
  const out = m.Author === ctx.local
  const entry = element('article', 'entry' + (out ? ' out' : ''))
  entry.id = 'm' + m.ID
  const label = element('div', 'meta')
  const stamp = element('time', '', Math.abs(m.At) <= 8.64e15 ? clock.format(m.At) : 'Unknown time')
  stamp.title = new Date(m.At).toLocaleString()
  label.append(element('span', '', out ? 'This ' + m.Author : m.Author), stamp,
    button('Reply', () => ctx.reply(m.ID)))
  if (m.Text) label.append(button('Copy', () => copy(m.Text, ctx.note)))
  entry.append(label)
  if (m.Text || m.Reply) {
    const bubble = element('div', 'bubble')
    if (m.Reply) {
      const quote = button(parent ? '↩ ' + summary(parent) : 'Waiting for original…',
        () => jump(m.Reply), 'quote clip')
      quote.disabled = !parent
      bubble.append(quote)
    }
    if (m.Text) linkText(bubble, m.Text)
    entry.append(bubble)
  }
  if (m.File) entry.append(fileCard(m, out, ctx))
  if (out) entry.append(element('small', '', m.Delivered ? 'Delivered' : 'Queued'))
  return entry
}

// Keep the current selection, scroll position and focused controls as progress updates arrive.
export function timeline() {
  let thread, rows = new Map()
  const positions = new Map()
  const log = $('log')
  function remember() {
    if (!thread || !log.clientHeight) return
    if (log.scrollHeight - log.clientHeight - log.scrollTop < 48) {
      positions.delete(thread)
      return
    }
    const top = log.getBoundingClientRect().top
    for (const {node} of rows.values()) {
      const rect = node.getBoundingClientRect()
      if (node.isConnected && rect.bottom > top) {
        positions.set(thread, {id:node.id, offset:rect.top - top})
        return
      }
    }
  }
  const draw = (t, ctx, reset) => {
    const first = reset || t.id !== thread
    const bottom = log.scrollHeight - log.clientHeight - log.scrollTop < 48
    if (first) {
      if (thread !== t.id) remember()
      rows.clear()
      thread = t.id
      log.replaceChildren()
    }
    const posts = new Map(t.items.map(m => [m.ID, m]))
    let lastDay = '', cursor = log.firstChild, unread
    const today = new Date().toLocaleDateString()
    function place(node) {
      if (cursor !== node) log.insertBefore(node, cursor)
      cursor = node.nextSibling
    }
    for (const m of t.items) {
      const day = new Date(m.At).toLocaleDateString()
      if (day !== lastDay) {
        lastDay = day
        const title = day === today ? 'Today' : day
        if (cursor?.classList.contains('day') && cursor.textContent === title) place(cursor)
        else place(element('div', 'day', title))
      }
      const parent = posts.get(m.Reply)
      const key = JSON.stringify([m.Delivered, !!parent, m.Status, m.File && ctx.online, ctx.busy.has(m.ID)])
      let row = rows.get(m.ID)
      if (row?.key !== key) {
        const fresh = message(m, parent, ctx)
        if (row && row.node === cursor) {
          const focus = row.node.contains(document.activeElement) ? document.activeElement : null
          cursor.replaceWith(fresh)
          cursor = fresh
          if (focus) {
            const replacement = [...fresh.querySelectorAll('button')].find(b => b.textContent === focus.textContent)
            replacement?.focus({preventScroll:true})
          }
        }
        row = {key, node:fresh}
        rows.set(m.ID, row)
      }
      place(row.node)
      if (!m.Read && m.Author !== ctx.local && !unread) unread = row.node
    }
    while (cursor) {
      const next = cursor.nextSibling
      cursor.remove()
      cursor = next
    }
    if (!t.items.length) log.append(element('div', 'day', 'Send the first message'))
    const saved = first && positions.get(t.id)
    const anchor = saved && $(saved.id)
    if (anchor) log.scrollTop += anchor.getBoundingClientRect().top - log.getBoundingClientRect().top - saved.offset
    else if (first && unread) unread.scrollIntoView({block:'start'})
    else if (first || bottom) log.scrollTop = log.scrollHeight
  }
  draw.remember = remember
  return draw
}
