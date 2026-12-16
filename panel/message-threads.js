export function id() {
  const bytes = crypto.getRandomValues(new Uint8Array(16))
  return Array.from(bytes, n => n.toString(16).padStart(2, '0')).join('')
}

// Session drafts hold text and reply IDs. File references never leave browser memory until Send.
function remember(storage, key, value) {
  try {
    if (value === undefined) return window[storage].getItem(key)
    if (!value) window[storage].removeItem(key)
    else window[storage].setItem(key, value)
  } catch { /* A private browser may disable storage. Keep using memory. */ }
}

export class Threads {
  constructor(generation, local) {
    this.generation = generation
    this.local = local
    this.drafts = new Map()
    this.items = new Map()
    this.prefix = 'glidepair.messages.' + generation
    this.selected = remember('localStorage', this.prefix)
    try {
      const saved = JSON.parse(remember('sessionStorage', this.prefix) || '[]')
      for (const [key, d] of saved) {
        if (/^[a-f0-9]{32}$/.test(key) && typeof d.text === 'string' && typeof d.title === 'string')
          this.drafts.set(key, {title:d.title, text:d.text, reply:d.reply})
      }
    } catch { /* Stale session data should not block delivery. */ }
  }

  save() {
    const saved = []
    for (const [key, d] of this.drafts) {
      if (d.text || d.reply || !this.items.get(key)?.last)
        saved.push([key, {title:d.title, text:d.text, reply:d.reply}])
    }
    remember('sessionStorage', this.prefix, saved.length ? JSON.stringify(saved) : null)
  }

  forget() {
    for (const d of this.drafts.values()) if (d.job) d.job.canceled = true
    remember('sessionStorage', this.prefix, null)
    remember('localStorage', this.prefix, null)
  }

  create(title) {
    const key = id()
    this.drafts.set(key, {title, text:''})
    this.select(key)
    this.save()
    return key
  }

  select(key) {
    this.selected = key
    remember('localStorage', this.prefix, key)
  }

  get current() {
    return this.items.get(this.selected)
  }

  // The server supplies posts in logical order. Sort conversations by each last post.
  index(posts) {
    const items = new Map()
    const counts = new Map()
    const add = (key, title, creator) => {
      const draft = this.drafts.get(key) || {title, text:''}
      this.drafts.set(key, draft)
      counts.set(title, (counts.get(title) || 0) + 1)
      const t = {id:key, title, creator, draft, items:[], unread:0}
      items.set(key, t)
      return t
    }
    for (const post of posts) {
      const t = items.get(post.Thread) || add(post.Thread, post.Title, post.Creator)
      t.items.push(post)
      t.last = post
      if (post.Author !== this.local && !post.Read) t.unread++
      items.delete(t.id)
      items.set(t.id, t)
    }
    if (!items.size && !this.drafts.size) this.create('General')
    for (const [key, d] of this.drafts) {
      if (!items.has(key)) add(key, d.title, this.local)
    }
    for (const t of items.values()) {
      if (counts.get(t.title) > 1) t.tag = t.creator + ' · ' + t.id.slice(0, 6)
    }
    this.items = new Map([...items].reverse())
    if (!this.current) this.select(this.items.keys().next().value)
  }
}
