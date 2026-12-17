import * as api from './api.js'

export function position(event, rect) {
  const x = (event.clientX - rect.left) / rect.width
  const y = (event.clientY - rect.top) / rect.height
  if (![x,y].every(n => Number.isFinite(n) && n >= 0 && n <= 1)) return null
  return { X: Math.round(x * 10000), Y: Math.round(y * 10000) }
}

const lifetime = 4000
const valid = frame => frame?.id && performance.now() - frame.start < lifetime &&
  Date.now() - frame.wall < lifetime

// The viewer has no motion channel. Only a complete click on a frozen frame
// can generate one request. The receiver also checks the frame and both grants.
export function viewer(canvas, status, fail, target, refresh) {
  const ctx = canvas.getContext('2d', {alpha:false})
  let active = false, allowed = false, spent = false
  let timer, expiry, generation = 0, frame, frozen, press
  let notice = '', until = 0

  function show(message) {
    if (status.textContent !== message) status.textContent = message
    target.hidden = !allowed || spent
    target.disabled = !frozen && !valid(frame)
    target.textContent = frozen ? 'Cancel targeting' : 'Target one click'
    canvas.classList.toggle('interactive', Boolean(frozen))
    canvas.closest('#viewer').classList.toggle('targeting', Boolean(frozen))
  }

  function blank() {
    frame = null
    canvas.hidden = true
    ctx.clearRect(0,0,canvas.width,canvas.height)
  }

  function release() {
    clearTimeout(expiry)
    const id = press?.id
    frozen = press = null
    if (id !== undefined && canvas.hasPointerCapture(id)) canvas.releasePointerCapture(id)
  }

  // Ignore an in-flight fetch or decode if the screen was frozen or revoked.
  async function render(n) {
    const start = performance.now(), wall = Date.now()
    let image, wait = 110
    try {
      const data = await api.frame()
      if (n !== generation) return
      image = await createImageBitmap(data.image)
      if (n !== generation) return
      if (canvas.width !== image.width || canvas.height !== image.height) {
        canvas.width = image.width
        canvas.height = image.height
      }
      ctx.drawImage(image,0,0)
      canvas.hidden = false
      // Still images can keep the same ID while fresh captures arrive.
      // Freeze the time of this exact fetch along with its signed-off image.
      frame = {id:data.id, start, wall}
      show(performance.now() < until ? notice : allowed && !spent && !valid(frame) ?
        'View only. Waiting for a fresh frame…' : 'View only')
    } catch {
      if (n !== generation) return
      blank()
      show('Waiting for a fresh screen image…')
      wait = 700
    } finally {
      image?.close()
      if (n === generation) timer = setTimeout(() => render(n),wait)
    }
  }

  function cancel(message = 'Target canceled. View only.') {
    if (!frozen) return
    release()
    frame = null
    notice = message
    until = performance.now()+2200
    show(message)
    if (active) render(++generation)
  }

  target.onclick = () => {
    if (frozen) return cancel()
    if (!active || !allowed || spent || document.hidden) return
    if (!valid(frame)) return show('View only. Waiting for a fresh frame…')
    generation++
    clearTimeout(timer)
    frozen = frame
    expiry = setTimeout(() => cancel('Target expired. View only.'), lifetime - (performance.now()-frame.start))
    show('Frozen. Click once within 4 seconds. Dragging cancels.')
  }

  function validEvent(e) {
    return active && allowed && !spent && frozen && valid(frozen) && e.isTrusted && e.isPrimary &&
      !document.hidden && !e.shiftKey && !e.altKey && !e.ctrlKey && !e.metaKey
  }
  function samePress(e) {
    return press && press.id === e.pointerId && canvas.hasPointerCapture(press.id) &&
      Math.hypot(e.clientX-press.x, e.clientY-press.y) <= 4
  }
  canvas.onpointerdown = e => {
    if (!frozen) return
    if (!validEvent(e) || press || e.button !== 0 || e.buttons !== 1) return cancel()
    const rect = canvas.getBoundingClientRect()
    const point = position(e, rect)
    if (!point) return cancel()
    try { canvas.setPointerCapture(e.pointerId) } catch { return cancel() }
    press = {id:e.pointerId, x:e.clientX, y:e.clientY, point, rect}
  }
  canvas.onpointermove = e => {
    if (press && (!validEvent(e) || !samePress(e) || e.buttons !== 1)) cancel('Drag canceled. View only.')
  }
  canvas.onpointerup = async e => {
    if (!frozen) return
    if (!validEvent(e) || !samePress(e) || e.button !== 0 || e.buttons !== 0) return cancel()
    const rect = canvas.getBoundingClientRect()
    if (!position(e,rect) || ['left','top','width','height'].some(k => rect[k] !== press.rect[k])) return cancel()
    const point = {Frame:frozen.id, ...press.point}
    // Latch before sending. A delayed poll with the previous grants must not
    // enable another click while the receiver consumes the first one.
    spent = true
    cancel('Sending one click…')
    try {
      await api.point(point)
      notice = 'View only. Check the click result above.'
      until = performance.now()+2200
    } catch (err) {
      until = 0
      if (err.status === 400) {
        // The app rejected this target before sending. Discard this frame
        // and require a new deliberate action on a refreshed image.
        spent = false
        frame = null
      }
      fail(err)
    } finally { refresh() }
  }

  canvas.onpointercancel = canvas.onlostpointercapture = () => cancel()
  canvas.oncontextmenu = e => { if (frozen) { e.preventDefault(); cancel() } }
  window.addEventListener('blur', () => cancel())
  window.addEventListener('resize', () => cancel())
  document.addEventListener('pointerdown', e => {
    if (e.target !== canvas && e.target !== target) cancel()
  })
  document.addEventListener('keydown', e => { if (e.key === 'Escape') cancel() })

  return (view, control, peer, disarmed = false) => {
    const visible = view && !document.hidden
    const grant = visible && control
    if (disarmed) spent = false
    if (!visible) show('Select Share screen on the ' + peer + ' to see its primary display here.')
    if (active === visible && allowed === grant) return
    active = visible
    allowed = grant
    generation++
    clearTimeout(timer)
    release()
    blank()
    if (active) {
      show('Loading the other display…')
      render(generation)
    } else {
      until = 0
      show('Select Share screen on the ' + peer + ' to see its primary display here.')
    }
  }
}
