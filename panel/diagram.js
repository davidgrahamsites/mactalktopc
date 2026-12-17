import { edgeReady, edgeTrip } from './pointer.js'

// Display IDs and task labels arrive from the peer. Only finite geometry enters SVG.
function safeDisplay(d) {
  return d && [d.X,d.Y,d.W,d.H].every(v => Number.isSafeInteger(v) && Math.abs(v) <= 1e6) && d.W > 0 && d.H > 0
}

// Match desk/map.go. A shared outer edge belongs to the primary display,
// then the first stable ID. Never interpolate display IDs into SVG.
export function selectedDisplay(list, right) {
  const side = d => right ? d.X+d.W-1 : d.X
  return list.reduce((index, d, i) => {
    const current = list[index]
    const delta = side(d) - side(current)
    if (delta) return (right ? delta > 0 : delta < 0) ? i : index
    if (!!d.Primary !== !!current.Primary) return d.Primary ? i : index
    return String(d.ID) < String(current.ID) ? i : index
  }, 0)
}

export function bounds(displays) {
  const valid = (displays || []).filter(safeDisplay)
  if (!valid.length) return []
  const left = Math.min(...valid.map(d => d.X)), top = Math.min(...valid.map(d => d.Y))
  const width = Math.max(...valid.map(d => d.X+d.W)) - left
  const height = Math.max(...valid.map(d => d.Y+d.H)) - top
  const scale = Math.min(280 / width, 136 / height)
  return valid.map(d => ({
    x: (d.X-left)*scale + (300-width*scale)/2, y: (d.Y-top)*scale + (142-height*scale)/2,
    w: d.W*scale, h: d.H*scale
  }))
}

function wallpaper(id, blue) {
  const [a,b,c,d] = blue ? ['#0629ae','#1676ff','#75edff','#eefaff'] :
    ['#b72d27','#fa5d19','#ffaf55','#fff4d4']
  return `<defs>
    <linearGradient id="${id}-base" x1="0" y1="0" x2="1" y2="1">
      <stop stop-color="${c}"/><stop offset=".56" stop-color="${b}"/><stop offset="1" stop-color="${a}"/>
    </linearGradient>
    <linearGradient id="${id}-ribbon" x1=".2" y1=".1" x2=".9" y2=".9">
      <stop stop-color="${d}"/><stop offset=".35" stop-color="${c}"/><stop offset=".75" stop-color="${b}"/><stop offset="1" stop-color="${a}"/>
    </linearGradient>
    <linearGradient id="${id}-metal" x1="0" y1="0" x2="0" y2="1">
      <stop stop-color="#57718c"/><stop offset=".73" stop-color="#9cb2c7"/><stop offset="1" stop-color="#627895"/>
    </linearGradient>
    <g id="${id}-art">
      <rect width="240" height="135" fill="url(#${id}-base)"/>
      <path d="M-8 114C90 133 108-18 187-2S230 76 280 65L274 152H-8Z" fill="url(#${id}-ribbon)"/>
      <path d="M-2 142C102 154 111 3 220 18S196 141 286 99V142Z" fill="url(#${id}-ribbon)"/>
      <path d="M45 144C130 123 154 17 248 53V145Z" fill="url(#${id}-ribbon)"/>
      <path d="M119 143Q207 58 260 83V155Z" fill="url(#${id}-base)"/>
    </g></defs>`
}

function monitor(id, {x,y,w,h}, single, mirror, active, edge) {
  const inset = Math.min(w/12, h/12, 5)
  const foot = single ? `<g transform="translate(${x+w/2},${y+h-2})">
    <ellipse cx="0" cy="17" rx="55" ry="3" fill="#164473" opacity=".12"/>
    <path d="M-16 0H16L19 13H34Q39 13 39 17H-39Q-39 13-34 13H-19Z" fill="url(#${id}-metal)"/>
  </g>` : ''
  const line = edge === 'right' ? w-inset/2 : inset/2
  const mark = edge ? `<path d="M${line} ${inset*2}V${h-inset*2}" stroke="#ddf7ff" stroke-width="6" stroke-linecap="round"/>
    <path class="selectedEdge" d="M${line} ${inset*2}V${h-inset*2}" stroke="#1357ec" stroke-width="3.5" stroke-linecap="round"/>` : ''
  const cursor = active && w > 30 ? `<path d="M0 0L0 24L6 18L10 27L15 25L11 16H20Z" transform="translate(${w*.55},${h*.4}) rotate(-14) scale(${Math.min(1,w/145,h/85)})" fill="#fff" stroke="#12274b" stroke-width="1.5" stroke-linejoin="round"/>` : ''
  return foot + `<g transform="translate(${x},${y})">
    <rect width="${w}" height="${h}" rx="${inset*1.8}" fill="#132744" stroke="#788fa4" stroke-width="1"/>
    <svg x="${inset}" y="${inset}" width="${w-2*inset}" height="${h-2*inset}" viewBox="0 0 240 135" preserveAspectRatio="none" overflow="hidden">
      <use href="#${id}-art" transform="${mirror ? 'translate(240,0) scale(-1,1)' : 'translate(0,0)'}"/>
    </svg>${mark}${cursor}</g>`
}

function computer(id, local, screens, label, active, connected, edge) {
  const root = document.getElementById(id)
  const art = root.querySelector('.monitors')
  const valid = (screens || []).filter(safeDisplay)
  const list = bounds(valid)
  const selected = edge ? selectedDisplay(valid, edge === 'right') : Math.max(0, valid.findIndex(d => d.Primary))
  const key = JSON.stringify([list,active,selected,edge])
  if (art.dataset.key !== key) {
    art.dataset.key = key
    art.innerHTML = list.length ? wallpaper(id,id==='mac') + list.map((r,i) =>
      monitor(id,r,list.length===1,id==='pc',active && i===selected,i===selected ? edge : '')).join('') :
      `<g fill="#e6f1ff" stroke="#94afca" stroke-width="2" stroke-dasharray="6 5">
        <rect x="32" y="5" width="236" height="133" rx="9"/>
        <path d="M134 138V152H112M166 138V152H188M112 152H188" fill="none"/>
        <path d="M135 70H165M150 55V85" stroke-width="3" stroke-dasharray="none" stroke-linecap="round"/>
      </g>`
  }
  root.querySelector('.here').hidden = !local
  root.classList.toggle('destination', Boolean(edge && active))
  const d = valid[selected]
  const hint = root.querySelector('.edgeHint')
  hint.hidden = !edge || !d
  if (!hint.hidden) {
    const display = list.length < 2 ? '' : (d.Primary ? 'Primary' : 'Display ' + (selected+1)) + ' · '
    hint.textContent = display + (edge === 'right' ? 'Right edge →' : '← Left edge')
  }
  root.querySelector('.resolution').textContent = list.length ?
    (list.length > 1 ? `${list.length} displays · ` : '') + `${d.W} × ${d.H}` + (d.Scale ? ` · ${d.Scale}%` : '') :
    (local || connected ? 'No display data' : 'Waiting to connect')
  const task = root.querySelector('.task')
  task.textContent = label ? `Task · ${label}` : ''
}

export function diagram(s, connected) {
  document.getElementById('layout').classList.toggle('reversed', !s.Left)
  const ready = edgeReady(s)
  const stage = document.getElementById('stage')
  stage.classList.toggle('paired', connected)
  stage.classList.toggle('linked', ready)
  const activeMac = ready ? edgeTrip(s).activeMac : s.Mac
  for (const id of ['mac','pc']) {
    const local = s.Mac === (id === 'mac')
    computer(id,local,local ? s.Displays : (connected ? s.Other : null),
      local ? s.Label : (connected ? s.OtherLabel : ''),activeMac === (id === 'mac'),connected,
      ready ? ((id === 'mac') === s.Left ? 'right' : 'left') : '')
  }
}
