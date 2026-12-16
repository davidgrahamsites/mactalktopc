import * as api from './api.js'

export function position(event, rect) {
  if (!rect.width || !rect.height) return null
  const x = (event.clientX-rect.left) / rect.width, y = (event.clientY-rect.top) / rect.height
  if (x < 0 || x > 1 || y < 0 || y > 1) return null
  return { X: Math.round(x * 10000), Y: Math.round(y * 10000) }
}

export function viewer(canvas, status, fail) {
  const ctx = canvas.getContext('2d', {alpha:false})
  let active = false, armed = false, running = false, generation = 0
  let timer, last, held = 0
  const queue = []
  const blank = () => {
    canvas.hidden = true
    ctx.clearRect(0,0,canvas.width,canvas.height)
  }

  function dispatch(pt, Button, Down) {
    if (!Button && queue.at(-1)?.Button === 0) queue.pop()
    queue.push({...pt, Button, Down})
    drain()
  }

  async function drain() {
    if (running) return
    running = true
    try {
      while (queue.length) await api.point(queue.shift())
    } catch (err) {
      queue.length = 0
      held = 0
      fail(err)
    } finally { running = false }
  }

  function release() {
    if (held) dispatch(last, held, false)
    held = 0
  }
  function disable() {
    queue.length = 0
    release()
    armed = false
    canvas.classList.remove('interactive')
  }

  canvas.oncontextmenu = e => e.preventDefault()
  canvas.onpointermove = e => {
    if (!armed || !e.isPrimary) return
    const pt = position(e,canvas.getBoundingClientRect())
    if (!pt) return
    last = pt
    dispatch(pt, 0, false)
  }
  canvas.onpointerdown = e => {
    if (!armed || !e.isPrimary || held || ![0,2].includes(e.button)) return
    const pt = position(e,canvas.getBoundingClientRect())
    if (!pt) return
    canvas.setPointerCapture(e.pointerId)
    held = e.button === 0 ? 1 : 2
    last = pt
    dispatch(pt, held, true)
  }
  canvas.onpointerup = canvas.onpointercancel = canvas.onlostpointercapture = release
  window.addEventListener('blur', release)

  async function render(n) {
    let image, wait = 110
    try {
      const data = await api.frame()
      if (n !== generation) return
      image = await createImageBitmap(data)
      if (n !== generation) return
      if (canvas.width !== image.width || canvas.height !== image.height) {
        release()
        canvas.width = image.width
        canvas.height = image.height
      }
      ctx.drawImage(image,0,0)
      canvas.hidden = false
      status.textContent = armed ? 'Pointer control on. Use the screen edge for the keyboard.' : 'View only'
    } catch {
      if (n !== generation) return
      release()
      blank()
      status.textContent = 'Waiting for a fresh screen image…'
      wait = 700
    } finally {
      image?.close()
      if (n === generation) timer = setTimeout(() => render(n),wait)
    }
  }

  return (view, control, peer) => {
    const show = view && !document.hidden
    if (!show || !control) disable()
    if (show && control) {
      armed = true
      canvas.classList.add('interactive')
    }
    if (!show) status.textContent = `Select Share screen on ${peer} to see its primary display here.`
    if (active === show) return
    active = show
    clearTimeout(timer)
    generation++
    blank()
    if (active) {
      status.textContent = 'Loading the other display…'
      render(generation)
    }
  }
}
